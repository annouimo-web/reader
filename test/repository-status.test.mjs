import {test} from 'node:test';
import assert from 'node:assert/strict';
import {Reader} from '../dist/index.js';
const repo='example/project',base='https://api.github.com/repos/'+repo;
test('repository status is explicit, read-only, uncached and public-only',async()=>{
 const calls=[];let privateRepo=false;
 const reader=new Reader(async(input,init)=>{
  const url=String(input);calls.push(url);assert.equal(init?.method??'GET','GET');
  if(url===base)return Response.json({full_name:repo,private:privateRepo,visibility:privateRepo?'private':'public'});
  if(url===base+'/actions/runs?per_page=10')return Response.json({workflow_runs:[{id:1,name:'Check',head_branch:'main',status:'completed',conclusion:'success',updated_at:'2026-12-10'}]});
  if(url===base+'/pages')return Response.json({html_url:'https://example.github.io/project/',status:'built'});
  throw Error('unexpected URL');
 });
 assert.equal((await reader.repositoryActions(repo))[0].id,1);
 assert.equal((await reader.repositoryPages(repo)).url,'https://example.github.io/project/');
 await reader.repositoryActions(repo);
 assert.equal(calls.filter(x=>x.includes('/actions/')).length,2);
 privateRepo=true;
 await assert.rejects(reader.repositoryActions(repo),/not public/);
 assert.equal(calls.filter(x=>x.includes('/actions/')).length,2);
});
