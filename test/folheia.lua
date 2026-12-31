-- Minimal KOReader interface doubles. Run in the repository root with LuaJIT.
local moment, top, tasks, visits = 0, nil, {}, {}
local ui = { document = {}, view = {state={page=251}}, menu = {} }
function ui.menu:registerToMainMenu(w) self.plugin = w end
function ui:handleEvent(e)
    assert(e.kind=="GotoViewRel")
    table.insert(visits,e.direction)
    self.view.state.page=self.view.state.page+e.direction
    self.menu.plugin:onPageUpdate(self.view.state.page)
end
local wm={}
function wm:close(w) if w==top then top=ui end end
function wm:show(w) if not w.timeout then top=w end end
function wm:getTopmostVisibleWidget() return top end
function wm:getElapsedTimeSinceBoot() return moment end
function wm:unschedule(task) tasks[task]=nil end
function wm:scheduleIn(t,task) tasks[task]=moment+t end
local function advance(delta)
    local end_time=moment+delta
    repeat
        local key, deadline
        for task, at in pairs(tasks) do
            if at<=end_time and (not deadline or at<deadline) then key,deadline=task,at end
        end
        if not key then break end
        tasks[key]=nil
        moment=deadline
        key()
    until false
    moment=end_time
end
G_reader_settings={
    readSetting=function(self,k,d) return self[k] or d end,
    saveSetting=function(self,k,v) self[k]=v end,
    isTrue=function(self,k) return self[k]==true end,
}
local dialog = {new=function(_,args) return args end}
package.loaded['ui/uimanager']=wm
package.loaded['ui/widget/container/widgetcontainer']={extend=function(_,w)return w end}
package.loaded['ui/widget/buttondialog']=dialog
package.loaded['ui/widget/infomessage']=dialog
package.loaded['ui/event']={new=function(_,k,d)return {kind=k,direction=d}end}
package.loaded.pluginshare={}
package.loaded['ui/time']={to_number=tonumber}
local plugin=dofile('folheia.koplugin/main.lua')
local meta=dofile('folheia.koplugin/_meta.lua')
assert(plugin.name==meta.name and plugin.is_doc_only)
plugin.ui=ui
top=ui
plugin:init()
local menu={}
plugin:addToMainMenu(menu)
menu.folheia.callback()
top.buttons[2][1].callback()
top.buttons[1][1].callback()
assert(plugin.interval==5)
top.buttons[1][1].callback()
advance(4.95)
assert(#visits==0)
advance(0.1)
assert(#visits==1 and visits[1]==1)
top={}
advance(5)
assert(#visits==1)
top=ui
plugin:onSuspend()
advance(50)
assert(not plugin.playing and #visits==1 and not package.loaded.pluginshare.pause_auto_suspend)
plugin:onResume()
plugin:setLimit(1)
plugin:start()
advance(60)
assert(not plugin.playing and #visits==12)
plugin:setInterval(45)
plugin:command({seq=1,action="prev"})
plugin:command({seq=1,action="prev"})
assert(#visits==13 and visits[13]==-1)
plugin:command({seq=2,action="book",value=0})
assert(plugin.seq==1)
plugin:command({seq=2,action="play"})
assert(plugin.playing)
plugin:command({seq=3,action="pause"})
assert(not plugin.playing)
print("OK: settings, clock, foreground, menu lock, suspend, stop, sequence")
-- No TLS or device access performed by this unit test.
local calls=0
local answer={}
function plugin:request(p,cb)
    calls=calls+1
    if p.op=="create" then cb({key="token",id="room",pin="999999"})
    elseif p.op=="approve" then
        assert(p.confirm=="9999" and p.state.book==2 and p.state.seq==0)
        cb({connected=true})
    elseif p.op=="poll" then
        if self.active then cb(answer) else cb({connected=false,confirm="9999"}) end
    else assert(p.op=="close") end
end
plugin:pair()
assert(calls==0)
top.buttons[1][1].callback()
assert(calls==1 and not plugin.active)
advance(2)
assert(not plugin.active and #visits==13)
top.buttons[1][1].callback()
assert(plugin.active)
answer={connected=true,cmd={seq=1,action="next"}}
advance(3)
assert(#visits==14)
plugin:onCloseDocument()
advance(4)
assert(#visits==14 and not plugin.session and not plugin.playing and next(tasks)==nil)
print('OK: voluntary pairing, explicit approval, remote control, close')
