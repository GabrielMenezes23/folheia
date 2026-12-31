"use strict";
const books = [
  {
    title: "A casa das marés",
    image: "/mare.svg",
    pages: [
      "Na casa onde cresci, o carteiro só vinha na maré baixa. Atravessava o braço de areia com as calças dobradas até o joelho e uma sacola azul a tiracolo.|Na manhã em que voltei à ilha, encontrei a sacola pendurada na maçaneta. Havia dentro dela uma carta com o meu nome, escrita na minha própria letra.",
      "Reconheci o jeito de fazer as letras maiúsculas, uma curva exagerada que minha avó dizia gastar tinta à toa. No lugar do selo, alguém colara uma pétala seca.|Abri o envelope ali mesmo, de pé, com o vento do sul fazendo força para levar o papel embora.",
      "“Quando você voltar, procure a chave no lugar onde a gente guardava o verão.”|Era só isso. Virei o papel contra o sol. No verso, três riscos de lápis desenhavam uma onda. Lembrei do cheiro de pêssego e da prateleira mais alta da despensa.",
      "Minha avó fazia compota em janeiro e dizia que cada vidro guardava um dia inteiro de sol. Em julho, quando a chuva cobria o caminho, a gente escolhia um domingo para abrir.|Arrastei a cadeira de palha até a despensa. Ainda faltava uma lasca no encosto.",
      "O último vidro da prateleira estava vazio, salvo por uma pequena chave de latão. Amarrado a ela, um fio de lã azul.|Experimentei a chave no armário, na escrivaninha e na velha caixa de costura. Só me ocorreu olhar para o farol quando a luz dele atravessou a sala.",
      "Do portão ao farol eram cento e vinte passos de criança. Contei setenta e três naquela tarde. O vento vinha carregado de sal e de um perfume de café recém-passado.|Atrás da torre, ao lado do banco de pedra, a portinhola verde ainda tinha o meu desenho de uma baleia.",
      "A chave girou sem esforço. Lá dentro havia uma porção de envelopes, todos com o mesmo desenho de onda. Em cada um, um nome diferente.|Tirei o de cima. Era para o senhor Antônio, que vendia iscas no cais e me ensinara a assobiar com uma folha de capim.",
      "— Achei que você nunca mais vinha buscar a correspondência.|Virei depressa. O homem de cabelos brancos segurava duas canecas esmaltadas. No bolso da camisa, bordado com linha azul, havia o emblema dos correios.",
      "Sentamos no banco de pedra. Entre um gole e outro, ele me contou que, no último verão da escola, a turma inteira tinha escrito cartas para o futuro.|— E por que eu fiquei com a chave?|Ele sorriu. — Porque você se ofereceu para fazer as entregas.",
      "Aos poucos me lembrei. Eu queria a sacola azul, a liberdade de bater a qualquer porta e, sobretudo, a licença de andar descalça até a vila.|— Ainda dá tempo? — perguntei. Ele apontou para o caminho. Uma faixa clara começava a surgir no meio das ondas.",
      "Encontrei o senhor Antônio na varanda, consertando uma rede. Leu sua carta duas vezes e ficou quieto por um instante. Depois tirou do bolso um punhado de sementes.|— Era para eu ter plantado um pé de pêssego. Você ainda tem aquele quintal?",
      "Plantamos as sementes junto ao muro, onde o sol se demorava até mais tarde. Na volta, dobrei as calças até o joelho e passei a sacola azul pelo ombro.|A maré tinha baixado de vez. E eu ainda tinha onze portas para bater.",
    ],
  },
  {
    title: "O jardim da lua",
    image: "/lua.svg",
    pages: [
      "Havia uma placa de bronze no portão do jardim municipal. Dizia que as visitas terminavam às seis. Logo embaixo, alguém escrevera a lápis uma segunda regra.|Para quem souber o nome de uma flor que só abre à noite, o jardim nunca fecha.",
      "Aos sete anos, Dora conhecia o nome de três flores e de dois planetas. Aos trinta e cinco, conhecia todos os planetas e continuava com as mesmas três flores.|Naquela noite, encostou o queixo na grade e arriscou uma quarta. — Dama-da-noite?",
      "O portão abriu devagar. A mulher que segurava a chave usava um avental amarelo e levava um lápis atrás da orelha.|— É a resposta mais popular. Quer aprender outra? — perguntou. Dora concordou e as duas seguiram por uma alameda de pedras brancas.",
      "A jardineira apontou para um cacto que pendia dos galhos de uma árvore. Entre as folhas compridas havia um botão do tamanho de uma pera.|— Flor-da-lua. Vai abrir hoje. Trouxe alguma coisa para fazer enquanto espera?",
      "Dora procurou nos bolsos. Um bilhete de ônibus, uma bala de hortelã e o recibo do mercado.|A mulher lhe emprestou o lápis. No verso do recibo, Dora desenhou primeiro o cacto, depois o banco e por último a ponta dos próprios sapatos.",
      "Quando ergueu os olhos, o botão tinha se aberto numa estrela branca de muitas pontas. Ao redor da flor, a noite parecia azul.|Dora ficou ali até ouvir o primeiro ônibus. Na saída, devolveu o lápis e guardou o recibo na carteira.",
      "Na manhã seguinte, passou por uma papelaria. Comprou um caderno sem pauta e dois lápis amarelos.|Na primeira folha escreveu o nome da flor. Na segunda desenhou um mapa do caminho, para o caso de esquecer como se chega a um lugar tão perto de casa.",
    ],
  },
];

