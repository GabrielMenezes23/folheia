-- Folheia for KOReader. Acts only on the foreground reader document.
local UI = require("ui/uimanager")
local Widget = require("ui/widget/container/widgetcontainer")
local Dialog = require("ui/widget/buttondialog")
local Info = require("ui/widget/infomessage")
local Event = require("ui/event")
local Share = require("pluginshare")
local time = require("ui/time")
local Folheia = Widget:extend{ name = "folheia", is_doc_only = true }
local intervals = {5, 10, 15, 30, 45, 60, 90, 120}
local limits = {0, 1, 10, 15, 30, 45, 60}

local function valid(x, choices)
    for _, n in ipairs(choices) do if n == x then return true end end
end
local function clock()
    return time.to_number(UI:getElapsedTimeSinceBoot())
end
local function say(msg)
    UI:show(Info:new{ text = msg, timeout = 3 })
end
local function minutes(n)
    return n == 0 and "Sem limite" or n.." min"
end

function Folheia:init()
    local secs = G_reader_settings:readSetting("folheia_interval", 45)
    local mins = G_reader_settings:readSetting("folheia_limit", 30)
    self.interval = valid(secs, intervals) and secs or 45
    self.limit = valid(mins, limits) and mins or 30
    self.seq = 0
    self.playing = false
    self.generation = 0
    self.turnTask = function() self:tick() end
    self.pollTask = function() self:poll() end
    self.ui.menu:registerToMainMenu(self)
end

function Folheia:addToMainMenu(items)
    items.folheia = {
        sorting_hint = "navi",
        text_func = function()
            return self.playing and ("Folheia  ·  "..self.interval.." s") or "Folheia"
        end,
        callback = function(menu)
            if menu and menu.closeMenu then menu:closeMenu() end
            self:panel()
        end,
    }
end

function Folheia:inBook()
    local top = UI:getTopmostVisibleWidget()
    return not self.closed and not self.sleeping and top == self.ui and self.ui.document ~= nil
end

function Folheia:setInterval(n)
    if not valid(n, intervals) then return end
    self.interval = n
    G_reader_settings:saveSetting("folheia_interval", n)
    self.nextTurn = clock() + n
    self:reschedule()
end

function Folheia:setLimit(n)
    if not valid(n, limits) then return end
    self.limit = n
    G_reader_settings:saveSetting("folheia_limit", n)
    self.left = nil
    self.finish = self.playing and n > 0 and clock() + n * 60 or nil
    self:reschedule()
end

function Folheia:reschedule()
    UI:unschedule(self.turnTask)
    if self.playing then
        local due = math.min(self.nextTurn, self.finish or math.huge)
        UI:scheduleIn(math.max(0.1, due - clock()), self.turnTask)
    end
end

function Folheia:start()
    if self.playing or self.closed or self.sleeping then return end
    if G_reader_settings:isTrue("autoturn_enabled") then
        say("Desative a virada automática do KOReader antes de iniciar o Folheia.")
        return
    end
    if not Share.pause_auto_suspend then
        Share.pause_auto_suspend = true
        self.keepAwake = true
    end
    self.playing = true
    self.nextTurn = clock() + self.interval
    self.finish = self.limit > 0 and clock() + (self.left or self.limit * 60) or nil
    self:reschedule()
end

function Folheia:pause()
    if self.playing and self.finish then self.left = math.max(0, self.finish - clock()) end
    self.playing = false
    self.finish = nil
    if self.keepAwake then Share.pause_auto_suspend = false; self.keepAwake = nil end
    UI:unschedule(self.turnTask)
end

function Folheia:turn(step)
    if not self:inBook() then return false end
    self.ui:handleEvent(Event:new("GotoViewRel", step))
    self.nextTurn = clock() + self.interval
    self:reschedule()
    return true
end

function Folheia:tick()
    if not self.playing then return end
    if self.finish and clock() >= self.finish then
        self:pause()
        self.left = nil
        say("Tempo de leitura encerrado.")
        return
    end
    if self.nextTurn <= clock() then
        if self:turn(1) then return end
        self.nextTurn = clock() + self.interval
    end
    self:reschedule()
end

function Folheia:onPageUpdate(page)
    if type(page) == "number" then self.page = page end
    if self.playing then
        self.nextTurn = clock() + self.interval
        self:reschedule()
    end
end

function Folheia:onEndOfBook()
    self:pause()
    self.left = nil
end

