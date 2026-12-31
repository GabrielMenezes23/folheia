import { randomBytes, randomInt, createHash } from "node:crypto";

// Os IDs 0 e 1 são contos de demonstração. O ID 2 representa o livro
// aberto no Kindle ou no KOReader e não carrega identificação do documento.
// Uma instância não mantém autoridade sobre a sessão. Se a entrada expirar,
// a próxima requisição deve falhar e o leitor segue funcionando sozinho.
const uid = () => randomBytes(24).toString("hex");
const digest = (x) => createHash("sha256").update(x).digest("hex");
const validKey = (x) => typeof x === "string" && /^[a-f0-9]{48}$/.test(x);
const integer = (x, lo, hi) => Number.isInteger(x) && x >= lo && x <= hi;
const okTimer = (x) => [0, 1, 10, 15, 30, 45, 60].includes(x);
const absent = { error: "gone" };
const bad = { error: "invalid" };
const wait = { error: "wait" };
const sleep = (ms) => new Promise(resolve => setTimeout(resolve, ms));
const PAIR = 120000,
  SESSION = 3600000;
function snapshot(x) {
  if (
    !x ||
    !integer(x.book, 0, 2) ||
    !integer(x.page, 0, x.book === 2 ? 999999 : x.book === 0 ? 11 : 6) ||
    !integer(x.interval, 5, 300) ||
    !okTimer(x.limit) ||
    typeof x.playing !== "boolean" ||
    !integer(x.seq, 0, 1000000)
  )
    return null;
  const safe = { book: x.book, page: x.page, playing: x.playing, interval: x.interval, limit: x.limit, seq: x.seq };
  if (x.book === 2 && x.selecting === true) safe.selecting = true;
  if (x.book === 2 && x.kindle === true) {
    safe.kindle = true;
    if (integer(x.pace, -1, 3)) safe.pace = safe.selecting ? -1 : x.pace;
    safe.page = 0;
    if (safe.selecting) safe.playing = false;
  }
  return safe;
}
function actionOK(op, x) {
  if (op === "adapt") return x === 0 || x === 1;
  if (op === "interval") return integer(x, 5, 300);
  if (op === "limit") return okTimer(x);
  if (op === "book") return integer(x, 0, 1);
  return ["next", "prev", "play", "pause"].includes(op) && x === null;
}
export async function exchange(db, body, address = "local", now = Date.now(), delay = sleep) {
  if (!body || typeof body !== "object") return bad;
  const { op, id, key } = body;
  const put = (k, v, seconds) => db.set(k, v, { ttl: seconds });
  // Este limite reduz o tráfego acidental. Um PIN sozinho nunca autoriza o telefone.
  if (op === "create" || op === "join") {
    const rate = "attempt:" + digest(address + ":" + Math.floor(now / 60000)).slice(0, 32);
    const count = Number(await db.get(rate)) || 0;
    if (count >= 20) return { error: "rate" };
    await put(rate, count + 1, 70);
  }
  if (op === "create") {
    const owner = uid(),
      room = uid();
    for (let k = 0; k < 4; k++) {
      const pin = String(randomInt(100000, 1000000));
      if (await db.get("pin:" + pin)) continue;
      const expires = now + PAIR;
      await put("room:" + room, { owner: digest(owner), expires }, 130);
      await put("pin:" + pin, room, 120);
      if ((await db.get("pin:" + pin)) !== room) continue;
      return { id: room, key: owner, pin, remaining: PAIR };
    }
    return { error: "unavailable" };
  }
  if (op === "join") {
    if (typeof body.pin !== "string" || !/^\d{6}$/.test(body.pin)) return bad;
    const room = await db.get("pin:" + body.pin);
    if (!validKey(room)) return { error: "pin" };
    const offer = await db.get("room:" + room);
    if (!offer || offer.phone || offer.claim || offer.expires <= now) return { error: "pin" };
    const phone = uid(),
      confirm = String(randomInt(1000, 10000));
    await put("room:" + room, { ...offer, claim: digest(phone), confirm }, 125);
    return { id: room, key: phone, confirm, remaining: offer.expires - now };
  }
  if (!validKey(id) || !validKey(key)) return absent;
  const ref = "room:" + id,
    room = await db.get(ref);
  if (!room || room.expires <= now) return absent;
  const who = digest(key),
    host = who === room.owner,
    client = who === room.phone;
  if (!host && !client && who !== room.claim) return absent;
  if (op === "close") {
    await put(ref, { expires: 0 }, 3700);
    return { closed: true };
  }
  if (op === "approve" && host && !room.phone && room.claim) {
    const current = snapshot(body.state);
    if (body.confirm !== room.confirm || !current || current.seq !== 0) return bad;
    const active = { owner: room.owner, phone: room.claim, native: current.book === 2, kindle: !!current.kindle, expires: now + SESSION };
    await put("screen:" + id, { ...current, at: now }, 50);
    await put(ref, active, 3600);
    return { connected: true, remaining: SESSION };
  }
  if (!room.phone) {
    if (op !== "poll") return bad;
    return { connected: false, confirm: room.confirm || "", remaining: room.expires - now };
  }
  const base = { connected: true, remaining: room.expires - now };
  // Recheck the room after waiting. A disconnect must cancel queued input.
  async function stillOpen() {
    const latest = await db.get(ref);
    return latest && latest.owner === room.owner && latest.phone === room.phone && latest.expires === room.expires;
  }
  if (host && op === "poll") {
    if (body.state) {
      const current = snapshot(body.state);
      if (!current || (current.book === 2) !== !!room.native || !!current.kindle !== !!room.kindle) return bad;
      await put("screen:" + id, { ...current, at: now }, 50);
    }
    if (room.kindle && body.listen === true && integer(body.after,0,1000000) &&
        (!body.state || (!body.state.selecting && body.state.seq === body.after))) {
      // Keep one short request open. Only read the single command slot until
      // a new sequence arrives. Never extend a command by polling it.
      const start = Date.now();
      for (let i=0; i<=9; i++) {
        const cmd = await db.get("cmd:" + id);
        const time = now + Date.now() - start;
        if (time >= room.expires) return absent;
        if (cmd && cmd.seq === body.after+1 && time - cmd.at <= 8000) {
          if (!(await stillOpen())) return absent;
          return {...base, listening:true, cmd};
        }
        if (i === 9 || time - now >= 2100) break;
        await delay(210);
      }
      if (!(await stillOpen())) return absent;
      return {...base, listening:true, cmd:null};
    }
    const cmd = await db.get("cmd:" + id);
    return { ...base, cmd: cmd && now - cmd.at <= 8000 ? cmd : null };
  }
  if (!client) return bad;
  const state = await db.get("screen:" + id);
  if (!state || now - state.at > 30000) return { ...base, away: true };
  if (op === "poll") return { ...base, state };
  if (room.native && body.action === "book") return bad;
  if (body.action === "adapt" && (!room.kindle || state.pace === undefined)) return bad;
  if (op !== "send" || !actionOK(body.action, body.value)) return bad;
  if (state.selecting || body.seq !== state.seq + 1) return wait;
  const prior = await db.get("cmd:" + id);
  if (prior && prior.seq >= body.seq && now - prior.at <= 8000) return wait;
  const cmd = { action: body.action, value: body.value, seq: body.seq, at: now };
  await put("cmd:" + id, cmd, 10);
  if (room.kindle && body.ack === true) {
    // Return the reader's actual acknowledgment with the send response.
    // Older clients or slow links can still use the normal poll path.
    const start = Date.now();
    for (let i=0; i<10 && Date.now()-start<1550; i++) {
      await delay(130);
      const updated = await db.get("screen:" + id);
      if (updated && updated.seq >= cmd.seq) {
        if (now + Date.now()-start >= room.expires || !(await stillOpen())) return absent;
        return {sent:true, seq:cmd.seq, state:updated};
      }
    }
  }
  return { sent: true, seq: cmd.seq };
}