let current = 0;
let story = books[0].pages;
const photos = new Map();
const bookmarks = new Map();
function updateCover() {
  const item = books[current],
    photo = photos.get(current);
  $("ktitle").textContent = item.title;
  $("ititle").querySelector("span").textContent = item.title;
  label("ititle", item.title + ". Trocar livro ou capa");
  const cover = s.connected && (current !== 0 || !!photo);
  show("coverStage", cover);
  show("defaultArt", !cover);
  $("coverStage").classList.toggle("own", !!photo);
  const image = $("bookCover");
  if (cover) {
    const target = photo || item.image;
    if (image.getAttribute("src") !== target) image.src = target;
  } else image.removeAttribute("src");
}
function chooseBook(id) {
  if (id !== current) {
    bookmarks.set(current, s.page);
    current = id;
    story = books[current].pages;
    rendered = -1;
    pause();
    s.page = bookmarks.get(id) || 0;
    s.started = s.page !== 0;
    s.reason = "";
    s.ended = false;
    s.times = [];
    s.total = 0;
    s.left = s.step * 1000;
    if (s.view !== "kpair") s.view = "reading";
    draw();
    say("Livro aberto. " + books[id].title);
  }
  hide();
}
function removePhoto(id) {
  const url = photos.get(id);
  photos.delete(id);
  if (url) URL.revokeObjectURL(url);
}
function clearLibrary() {
  for (const id of photos.keys()) removePhoto(id);
  bookmarks.clear();
  current = 0;
  story = books[0].pages;
}
function customCover() {
  const file = $("file").files[0],
    id = current;
  if (!file) return;
  const note = $("message");
  if (!["image/jpeg", "image/png", "image/webp"].includes(file.type) || file.size > 10 * 1024 * 1024) {
    note.textContent = "Escolha uma imagem JPEG, PNG ou WebP de até 10 MB.";
    return;
  }
  const preview = new Image();
  const url = URL.createObjectURL(file);
  preview.onerror = () => {
    URL.revokeObjectURL(url);
    note.textContent = "Não foi possível abrir a imagem. Tente outra foto.";
  };
  preview.onload = () => {
    if (!$("dialog").open || current !== id || note !== $("message")) {
      URL.revokeObjectURL(url);
      return;
    }
    if (preview.naturalWidth * preview.naturalHeight > 40000000) {
      URL.revokeObjectURL(url);
      note.textContent = "Escolha uma imagem com menos de 40 megapixels.";
      return;
    }
    removePhoto(id);
    photos.set(id, url);
    updateCover();
    hide();
    if (mobile() && s.connected) tab("iphone", true);
    say("Capa alterada nesta aba.");
  };
  preview.src = url;
}
function library() {
  if (s.playing) {
    tick();
    pause();
    draw();
  }
  modal(
    "Livros e capas",
    '<p class="fine">Troque o conto para ver a capa mudar no iPhone. A leitura fica em pausa.</p><div id="shelf"></div><p class="fine">Você também pode escolher uma imagem para <b id="currentTitle"></b>. Ela fica nesta aba até você reiniciar ou recarregar a prévia.</p><label class="rose upload">Escolher foto da capa<input id="file" type="file" accept="image/jpeg,image/png,image/webp"></label><button id="removeImage" class="textlink">Restaurar capa original</button><div role="alert" id="message"></div>',
  );
  $("currentTitle").textContent = books[current].title;
  books.forEach((item, id) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "bookline";
    b.dataset.book = id;
    b.setAttribute("aria-pressed", String(id === current));
    b.innerHTML =
      '<img alt=""><span><strong></strong><small></small></span>' + (id === current ? icon("check") : "");
    b.querySelector("img").src = photos.get(id) || item.image;
    b.querySelector("strong").textContent = item.title;
    b.querySelector("small").textContent =
      item.pages.length + " páginas" + (id === current ? " · Em leitura" : "");
    b.onclick = () => chooseBook(id);
    $("shelf").append(b);
  });
  $("file").onchange = customCover;
  show("removeImage", photos.has(current));
  $("removeImage").onclick = () => {
    removePhoto(current);
    updateCover();
    hide();
    say("Capa original restaurada");
  };
}

