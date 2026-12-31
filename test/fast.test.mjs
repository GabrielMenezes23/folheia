import test from "node:test";
import assert from "node:assert/strict";
import { exchange } from "../lib/sync.mjs";

async function pair(db, address) {
  const send = (op, side, extra, delay) =>
    exchange(db, { op, id: side?.id, key: side?.key, ...extra }, address, Date.now(), delay);
  const reader = await send("create");
  const phone = await send("join", null, { pin: reader.pin });
  const state = { seq: 0, book: 2, page: 0, kindle: true, interval: 30, playing: false, limit: 15 };
  assert.ok((await send("approve", reader, { confirm: phone.confirm, state })).connected);
  return { send, reader, phone, state };
}
const cmd = { seq: 1, action: "next", value: null, ack: true };
const listen = { listen: true, after: 0 };

test("300 pares simultâneos em memória, comandos isolados e confirmação pelo leitor", async () => {
  const db = new Map();
  const clients = await Promise.all(Array.from({length: 300}, (_, i) => pair(db, "pair-"+i)));
  assert.equal(new Set(clients.map(c=>c.reader.id)).size,300);
  await Promise.all(clients.map(async ({ send, reader, phone, state }, i) => {
    const other = clients[(i+1)%clients.length].phone;
    assert.equal((await send("send", { id: reader.id, key: other.key }, cmd)).error, "gone");
    const value = 5+i%296;
    const receiver = send("poll", reader, listen).then(async result => {
      assert.equal(result.cmd?.value, value);
      assert.equal(result.cmd?.seq, 1);
      await send("poll",reader,{state:{...state,seq:1,interval:value}});
    });
    const ack = await send("send",phone,{...cmd,action:"interval",value});
    await receiver;
    assert.equal(ack.state?.seq,1);
    assert.equal(ack.state.interval,value);
    assert.equal((await send("send",phone,cmd)).error,"wait");
    await send("close",phone);
  }));
});

test("Desconectar durante a espera impede a entrega de um comando", async () => {
  const {send,reader,phone} = await pair(new Map(),"disconnect");
  const result = await send("poll",reader,listen,async () => {
    await send("send",phone,{...cmd,ack:false});
    await send("close",phone);
  });
  assert.equal(result.error,"gone");
  assert.ok(!result.cmd);
});

test("Sem resposta, o envio não inventa uma confirmação e o leitor ignora repetições", async () => {
  const {send,reader,phone} = await pair(new Map(),"timeout");
  const noop=async()=>{};
  const response=await send("send",phone,cmd,noop);
  assert.equal(response.sent,true);
  assert.equal(response.state,undefined);
  assert.equal((await send("poll",reader,listen,noop)).cmd.seq,1);
  const repeat=await send("poll",reader,{...listen,after:1},noop);
  assert.ok(repeat.listening && !repeat.cmd);
});