function Folheia:panel()
    local dialog
    local function button(label, fn)
        return { text = label, callback = function() UI:close(dialog); fn() end }
    end
    local function choose(list, render, setter)
        local box
        local rows = {}
        for j, n in ipairs(list) do
            local row = math.ceil(j / 2)
            rows[row] = rows[row] or {}
            table.insert(rows[row], { text = render(n), callback = function()
                UI:close(box)
                setter(self, n)
                self:panel()
            end })
        end
        box = Dialog:new{ title = "Folheia", buttons = rows }
        UI:show(box)
    end
    dialog = Dialog:new{
        title = "Folheia   ·   Leitura automática",
        title_align = "center",
        buttons = {
            { button(self.playing and "Pausar" or "Iniciar leitura", function()
                if self.playing then self:pause() else self:start() end
            end) },
            { button("Tempo por página  ·  "..self.interval.." s", function()
                choose(intervals, function(n) return n.." s" end, self.setInterval)
            end) },
            { button("Parar após  ·  "..minutes(self.limit), function()
                choose(limits, minutes, self.setLimit)
            end) },
            { button(self.session and "Desconectar iPhone" or "Conectar iPhone", function()
                if self.session then self:disconnect(true); say("Controle desligado.")
                else self:pair() end
            end) },
            { button("Voltar ao livro", function() end) },
        },
    }
    UI:show(dialog)
end

-- Optional internet connection. Only the page number and the four
-- playback fields below are sent. No titles, file paths or page content.
function Folheia:state()
    local page = self.page or (self.ui.view and self.ui.view.state and self.ui.view.state.page) or 1
    return {book=2, page=math.max(0, math.floor(tonumber(page) or 1) - 1),
            seq=self.seq, playing=self.playing, interval=self.interval, limit=self.limit}
end

local endpoint = "https://folheia-eight.vercel.app/api/sync"

-- The Kindle build of LuaSec 1.3.2 validates the chain, but its HTTPS
-- wrapper does not check host names. Only this fixed origin is allowed.
local function secureSocket(https, ca)
    local create = https.tcp{
        verify = "peer", cafile = ca, protocol = "any",
        options = {"all", "no_sslv2", "no_sslv3", "no_tlsv1", "no_tlsv1_1"},
    }
    return function()
        local conn = create()
        local connect = conn.connect
        function conn:connect(host, port)
            if host ~= "folheia-eight.vercel.app" or tonumber(port) ~= 443 then
                return nil, "Unexpected origin"
            end
            local ok, err = connect(self, host, port)
            if not ok then return nil, err end
            local cert = self:getpeercertificate()
            local extensions = cert and cert:extensions()
            local san = extensions and extensions["2.5.29.17"]
            for _, name in ipairs(san and san.dNSName or {}) do
                if name:lower() == host or name:lower() == "*.vercel.app" then
                    return 1
                end
            end
            return nil, "Certificate name mismatch"
        end
        return conn
    end
end

