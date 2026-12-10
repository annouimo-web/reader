import assert from 'node:assert/strict';
import {test} from 'node:test';
import {Reader,GitHubError} from '../dist/index.js';
const repo='example/project',sha='1'.repeat(40);
const publicRepo={full_name:repo,visibility:'public',private:false,default_branch:'main'};
const quota={limit:5000,remaining:4999,reset:Math.floor(Date.now()/1000)+3600};
test('credential validation, quotas, same public cache and invalid replacement',async()=>{
  const calls=[];
  const reader=new Reader(async(url,init)=>{
    assert.equal(new URL(url).origin,'https://api.github.com');
    const headers=new Headers(init.headers);const token=headers.get('Authorization');
    calls.push(token);
    if(token==='Bearer invalid')return new Response(null,{status:401});
    if(url.endsWith('/rate_limit'))return Response.json({resources:{core:quota}});
    if(url.includes('/users/'))return Response.json([{...publicRepo,archived:false},{...publicRepo,private:true}]);
    throw Error('unexpected request');
  });
  await reader.listRepositories('example');assert.equal(calls.at(-1),null);
  await reader.setToken('test_token');assert.equal(reader.authenticated,true);assert.deepEqual(reader.rateLimit,quota);
  assert.equal((await reader.listRepositories('example',true)).length,1);assert.equal(calls.at(-1),'Bearer test_token');
  await assert.rejects(reader.setToken('invalid'),/401/);assert.equal(reader.authenticated,true);
  await reader.setToken('');assert.equal(reader.authenticated,false);assert.equal(reader.rateLimit,undefined);
  assert.equal((await reader.listRepositories('example')).length,1);
});
test('authenticated uncached reads recheck public status and revoke snapshots',async()=>{
  let privateRepo=false,blobs=0;
  const reader=new Reader(async(url,init)=>{
    const path=new URL(url).pathname;
    if(path==='/repos/'+repo)return Response.json({...publicRepo,private:privateRepo,visibility:privateRepo?'private':'public'});
    if(path.includes('/commits/'))return Response.json({sha,commit:{tree:{sha:'tree'}}});
    if(path.includes('/git/trees/'))return Response.json({tree:[{path:'a.md',type:'blob',sha:'a',size:4,mode:'100644'}]});
    if(path.includes('/git/blobs/')){blobs++;return Response.json({encoding:'base64',content:btoa('test')});}
    throw Error(path);
  },undefined,'test_token');
  const snapshot=await reader.open(repo,sha);privateRepo=true;
  await assert.rejects(snapshot.readFile('a.md'),/public/);assert.equal(blobs,0);
  assert.equal(reader.isAccessible(repo),false);assert.equal(await reader.cache.usage(),0);
});
test('limit is recorded, subsequent uncached reads fail without sending more requests',async()=>{
  let requests=0;
  const reader=new Reader(async()=>{
    requests++;
    return new Response(null,{status:429,headers:{'retry-after':'60','x-ratelimit-limit':'60','x-ratelimit-remaining':'0','x-ratelimit-reset':String(quota.reset)}});
  });
  await assert.rejects(reader.listRepositories('example'),e=>e instanceof GitHubError&&e.limited);
  assert.equal(reader.coolingDown,true);assert.equal(reader.rateLimit.remaining,0);
  await assert.rejects(reader.listRepositories('another'),/limit/);assert.equal(requests,1);
});
test('manual cache cleanup uses last access and reports actual bytes',async()=>{
  const {cache}=new Reader();assert.equal(cache.capacity,128*1024*1024);
  const now=Date.now;let tick=100;Date.now=()=>tick;
  try{
    await cache.put('old','old');await cache.put('touched','keep');
    tick=200;await cache.get('touched');await cache.put('recent','new');
    assert.equal(await cache.usageBefore(150),5);
    assert.equal(await cache.clearBefore(150),5);
    assert.equal(await cache.get('old'),undefined);assert.equal(await cache.get('touched'),'keep');
    assert.equal(await cache.get('recent'),'new');assert.equal(await cache.usageBefore(150),0);
  }finally{Date.now=now;}
});
