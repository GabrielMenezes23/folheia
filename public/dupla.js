"use strict";
(function () {
  var host = document.body.className === "reader",
    direct = host && /^\/pin\/?$/.test(location.pathname),
    panel = host ? "settings" : "login";
  var session = null,
    connected = false,
    pending = null,
    networkBusy = false,
    creating = false;
  var confirmCode = "",
    until = 0,
    errors = 0,
    nextPoll = 0,
    refreshAt = 0,
    lastSent = "",
    waiting = 0;
  var state = { book: 0, page: 0, interval: 45, limit: 30, playing: false, seq: 0 };
  var nextAt = 0,
    stopAt = 0,
    rest = 0,
    remaining = 0,
    currentPage = "",
    finished = false;
  function el(id) {
    return document.getElementById(id);
  }
  function text(id, x) {
    if (el(id) && el(id).textContent !== String(x)) el(id).textContent = String(x);
  }
  function show(id, on) {
    if (el(id)) el(id).hidden = !on;
  }
  function input(id, fn) {
    if (el(id)) el(id).onclick = fn;
  }
  function note(msg) {
    show("notice", !!msg);
    text("notice", msg || "");
  }
  function screen(name) {
    panel = name;
    if (direct) document.body.setAttribute("data-pin",name);
    var pages = ["settings", "login", "confirm", "offer", "controller", "reading"];
    for (var j = 0; j < pages.length; j++) show(pages[j], pages[j] === name);
    show("hint", name === "settings" || name === "login" || name === "controller");
    window.scrollTo(0, 0);
  }
  function api(body, cb) {
    var req = new XMLHttpRequest(),
      done = false;
    function finish(out) {
      if (!done) {
        done = true;
        cb(out);
      }
    }
    try {
      req.open("POST", "/api/sync", true);
      req.timeout = 8500;
      req.setRequestHeader("Content-Type", "application/json");
      req.onload = function () {
        var out;
        try {
          out = JSON.parse(req.responseText);
        } catch (e) {
          out = null;
        }
        finish(out || { error: "network" });
      };
      req.onerror = req.ontimeout = function () {
        finish({ error: "network" });
      };
      req.send(JSON.stringify(body));
    } catch (e) {
      finish({ error: "network" });
    }
  }
  function auth(op) {
    return { op: op, id: session.id, key: session.key };
  }
  function update() {
    var native = !host && state.book === 2, selecting = native && state.selecting === true, kindle = native && state.kindle === true;
    var b = folheiaStories[state.book],
      key = state.book + "/" + state.page + "/" + selecting + "/" + kindle;
    if (key !== currentPage) {
      currentPage = key;
      text("name", selecting ? "Kindle conectado" : native ? "Livro no Kindle" : b.title);
      text("page", selecting ? "Abra um livro na estante do Folheia no Kindle." : "Página " + (state.page + 1) + (native ? "" : " de " + b.pages.length));
      if (kindle) {
        text("name", "Leitor da Amazon");
        text("page", selecting ? "Abra um livro na biblioteca do Kindle e toque no centro para fechar os menus." : "Livro detectado. Use as setas para virar a página.");
      }
      if (host) {
        var parent = el("text");
        parent.textContent = "";
        b.pages[state.page].split("|").forEach(function (line) {
          var p = document.createElement("p");
          p.textContent = line;
          parent.appendChild(p);
        });
      } else if (!native) {
        el("cover").src = b.image;
        el("cover").className = state.book ? "moon" : "";
        el("cover").alt = "Capa de " + b.title;
      }
      if (!host) {
        show("cover", !native);
        show("book", !native);
        document.querySelector('label[for="book"]').hidden = native;
      }
      if (panel === "reading") window.scrollTo(0, 0);
    }
    ["book", "speed", "limit"].forEach(function (id) {
      var n = state[id === "speed" ? "interval" : id];
      if (id === "speed" && !el(id).querySelector('option[value="' + n + '"]')) {
        var custom = el("learnedSpeed") || document.createElement("option");
        custom.id = "learnedSpeed";
        custom.value = n;
        custom.textContent = n + " s";
        el(id).appendChild(custom);
      }
      if (el(id).value !== String(n)) el(id).value = n;
    });
    var busy = !host && (!connected || selecting || pending !== null || waiting || errors > 0);
    el("back").disabled = !!busy || (!kindle && state.page === 0);
    el("next").disabled = !!busy || (!native && state.page === b.pages.length - 1);
    el("play").disabled = !!busy;
    el("book").disabled = el("speed").disabled = el("limit").disabled = !!busy;
    text("status", selecting ? "Aguardando o livro" : busy ? "Sincronizando…" : state.playing ? state.interval + " s por página" : "Em pausa");
    text("play", state.playing ? "Pausar" : state.page === 0 ? "Iniciar" : "Retomar");
    if (!host) {
      text("hint", kindle ? "Modo experimental. O controle pausa ao sair do livro. Desconecte para encerrar a sessão." : connected ? "O controle requer internet." : "O controle usa a internet. Para testar com os contos, abra folheia-eight.vercel.app/pin no navegador do Kindle.");
      if (kindle) {
        text("status", selecting ? "Aguardando leitura" : busy ? "Sincronizando…" : state.playing ? "Automático · " + state.interval + " s por página" : "Virada manual");
        text("play",state.playing ? "Pausar" : "Automático");
      }
      var supported = kindle && typeof state.pace === "number";
      show("pacePanel", supported);
      if (supported && el("adapt")) {
        var active = state.pace >= 0, learning = active && state.pace < 3;
        el("adapt").disabled = !!busy;
        el("adapt").setAttribute("aria-checked", String(active));
        el("speed").disabled = !!busy || active;
        show("paceSteps", learning);
        for (var j = 0; j < 3; j++) el("paceSteps").children[j].className = j < state.pace ? "done" : "";
        text("paceDetail", selecting ? "Disponível quando o livro estiver aberto." :
          learning ? state.pace + " de 3 páginas medidas. Toque em → no iPhone ao terminar cada página. Contam intervalos de 8 s a 3 min." :
          active ? "Seu ritmo é de " + state.interval + " s por página. Avance antes para acelerar ou volte logo após a virada para ler com mais tempo." :
          "Ative ao começar uma página. Depois de 3 avanços pelo iPhone, a virada automática começa no seu ritmo.");
        if (learning) {
          text("play", "Cancelar");
          if (!busy) text("status", "Aprendendo seu ritmo");
        }
      }
    }
    text(
      "badge",
      connected ? (host ? "iPhone conectado" : "Leitor conectado") : host ? "Leitor web" : "Controle",
    );
    if (host) {
      show("pair", !connected);
      show("address", !connected);
      show("disconnect", connected);
    }
  }
  function stop() {
    if (state.playing) {
      rest = Math.max(1, nextAt - Date.now());
      remaining = stopAt ? Math.max(1, stopAt - Date.now()) : 0;
    }
    state.playing = false;
  }
  function resetPage() {
    rest = 0;
    nextAt = Date.now() + state.interval * 1000;
  }
  function act(action, n) {
    var time = Date.now();
    if (action === "play") {
      if (finished) {
        state.page = 0;
        finished = false;
        rest = 0;
        remaining = 0;
      }
      if (!state.playing) {
        nextAt = time + (rest || state.interval * 1000);
        stopAt = state.limit ? time + (remaining || state.limit * 60000) : 0;
        state.playing = true;
      }
    } else if (action === "pause") {
      stop();
    } else if (action === "next" || action === "prev") {
      state.page = Math.max(
        0,
        Math.min(folheiaStories[state.book].pages.length - 1, state.page + (action === "next" ? 1 : -1)),
      );
      finished = false;
      resetPage();
    } else if (action === "interval") {
      state.interval = n;
      resetPage();
    } else if (action === "limit") {
      state.limit = n;
      remaining = 0;
      stopAt = n ? time + n * 60000 : 0;
    } else if (action === "book") {
      stop();
      state.book = n;
      state.page = 0;
      finished = false;
      remaining = 0;
      resetPage();
    }
    if (action !== "limit" && action !== "interval" && panel !== "reading") screen("reading");
    note("");
    update();
    nextPoll = 0;
  }
  function leave(msg, remote) {
    if (session && !remote) api(auth("close"), function () {});
    session = null;
    connected = false;
    pending = null;
    waiting = 0;
    networkBusy = false;
    confirmCode = "";
    errors = 0;
    state.seq = 0;
    lastSent = "";
    until = 0;
    if (!host) {
      state = { book: 0, page: 0, interval: 45, limit: 30, playing: false, seq: 0 };
      currentPage = "";
    }
    if (!host) el("pin").value = "";
    if (host) text("pin", "");
    if (!host || panel !== "reading") screen(host ? "settings" : "login");
    update();
    note(msg);
  }
  function send(action, n) {
    if (host) {
      act(action, n);
      return;
    }
    if (!session || !connected || pending || waiting) return;
    var before = session,
      body = auth("send");
    body.action = action;
    if (state.kindle) body.ack = true;
    body.value = typeof n === "number" ? n : null;
    body.seq = state.seq + 1;
    pending = body.seq;
    update();
    var deadline = Date.now() + 3200;
    function submit() {
      if (session !== before) return;
      if (state.seq >= body.seq) {
        pending = null;
        update();
        return;
      }
      api(body, done);
    }
    function done(r) {
      if (session !== before) return;
      if (r.error === "wait" && state.seq < body.seq && Date.now() < deadline && !document.hidden) {
        setTimeout(submit, 510);
        return;
      }
      pending = null;
      if (r.error === "gone") {
        leave("Sessão encerrada. Gere um novo PIN no leitor.", true);
        return;
      }
      if (r.sent && r.state && r.state.seq >= body.seq && r.state.seq >= state.seq) {
        state = r.state;
        waiting = 0;
        errors = 0;
        note("");
      } else if (r.sent && state.seq < r.seq) waiting = Date.now() + 9500;
      if (r.error && state.seq < body.seq) note("Comando não confirmado. Confira a conexão e tente de novo.");
      nextPoll = r.sent && r.state ? Date.now()+2200 : 0;
      update();
      if (waiting) poll();
    }
    submit();
  }
  function start() {
    if (session || creating) return;
    var body = host ? { op: "create" } : { op: "join", pin: el("pin").value.trim() };
    if (!host && !/^[0-9]{6}$/.test(body.pin)) {
      note("Digite os seis números mostrados no leitor.");
      return;
    }
    note("");
    creating = true;
    var btn = el(host ? "pair" : "join");
    btn.disabled = true;
    text(btn.id, "Conectando…");
    api(body, function (r) {
      creating = false;
      btn.disabled = false;
      text(btn.id, host ? "Conectar iPhone" : "Conectar");
      if (!r.key) {
        if (host && direct) screen("settings");
        note(
          r.error === "pin"
            ? "PIN incorreto, em uso ou expirado. Confira a tela do leitor."
            : r.error === "rate"
              ? "Muitas tentativas. Aguarde um minuto."
              : "Não foi possível conectar. Verifique o acesso à internet e tente de novo.",
        );
        return;
      }
      session = { id: r.id, key: r.key };
      until = Date.now() + r.remaining;
      errors = 0;
      nextPoll = 0;
      if (host) {
        text("pin", r.pin);
        screen("offer");
      } else {
        el("pin").value = "";
        text("compare", r.confirm);
        text("instruction", "Toque em Autorizar iPhone no leitor se os números coincidirem.");
        show("allow", false);
        screen("confirm");
      }
    });
  }
  function paired(r) {
    connected = true;
    until = Date.now() + r.remaining;
    errors = 0;
    note("");
    if (host) {
      text("pin", "");
      screen("reading");
    } else screen("controller");
    update();
    nextPoll = 0;
  }
  function approve() {
    if (!session || connected || !confirmCode) return;
    var before = session,
      body = auth("approve");
    body.confirm = confirmCode;
    body.state = state;
    el("allow").disabled = true;
    api(body, function (r) {
      el("allow").disabled = false;
      if (session !== before || connected) return;
      if (r.connected) paired(r);
      else if (r.error === "network") note("Sem confirmação. Aguarde e tente novamente.");
      else leave("Solicitação expirada. Gere outro PIN.");
    });
  }
  function poll() {
    var before = session;
    if (!session || networkBusy || document.hidden || Date.now() < nextPoll || (state.kindle && pending !== null)) return;
    if (Date.now() > until) {
      leave("Sessão expirada. Conecte novamente para usar o controle.");
      return;
    }
    networkBusy = true;
    var body = auth("poll"),
      snapshot = JSON.stringify(state);
    if (host && connected && (snapshot !== lastSent || Date.now() >= refreshAt)) body.state = state;
    api(body, function (r) {
      if (before !== session) return;
      networkBusy = false;
      nextPoll = Date.now() + (host ? 850 : state.kindle ? (waiting ? 120 : state.selecting ? 620 : 2200) : 1200);
      if (r.error === "gone") {
        leave("Sessão encerrada. Conecte novamente para usar o controle.", true);
        return;
      }
      if (r.error || r.away) {
        errors++;
        note(
          r.away
            ? state.kindle ? "O Kindle não respondeu. Confira o Wi-Fi e, se necessário, abra Folheia Kindle de novo." : "O leitor não responde. Mantenha o navegador aberto no Kindle."
            : "Sem comunicação. Tentando de novo…",
        );
        nextPoll = Date.now() + Math.min(6000, errors * 1500);
        update();
        return;
      }
      if (errors) {
        errors = 0;
        note("");
        update();
      }
      if (!r.connected) {
        if (host && r.confirm && confirmCode !== r.confirm && !connected) {
          confirmCode = r.confirm;
          text("compare", confirmCode);
          text("instruction", "Autorize somente se o iPhone mostrar os mesmos quatro números.");
          screen("confirm");
        }
        return;
      }
      if (!connected) paired(r);
      if (host) {
        if (body.state) {
          lastSent = snapshot;
          refreshAt = Date.now() + 9000;
        }
        if (r.cmd && r.cmd.seq === state.seq + 1) {
          state.seq = r.cmd.seq;
          act(r.cmd.action, r.cmd.value);
        }
      } else if (r.state && r.state.seq >= state.seq) {
        if (r.state.seq > state.seq) {
          waiting = 0;
          note("");
        }
        if (waiting && Date.now() > waiting) {
          waiting = 0;
          note("Comando expirado. Verifique o leitor antes de repetir.");
        }
        state = r.state;
        update();
      }
    });
  }
  function cycle() {
    var t = Date.now();
    if (host && state.playing) {
      if (stopAt && t >= stopAt) {
        stop();
        remaining = 0;
        rest = 0;
        update();
        note("Tempo de leitura encerrado.");
      } else if (t >= nextAt) {
        if (state.page === folheiaStories[state.book].pages.length - 1) {
          stop();
          remaining = 0;
          rest = 0;
          finished = true;
          update();
          note("Fim do conto. Toque para reler.");
        } else act("next");
      }
    }
    poll();
  }
  input("play", function () {
    if (!host && state.kindle && state.pace >= 0 && !state.playing) return send("adapt", 0);
    send(state.playing ? "pause" : "play");
  });
  input("adapt", function () {
    send("adapt", state.pace >= 0 ? 0 : 1);
  });
  input("next", function () {
    send("next");
  });
  input("back", function () {
    send("prev");
  });
  input("disconnect", function () {
    leave("Controle desconectado.");
  });
  input("cancel", function () {
    leave("");
  });
  input("deny", function () {
    leave("Solicitação cancelada.");
  });
  ["speed", "book", "limit"].forEach(function (id) {
    el(id).onchange = function () {
      send(id === "speed" ? "interval" : id, Number(this.value));
    };
  });
  if (host) {
    input("offline", function () {
      function unavailable() {
        text("saved","Não foi possível salvar neste navegador. Use Favoritar esta página e abra com Wi-Fi.");
        el("offline").disabled=false;
      }
      if (!navigator.serviceWorker || !window.caches || !window.Promise) return unavailable();
      el("offline").disabled=true;
      text("saved","Verificando os arquivos…");
      var guard = setTimeout(unavailable,16000);
      navigator.serviceWorker.register("/sw.js").then(function(){
        return navigator.serviceWorker.ready;
      }).then(function(){
        return Promise.all(["/k","/dupla.js","/dupla.css","/stories.js"].map(function(path){return caches.match(path)}));
      }).then(function(files){
        clearTimeout(guard);
        if (files.some(function(r){return !r || !r.ok})) return unavailable();
        text("offline","Arquivos salvos no navegador");
        text("saved","Salve esta página nos favoritos. Os contos ficam no cache enquanto o navegador os mantiver. O controle exige internet.");
      }).catch(function(){clearTimeout(guard);unavailable()});
    });
    input("read", function () {
      screen("reading");
      update();
    });
    input("menu", function () {
      stop();
      screen("settings");
      update();
      nextPoll = 0;
    });
    input("pair", start);
    input("allow", approve);
    input("text", function () {
      act(state.playing ? "pause" : "play");
    });
    el("text").onkeydown = function (e) {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        el("text").click();
      }
    };
  } else {
    el("loginForm").onsubmit = function (e) {
      e.preventDefault();
      start();
    };
  }
  document.addEventListener("visibilitychange", function () {
    if (document.hidden && host && state.playing) {
      stop();
      update();
    }
    if (!document.hidden) nextPoll = 0;
  });
  update();
  setInterval(cycle, 200);
  if (direct) {
    screen("offer");
    start();
  }
})();
