import assert from 'node:assert/strict';
import { test } from 'node:test';
import { Reader, compare, resolvePath, searchPaths } from '../dist/index.js';

const commit = '1'.repeat(40);
const newer = '2'.repeat(40);
const repo = 'example/project';
const repoPath = '/repos/' + repo;
const entry = (path, type, sha, size) => ({ path, type, sha, size, mode: type === 'tree' ? '040000' : '100644' });
const project = { full_name: repo, default_branch: 'main', visibility: 'public', private: false, archived: false };
const json = (value, headers) => Response.json(value, { headers });
const next = { link: '<https://api.github.com/example?page=2>; rel="next"' };

test('public discovery, branch and commit pagination, and failed refresh preserve cached results', async () => {
  let broken = false;
  const reader = new Reader(async url => {
    const { pathname, searchParams } = new URL(url);
    const first = searchParams.get('page') === '1';
    if (broken) return new Response(null, { status: 429 });
    if (pathname === '/users/example/repos') return first
      ? json([project, { ...project, private: true }], next)
      : json([{ ...project, full_name: 'example/other' }]);
    if (pathname === repoPath) return json(project);
    if (pathname.endsWith('/branches')) return first
      ? json([{ name: 'main', commit: { sha: commit } }], next)
      : json([{ name: 'dev/nested', commit: { sha: newer } }]);
    assert.equal(searchParams.get('sha'), commit);
    return json(first
      ? [{ sha: commit, parents: [{sha:newer},{sha:'3'.repeat(40)}], commit: { message: 'Merge', committer:{date:'2026-12-09T09:00:00Z'}, author:{name:'Author'} } }]
      : [{ sha: newer, parents: [], commit: { message: 'Initial' } }], first ? next : {});
  });
  assert.deepEqual((await reader.listRepositories('example')).map(r => r.fullName), [repo, 'example/other']);
  assert.equal((await reader.listBranches(repo))[1].name, 'dev/nested');
  await reader.cache.put('repo:'+repo+':history:'+commit+':1',{commits:[{sha:commit,message:'old cache'}]});
  const history=await reader.listCommits(repo, commit);
  assert.equal(history.next, 2);
  assert.deepEqual(history.commits[0],{sha:commit,message:'Merge',parents:[newer,'3'.repeat(40)],date:'2026-12-09T09:00:00Z',author:'Author'});
  assert.deepEqual((await reader.listCommits(repo, commit, 2)).commits[0].parents,[]);
  assert.equal((await reader.listCommits(repo, commit, 2)).next, undefined);
  broken = true;
  assert.deepEqual((await reader.listCommits(repo,commit)).commits,history.commits);
  await assert.rejects(reader.listRepositories('example', true), /limit/);
  assert.equal((await reader.listRepositories('example')).length, 2);
  await assert.rejects(reader.listBranches(repo, true), /limit/);
  assert.equal((await reader.listBranches(repo)).length, 2);
});

test('truncated tree, fixed reading, path search, same-SHA reuse, bounds, and revocation', async () => {
  let publicRepo = true;
  const requests = [];
  const reader = new Reader(async url => {
    const path = url.replace('https://api.github.com' + repoPath, '');
    requests.push(path);
    if (!path) return publicRepo ? json(project) : new Response(null, { status: 404 });
    if (path === '/branches/main') return json({ name: 'main', commit: { sha: newer } });
    if (path === '/commits/' + commit) return json({ sha: commit, commit: { tree: { sha: 'root' } } });
    if (path === '/commits/' + newer) return json({ sha: newer, commit: { tree: { sha: 'later' } } });
    if (path === '/git/trees/root?recursive=1') return json({ truncated: true, tree: [] });
    if (path === '/git/trees/root') return json({ tree: [entry('docs', 'tree', 'sub')] });
    if (path === '/git/trees/sub') return json({ tree: [entry('README.md', 'blob', 'blob', 4), entry('large.txt', 'blob', 'large', 99999999)] });
    if (path === '/git/trees/later?recursive=1') return json({ tree: [entry('moved.md', 'blob', 'blob', 4)] });
    if (path === '/git/blobs/blob') return json({ encoding: 'base64', content: btoa('test') });
    throw new Error(path);
  });
  const first = await reader.open(repo, commit);
  assert.equal(searchPaths(first, 'readme')[0].path, 'docs/README.md');
  assert.equal(await reader.resolveBranch(repo, 'main'), newer);
  const second = await reader.open(repo, newer);
  assert.equal(first.commit, commit);
  assert.deepEqual(compare(first, second).map(change => change.type), ['deleted', 'deleted', 'deleted', 'added']);
  await assert.rejects(first.readFile('docs/large.txt'), /limit/);
  assert.equal(new TextDecoder().decode(await first.readFile('docs/README.md')), 'test');
  await second.readFile('moved.md');
  assert.equal(requests.filter(path => path === '/git/blobs/blob').length, 1);
  publicRepo = false;
  await assert.rejects(reader.resolveBranch(repo, 'main'), /404/);
  await assert.rejects(first.readFile('docs/README.md'), /no longer/);
  assert.equal(await reader.cache.usage(), 0);
});

test('path resolution and cache least-recently-used eviction', async () => {
  assert.equal(resolvePath('docs/README.md', '../a%20b.svg#view'), 'a b.svg');
  for (const path of ['../../a', '%2Fetc', '//example.com', 'data:text/plain,test', '%gg', '..%5Cx']) {
    assert.equal(resolvePath('docs/README.md', path), undefined);
  }
  const { cache } = new Reader(undefined, 12);
  let tick = 0;
  const now = Date.now;
  Date.now = () => ++tick;
  try {
    await cache.put('a', '1234');
    await cache.put('b', '1234');
    await cache.get('a');
    await cache.put('c', '1234');
    assert.equal(await cache.get('a'), '1234');
    assert.equal(await cache.get('b'), undefined);
    assert.equal(await cache.usage(), 12);
    await cache.clear();
    assert.equal(await cache.usage(), 0);
  } finally { Date.now = now; }
});
