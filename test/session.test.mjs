import assert from 'node:assert/strict';
import test from 'node:test';
import {exchange} from '../lib/sync.mjs';
const init=()=>({book:0,page:0,interval:45,limit:30,playing:false,seq:0});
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
