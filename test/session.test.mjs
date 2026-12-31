import assert from 'node:assert/strict';
import test from 'node:test';
import {exchange} from '../lib/sync.mjs';
const init=()=>({book:0,page:0,interval:45,limit:30,playing:false,seq:0});
test('Leitor Amazon só aceita comandos de página com o livro aberto e não publica dados do livro',async()=>{
 const send=setup(),reader=await send('create'),phone=await send('join',{},{pin:reader.pin});
 const state={...init(),book:2,kindle:true,selecting:true,title:'privado',page:99};
 assert.ok((await send('approve',reader,{state,confirm:phone.confirm})).connected);
 const cmd={action:'prev',seq:1,value:null};
 assert.equal((await send('send',phone,cmd)).error,'wait');
 const remote=(await send('poll',phone)).state;
 assert.ok(remote.kindle && remote.selecting && !remote.title && remote.page===0);
 assert.equal((await send('poll',reader,{state:{...state,kindle:false}})).error,'invalid');
 assert.ok((await send('poll',reader,{state:{...state,selecting:false}})).connected);
 assert.ok((await send('send',phone,{...cmd,action:'book',value:1})).error);
 assert.ok((await send('send',phone,cmd)).sent);
 assert.equal((await send('poll',reader)).cmd.action,'prev');
});
function setup(){
 const db=new Map();
 const send=(op,side={},fields={},time=0)=>exchange(db,{op,id:side.id,key:side.key,...fields},'local',time);
 return send;
}
test('Somente a sessão autorizada pode comandar o leitor', async()=>{
 const send=setup(),one=await send('create'),two=await send('create');
 const pair=await send('join',{},{pin:one.pin});
 assert.equal((await send('poll',pair)).connected,false);
 const command={action:'next',seq:1,value:null};
 assert.ok((await send('send',pair,command)).error);
 assert.ok((await send('approve',one,{confirm:'0000',state:init()})).error);
 assert.equal((await send('approve',one,{confirm:pair.confirm,state:init()})).connected,true);
 assert.ok((await send('join',{},{pin:one.pin})).error);
 assert.ok((await send('send',{id:two.id,key:pair.key},command)).error);
 assert.ok((await send('send',pair,{...command,action:'open'})).error);
 assert.ok((await send('send',pair,command)).sent);
 assert.equal((await send('poll',one)).cmd.action,'next');
 assert.equal((await send('poll',two)).connected,false);
 assert.ok((await send('send',pair,command)).error);
 await send('close',one);
 assert.equal((await send('poll',pair)).error,'gone');
});
test('O PIN expira e a perda da sessão não autoriza controle',async()=>{
 const send=setup(),one=await send('create');
 assert.ok((await send('join',{},{pin:one.pin},120001)).error);
 assert.equal((await send('poll',one,{},120001)).error,'gone');
});
test('O PIN pode ser autorizado antes do livro, sem enviar comandos à estante',async()=>{
 const send=setup(), reader=await send('create');
 const phone=await send('join',{},{pin:reader.pin});
 const state={...init(),book:2,selecting:true};
 assert.ok((await send('approve',reader,{confirm:phone.confirm,state})).connected);
 assert.equal((await send('poll',phone)).state.selecting,true);
 const next={action:'next',seq:1,value:null};
 assert.equal((await send('send',phone,next)).error,'wait');
 assert.equal((await send('poll',reader,{state:{...state,selecting:false}})).cmd,null);
 assert.equal((await send('send',phone,next)).sent,true);
});
test('O controle do KOReader não publica metadados nem permite trocar o livro',async()=>{
 const send=setup(),one=await send('create');
 const pair=await send('join',{},{pin:one.pin});
 const state={...init(),book:2,page:350,title:"privado",file:"local",cover:"imagem"};
 assert.equal((await send('approve',one,{state,confirm:pair.confirm})).connected,true);
 assert.ok((await send('send',pair,{action:'book',value:1,seq:1})).error);
 const share=(await send('poll',pair)).state;
 assert.equal(share.page,350);
 assert.equal(share.book,2);
 assert.ok(!('file' in share || 'cover' in share || 'title' in share));
 assert.ok((await send('send',pair,{action:'next',value:null,seq:1})).sent);
 assert.equal((await send('poll',one)).cmd.action,'next');
 assert.ok((await send('poll',one,{state:init()})).error);
 assert.equal((await send('poll',one,{},9000)).cmd,null);
 assert.ok((await send('close',pair)).closed);
 assert.equal((await send('poll',one)).error,'gone');
});