local function post(data, ca)
    local https = require("ssl.https")
    local http = require("socket.http")
    local ltn12 = require("ltn12")
    local json = require("json")
    if http.PROXY or not ca then return "" end
    local bytes = json.encode(data)
    local chunks = {}
    local size = 0
    https.TIMEOUT = 6
    local _, status = http.request{
        url = endpoint, method = "POST", create = secureSocket(https, ca), redirect = false,
        headers = { ["Content-Type"]="application/json", ["Content-Length"]=tostring(#bytes) },
        source = ltn12.source.string(bytes),
        sink = function(part)
            if part then
                size = size + #part
                if size > 2048 then return nil, "oversize" end
                chunks[#chunks+1] = part
            end
            return 1
        end,
    }
    return tonumber(status) == 200 and table.concat(chunks) or ""
end

-- Keep page turns independent of network latency. Read the bounded pipe
-- only when the KOReader worker has finished, including after disconnect.
function Folheia:request(payload, callback)
    local util = require("ffi/util")
    local json = require("json")
    local generation = self.generation
    local started = clock()
    local ca = self.path and (self.path .. "/cacert.pem")
    local success, pid, fd = pcall(util.runInSubProcess, function(_, pipe)
        local ok, bytes = pcall(post, payload, ca)
        util.writeToFD(pipe, ok and bytes or "", true)
    end, true)
    if not success or not pid or not fd or pid <= 0 then callback(nil); return end
    local terminated = false
    local function collect()
        if not util.isSubProcessDone(pid) then
            if not terminated and clock() - started > 10 then
                util.terminateSubProcess(pid)
                terminated = true
            end
            UI:scheduleIn(0.25, collect)
            return
        end
        local raw = util.readAllFromFD(fd)
        if generation ~= self.generation or self.closed then return end
        local ok, result = pcall(json.decode, raw or "")
        if ok and type(result) == "table" and not terminated then callback(result)
        else callback(nil) end
    end
    UI:scheduleIn(0.25, collect)
end

function Folheia:call(op, args, callback)
    local payload = args or {}
    payload.op = op
    payload.id, payload.key = self.session.id, self.session.key
    self:request(payload, callback)
end

function Folheia:hidePrompt()
    if self.prompt then
        local w = self.prompt
        self.prompt = nil
        UI:close(w)
    end
end

function Folheia:disconnect(notify, reason)
    local old = self.session
    self.generation = self.generation + 1
    UI:unschedule(self.pollTask)
    self:hidePrompt()
    self.active = false
    self.seq = 0
    self.session = nil
    self.deadline = nil
    self.signature = nil
    if notify and old and old.id then
        self:request({op="close", id=old.id, key=old.key}, function() end)
    end
    if reason then say(reason) end
end

function Folheia:ask(title, accept, label)
    self:hidePrompt()
    local rows = {}
    if accept then
        rows[1] = {{text=label, callback=function()
            self:hidePrompt()
            accept()
        end}}
    end
    rows[#rows+1] = {{text="Cancelar", callback=function() self:disconnect(true) end}}
    self.prompt = Dialog:new{title=title, title_align="center", buttons=rows, dismissable=false}
    UI:show(self.prompt)
end

function Folheia:pair()
    self:pause()
    self.seq = 0
    self.signature = nil
    self.session = {}
    self:ask("O controle requer internet. O Folheia envia a página atual, o intervalo, o temporizador e o estado da leitura. Não envia o texto nem o título.", function()
        self:ask("Conectando…")
        self:request({op="create"}, function(data)
            if not data or not data.id or not data.key or not data.pin then
                self:disconnect(false, "Sem conexão segura. Confira o Wi-Fi, a data e a versão do KOReader.")
                return
            end
            self.session = {id=data.id, key=data.key}
            self.deadline = clock() + 120
            self.errors = 0
            self:ask("No iPhone, abra\nfolheia-eight.vercel.app/i\n\nPIN   "..data.pin.."\n\nVálido por 2 minutos")
            UI:scheduleIn(1.5, self.pollTask)
        end)
    end, "Continuar")
end

function Folheia:authorize(code)
    self:ask("Confira o número no iPhone\n\n"..code.."\n\nAutorize somente se for igual.", function()
        if not self.deadline or clock() >= self.deadline then
            self:disconnect(true,"PIN expirado.")
            return
        end
        self:ask("Confirmando…")
        self:call("approve",{confirm=code, state=self:state()},function(r)
            self:hidePrompt()
            if not r or r.connected ~= true then
                self:disconnect(true, "Autorização expirada. Tente novamente.")
                return
            end
            self.active = true
            self.deadline = clock() + 3600
            self.heartbeat = 0
            UI:scheduleIn(0.35, self.pollTask)
        end)
    end, "Autorizar iPhone")
end

function Folheia:command(c)
    if type(c) ~= "table" or c.seq ~= self.seq + 1 then return end
    local a = c.action
    if a == "pause" then self:pause()
    elseif a == "interval" then self:setInterval(c.value)
    elseif a == "limit" then self:setLimit(c.value)
    elseif not self:inBook() then return
    elseif a == "play" then self:start()
    elseif a == "next" then self:turn(1)
    elseif a == "prev" then self:turn(-1)
    else return end
    self.seq = c.seq
end

function Folheia:poll()
    if not self.session or not self.session.id then return end
    if clock() >= self.deadline then self:disconnect(true, "Sessão expirada."); return end
    local payload = {}
    local sig
    if self.active then
        local s = self:state()
        sig = table.concat({s.seq, s.page, s.interval, s.limit, tostring(s.playing)}, "/")
        if self.signature ~= sig or clock() >= self.heartbeat then payload.state = s end
    end
    self:call("poll",payload,function(r)
        if not r then
            self.errors = self.errors + 1
            if self.errors >= 3 then
                self:disconnect(false, "Sem conexão. Controle desligado.")
                return
            end
            UI:scheduleIn(3, self.pollTask)
            return
        end
        self.errors = 0
        if r.error or (self.active and not r.connected) then
            self:disconnect(false, "Controle desconectado.")
            return
        end
        if self.active then
            if payload.state then self.signature = sig; self.heartbeat = clock()+10 end
            self:command(r.cmd)
        elseif type(r.confirm) == "string" and r.confirm:match("^%d%d%d%d$") then
            self:authorize(r.confirm)
            return
        end
        if self.session then
            local changed = type(r.cmd) == "table" and r.cmd.seq == self.seq and self.signature ~= nil
            UI:scheduleIn(changed and 0.8 or 1.5, self.pollTask)
        end
    end)
end

function Folheia:onSuspend()
    self.sleeping = true
    self:pause()
    self:disconnect(false)
end

function Folheia:onResume()
    self.sleeping = false
end

function Folheia:onCloseDocument()
    self.closed = true
    self:pause()
    self:disconnect(false)
end

Folheia.onCloseWidget = Folheia.onCloseDocument
return Folheia