const $ = (id) => document.getElementById(id),
  all = (s) => Array.from(document.querySelectorAll(s));
const icon = (id) => '<svg class="icon" aria-hidden="true"><use href="#u-' + id + '"></use></svg>';
const show = (id, v) => ($(id).hidden = !v);
const label = (id, v) => $(id).setAttribute("aria-label", v);
const checked = (id, v) => $(id).setAttribute("aria-checked", String(v));
const say = (v) => ($("announce").textContent = v);
const now = () => performance.now();
const learning = () => s.smart && s.times.length < 3;
const mobile = () => matchMedia("(max-width:820px)").matches;
const minSec = 5,
  maxSec = 300;
const duration = (v) => (v === 0 ? "Sem limite" : v + " min");
const format = (ms) => {
  let v = Math.ceil(Math.max(0, ms) / 1000);
  return Math.floor(v / 60) + " min " + String(v % 60).padStart(2, "0") + " s";
};
let s,
  rendered = -1,
  lastClock = "",
  lastCountdown = "",
  lastSecond;
function initial() {
  return {
    view: "kpanel",
    connected: true,
    playing: false,
    page: 0,
    started: false,
    ended: false,
    reason: "",
    touch: true,
    smart: false,
    times: [],
    step: 45,
    left: 45000,
    total: 0,
    limit: 30,
    at: now(),
    manualSince: 0,
    code: "",
    expires: 0,
    rate: 1,
  };
}
function setTime() {
  let str = new Date().toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
  if (str === lastClock) return;
  lastClock = str;
  all(".time").forEach((el) => (el.textContent = str));
}
function size() {
  const m = mobile();
  const w = window.innerWidth,
    h = window.innerHeight;
  document.querySelector(".stage").style.zoom = m
    ? "1"
    : Math.min(1.22, (w - 42) / 900, Math.max(0.78, (h - (h <= 810 ? 125 : 168)) / 682));
}
function tab(name, focus = false) {
  document.body.dataset.tab = name;
  all("nav button").forEach((el) => el.setAttribute("aria-pressed", el.dataset.tab === name));
  if (mobile() && focus) {
    document.querySelector('nav [data-tab="' + name + '"]').focus({ preventScroll: true });
    window.scrollTo(0, 0);
  }
}
function modal(title, html, kind = false) {
  const d = $("dialog");
  $("dialogtitle").textContent = title;
  $("contents").innerHTML = html;
  d.className = kind ? "k" : "";
  d.showModal();
}
function hide() {
  if ($("dialog").open) $("dialog").close();
}
function disconnect() {
  if (s.view === "kpair") s.view = "kpanel";
  s.connected = false;
  s.code = "";
  s.expires = 0;
  $("pin").value = "";
  show("error", false);
  say("Controle do iPhone desativado. O Kindle continua funcionando.");
  draw();
}
function newCode() {
  let previous = s.code;
  do {
    s.code = String(
      Math.floor((crypto.getRandomValues(new Uint32Array(1))[0] / 4294967296) * 900000) + 100000,
    );
  } while (s.code === previous);
  s.failures = 0;
  s.expires = now() + 120000;
  lastSecond = -1;
  $("code").textContent = s.code;
  $("pin").value = "";
  show("error", false);
  displayCode();
}
function displayCode() {
  if (!s.code) return;
  const seconds = Math.ceil((s.expires - now()) / 1000);
  if (seconds <= 0) {
    newCode();
    $("error").textContent = "O código expirou. Confira o novo código no Kindle.";
    show("error", true);
    return;
  }
  if (lastSecond === seconds) return;
  lastSecond = seconds;
  $("expires").textContent =
    "Válido por " + Math.floor(seconds / 60) + " min " + String(seconds % 60).padStart(2, "0") + " s";
}
function viewPanel() {
  pause();
  s.view = "kpanel";
  draw();
}
function moveFocus(id) {
  if ($(id).getClientRects().length) $(id).focus({ preventScroll: true });
}
function setButton(id, content) {
  if ($(id).dataset.content === content) return;
  $(id).dataset.content = content;
  $(id).innerHTML = content;
}
function draw() {
  updateCover();
  ["kpanel", "reading", "kpair"].forEach((id) => show(id, s.view === id));
  show("icontrols", s.connected);
  show("ipair", !s.connected);
  $("connectInfo").querySelector("span").textContent = s.connected
    ? "Meu Kindle"
    : s.code
      ? "Conectar ao Kindle"
      : "Sem conexão";
  $("connectInfo").setAttribute(
    "aria-label",
    s.connected ? "Conexão com o Kindle" : "Como conectar ao Kindle",
  );
  $("pairtitle").textContent = s.code ? "Conectar ao Kindle" : "Controle desativado";
  $("pairtext").textContent = s.code
    ? "Digite o código de seis dígitos que aparece na outra tela."
    : "Para usar o celular, ative “Controle pelo iPhone” no painel do Kindle.";
  show("pairform", !!s.code);
  show("gokindle", !s.code);
  show("seeCode", !!s.code);
  document.querySelector(".pulse").hidden = !s.code;
  checked("kphone", s.connected);
  checked("touch", s.touch);
  checked("smart", s.smart);
  $("kphone").querySelector(".detail").textContent = s.connected
    ? "Conectado via Wi-Fi"
    : "Desligado · Toque para conectar";
  const stat = $("smart").querySelector(".detail");
  stat.hidden = !s.smart;
  stat.textContent =
    s.times.length >= 3
      ? "Ritmo estimado em " + s.step + " s"
      : "Vire 3 páginas à mão · " + s.times.length + " de 3";
  let custom = true;
  all("[data-preset]").forEach((b) => {
    const selected = Number(b.dataset.preset) === s.step;
    if (selected) custom = false;
    b.setAttribute("aria-pressed", selected);
  });
  $("custom").setAttribute("aria-pressed", custom);
  setButton("custom", custom ? s.step + " s" : icon("edit"));
  label("custom", "Personalizar tempo, atual " + s.step + " segundos");
  document.querySelector(".presets").style.gridTemplateColumns = custom ? "repeat(4,1fr)" : "";
  $("seconds").textContent = s.step + " s";
  label("seconds", "Editar intervalo de " + s.step + " segundos");
  $("less").disabled = s.step <= minSec;
  $("more").disabled = s.step >= maxSec;
  all(".duration").forEach((el) => (el.textContent = duration(s.limit)));
  let action = s.playing ? "Pausar" : s.ended ? "Ler de novo" : s.started ? "Retomar" : "Iniciar leitura";
  setButton("start", icon("play") + action + (s.started && !s.ended ? " leitura" : ""));
  setButton("kplay", icon(s.playing ? "pause" : "play") + action);
  setButton("iplay", icon(s.playing ? "pause" : "play"));
  label("iplay", action);
  $("iplay").title = action;
  $("readState").textContent = s.ended
    ? "Fim"
    : !s.playing
      ? "Em pausa"
      : learning() && s.page < story.length - 1
        ? "Ritmo · " + s.times.length + "/3"
        : s.step + " s / pág.";
  const p = "Página " + (s.page + 1) + " de " + story.length;
  $("position").textContent = p;
  $("kprogress").textContent = s.ended
    ? "Fim do conto · " + p
    : p +
      (s.playing && learning() && s.page < story.length - 1
        ? "  ·  Avance à mão"
        : s.playing && s.touch
          ? "  ·  Toque para pausar"
          : "");
  if (rendered !== s.page) {
    rendered = s.page;
    $("story").replaceChildren(
      ...story[s.page].split("|").map((t) => {
        let el = document.createElement("p");
        el.className = "prose";
        el.textContent = t;
        return el;
      }),
    );
    $("page").scrollTop = 0;
    say(p);
  }
  const canTap = s.touch && !s.ended;
  $("page").tabIndex = canTap ? 0 : -1;
  $("page").style.cursor = canTap ? "pointer" : "default";
  if (canTap) {
    $("page").setAttribute("role", "button");
    label("page", (s.playing ? "Pausar" : "Retomar") + " leitura. " + story[s.page].replaceAll("|", " "));
  } else {
    $("page").removeAttribute("role");
    $("page").removeAttribute("aria-label");
  }
  all("[data-step]").forEach(
    (el) => (el.disabled = el.dataset.step === "1" ? s.page >= story.length - 1 : s.page === 0),
  );
  $("instructions").title = s.rate === 10 ? "Como testar · Tempo acelerado 10×" : "Como testar";
  $("instructions").querySelector("span").textContent = s.rate === 10 ? "Teste 10×" : "Como testar";
  lastCountdown = "";
  displayTime();
}
function displayTime() {
  const remaining = Math.ceil(s.left / 1000);
  let text = s.ended
    ? "Fim do conto"
    : s.playing
      ? "Próxima página em " + remaining + " s"
      : s.reason ||
        (!s.started ? "A cada " + s.step + " segundos" : "Em pausa · " + remaining + " s restantes");
  if (s.playing && s.page === story.length - 1) text = "Fim da leitura em " + remaining + " s";
  if (learning() && s.page < story.length - 1 && !s.ended && !s.reason)
    text = s.playing
      ? "Avance à mão · " + s.times.length + " de 3"
      : "Ajuste de ritmo · " + s.times.length + " de 3";
  if (s.rate === 10) text += " · 10×";
  if (lastCountdown !== text) {
    $("countdown").textContent = text;
    lastCountdown = text;
  }
  const width =
    learning() && s.page < story.length - 1
      ? (s.times.length * 100) / 3
      : !s.started || s.ended
        ? 100
        : Math.max(0, s.left / (s.step * 10));
  if ($("bar").dataset.w !== width.toFixed(1)) {
    $("bar").style.width = width.toFixed(1) + "%";
    $("bar").dataset.w = width.toFixed(1);
  }
}
function pause() {
  s.playing = false;
  s.manualSince = 0;
}
function finish(reason) {
  pause();
  s.reason = reason;
  s.total = 0;
  s.left = s.step * 1000;
  s.ended = reason === "Fim do conto";
  say(reason);
}
function tick() {
  setTime();
  displayCode();
  if (!s.playing) return;
  const t = now();
  let del = (t - s.at) * s.rate;
  s.at = t;
  if (document.hidden) {
    pause();
    s.reason = "Prévia em segundo plano · Em pausa";
    draw();
    return;
  }
  while (del > 0 && s.playing) {
    let limit = s.limit === 0 ? Infinity : Math.max(0, s.limit * 60000 - s.total);
    if (learning() && s.page < story.length - 1) {
      s.total += Math.min(del, limit);
      if (del >= limit) {
        finish("Tempo de leitura encerrado");
        draw();
      }
      break;
    }
    let spent = Math.min(del, s.left, limit);
    s.left -= spent;
    s.total += spent;
    del -= spent;
    if (limit <= spent) {
      finish("Tempo de leitura encerrado");
      draw();
      break;
    }
    if (s.left <= 0) {
      if (s.page >= story.length - 1) {
        finish("Fim do conto");
        draw();
        break;
      }
      s.page++;
      s.left = s.step * 1000;
      s.manualSince = t;
      draw();
    }
  }
  displayTime();
}
function play() {
  if (s.playing) {
    tick();
    pause();
  } else {
    if (s.ended) {
      s.page = 0;
      s.ended = false;
      s.total = 0;
      s.left = s.step * 1000;
    }
    s.at = now();
    s.playing = true;
    s.started = true;
    s.manualSince = s.left === s.step * 1000 ? s.at : 0;
    s.reason = "";
  }
  s.view = "reading";
  draw();
}
function changePage(dir) {
  tick();
  if (s.page + dir < 0 || s.page + dir >= story.length) return;
  if (learning() && s.playing && dir === 1 && s.manualSince) {
    const secs = ((now() - s.manualSince) * s.rate) / 1000;
    if (secs >= 2) {
      s.times.push(secs);
      if (s.times.length >= 3) {
        const median = [...s.times].sort((a, b) => a - b)[Math.floor(s.times.length / 2)];
        s.step = Math.max(minSec, Math.min(maxSec, Math.round(median * 1.1)));
        say("Novo ritmo de " + s.step + " segundos");
      }
    }
  }
  s.started = true;
  s.ended = false;
  s.reason = "";
  s.page += dir;
  s.view = "reading";
  s.left = s.step * 1000;
  s.at = now();
  s.manualSince = s.playing ? now() : 0;
  draw();
}
function setStep(seconds) {
  tick();
  s.smart = false;
  s.times = [];
  s.step = Math.max(minSec, Math.min(maxSec, seconds));
  s.left = s.step * 1000;
  s.at = now();
  if (!s.ended) s.reason = "";
  draw();
  say("Tempo por página, " + s.step + " segundos");
}
function edit(kind) {
  modal(
    "Tempo por página",
    '<form id="stepform"><label for="entry">Intervalo em segundos (5 a 300)</label><input id="entry" type="number" min="5" max="300" step="1" required value="' +
      s.step +
      '" inputmode="numeric">' +
      (s.smart ? "<p>Ao escolher um intervalo fixo, o ajuste ao seu ritmo será desligado.</p>" : "") +
      '<button type="submit" class="rose">Aplicar</button></form>',
    kind,
  );
  $("entry").focus();
  $("entry").select();
  $("stepform").onsubmit = (e) => {
    e.preventDefault();
    setStep(Number($("entry").value));
    hide();
  };
}
function snooze(kind) {
  modal(
    "Parar após",
    "<p>" +
      (s.limit && s.total
        ? "Restam " +
          format(s.limit * 60000 - s.total) +
          " de leitura. Escolha um tempo para reiniciar o contador."
        : "O contador só avança enquanto você lê. Quando o tempo acabar, a leitura fica em pausa.") +
      "</p>" +
      [1, 10, 15, 30, 45, 60, 0]
        .map(
          (n) =>
            '<button class="option" data-time="' +
            n +
            '" aria-pressed="' +
            (s.limit === n) +
            '">' +
            duration(n) +
            (s.limit === n ? icon("check") : "") +
            "</button>",
        )
        .join(""),
    kind,
  );
  all("[data-time]").forEach(
    (b) =>
      (b.onclick = () => {
        tick();
        s.limit = Number(b.dataset.time);
        s.total = 0;
        draw();
        hide();
      }),
  );
}
function help() {
  modal(
    "Como testar",
    '<ol><li>As telas já começam pareadas. Toque em <b>Iniciar leitura</b> e use as setas do iPhone para virar páginas.</li><li>Em <b>Ajustes</b>, desligue <b>Controle pelo iPhone</b>. Ligue de novo e digite o PIN na tela de iPhone desta mesma prévia.</li><li>Para testar o ritmo, ative <b>Ajustar ao meu ritmo</b>. Vire três páginas à mão. A leitura automática começa depois da terceira virada. Toques com menos de 2 segundos não entram na conta.</li></ol><p>Use <b>Livros e capas</b> para trocar de conto ou escolher uma foto. A conexão entre as telas é simulada na mesma aba. A prévia pausa em segundo plano.</p><button id="fast" class="rose">' +
      (s.rate === 1 ? "Acelerar o teste em 10×" : "Voltar ao tempo normal") +
      "</button>",
  );
  $("fast").onclick = () => {
    tick();
    s.rate = s.rate === 1 ? 10 : 1;
    s.at = now();
    s.manualSince = 0;
    draw();
    hide();
  };
}
function phoneInfo() {
  if (!s.connected) {
    goKind();
    return;
  }
  modal(
    "Meu Kindle",
    '<p>O controle está ligado nesta simulação. No uso real, os dois aparelhos precisariam estar na mesma rede Wi-Fi.</p><p>Desconectar o iPhone mantém a leitura automática no Kindle.</p><button class="rose" id="unlink">Desconectar iPhone</button>',
  );
  $("unlink").onclick = () => {
    hide();
    disconnect();
  };
}
function goKind() {
  if (!s.code) viewPanel();
  tab("kind", true);
  moveFocus(s.code ? "showphone" : "kphone");
}
function handlePair(e) {
  e.preventDefault();
  displayCode();
  if (!s.code) return;
  if ($("pin").value.trim() !== s.code) {
    const rotate = ++s.failures >= 5;
    if (rotate) newCode();
    $("error").textContent = rotate
      ? "Limite de tentativas. Confira o novo PIN no Kindle."
      : "Código incorreto. Confira os seis dígitos e tente de novo.";
    show("error", true);
    $("pin").focus();
    $("pin").select();
    return;
  }
  s.connected = true;
  s.code = "";
  s.expires = 0;
  s.view = "kpanel";
  $("pin").value = "";
  show("error", false);
  draw();
  say("iPhone conectado na prévia");
  moveFocus("iplay");
}
function reset() {
  hide();
  clearLibrary();
  s = initial();
  rendered = -1;
  $("pin").value = "";
  show("error", false);
  tab("kind");
  draw();
  say("Prévia reiniciada");
}
const events = {
  library,
  ititle: library,
  instructions: help,
  restart: reset,
  close: hide,
  start: () => {
    play();
    moveFocus("kplay");
  },
  kplay: play,
  iplay: play,
  touch: () => {
    s.touch = !s.touch;
    draw();
  },
  smart: () => {
    s.smart = !s.smart;
    s.times = [];
    s.left = s.step * 1000;
    s.reason = "";
    draw();
    if (s.smart)
      modal(
        "Ajustar ao meu ritmo",
        '<p>Vire três páginas à mão, no seu tempo. A partir da quarta, o Kindle vira as páginas sozinho. Viradas em menos de 2 segundos não contam.</p><p>A prévia usa seu tempo típico e acrescenta 10% de folga. Escolha um intervalo fixo para desligar o ajuste.</p><button class="rose" id="oksmart">Entendi</button>',
        true,
      );
    if (s.smart) $("oksmart").onclick = hide;
  },
  kphone: () => {
    if (s.connected) disconnect();
    else {
      s.view = "kpair";
      newCode();
      draw();
      moveFocus("showphone");
    }
  },
  cancel: () => {
    disconnect();
    moveFocus("kphone");
  },
  showphone: () => {
    tab("iphone", true);
    moveFocus("pin");
  },
  settings: () => {
    viewPanel();
    moveFocus("start");
  },
  exit: () => {
    finish("Leitura encerrada");
    viewPanel();
    moveFocus("start");
  },
  page: () => {
    if (s.touch && !s.ended) play();
  },
  custom: () => edit(true),
  seconds: () => edit(false),
  ksnooze: () => snooze(true),
  isnooze: () => snooze(false),
  less: () => setStep(s.step - 5),
  more: () => setStep(s.step + 5),
  connectInfo: phoneInfo,
  gokindle: goKind,
  seeCode: goKind,
};
Object.keys(events).forEach((id) => ($(id).onclick = events[id]));
$("page").onkeydown = (e) => {
  if (s.touch && (e.key === "Enter" || e.key === " ")) {
    e.preventDefault();
    events.page();
  }
};
$("pairform").onsubmit = handlePair;
$("pin").oninput = () => {
  $("pin").value = $("pin").value.replace(/\D/g, "");
  show("error", false);
};
all("[data-step]").forEach((el) => (el.onclick = () => changePage(Number(el.dataset.step))));
all("nav [data-tab]").forEach((el) => (el.onclick = () => tab(el.dataset.tab)));
all("[data-preset]").forEach((el) => (el.onclick = () => setStep(Number(el.dataset.preset))));
$("dialog").addEventListener("click", (e) => {
  if (e.target !== $("dialog")) return;
  const b = $("dialog").getBoundingClientRect();
  if (e.clientX < b.left || e.clientX > b.right || e.clientY < b.top || e.clientY > b.bottom) hide();
});
document.addEventListener("visibilitychange", () => {
  if (document.hidden && s.playing) {
    pause();
    s.reason = "Prévia em pausa";
    draw();
  }
});
window.addEventListener("resize", size);
size();
reset();
setTime();
setInterval(tick, 200);

if ("serviceWorker" in navigator && window.isSecureContext) {
  navigator.serviceWorker
    .register("/sw.js")
    .catch(() => console.info("Modo offline indisponível neste navegador."));
}
