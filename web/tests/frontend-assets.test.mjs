import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,mkdtempSync,rmSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {join} from 'node:path';
import {tmpdir} from 'node:os';
import {fileURLToPath} from 'node:url';
import {copyFrontendAssets} from '../scripts/frontend-assets.mjs';
const webRoot=fileURLToPath(new URL('../',import.meta.url));
import {vendor} from '../scripts/shared.mjs';
const sha=bytes=>createHash('sha256').update(bytes).digest('hex');

test('embedded frontend runtimes and bundled notices reproduce exact official bytes',()=>{
 const output=mkdtempSync(join(tmpdir(),'go-htmx-ui-frontend-test-'));
 try {
  const names=copyFrontendAssets({output});
  for(const name of names)assert.deepEqual(readFileSync(join(output,name)),readFileSync(join(webRoot,'assets',name)),name+' differs from deterministic official snapshot');
  const provenance=JSON.parse(readFileSync(join(output,'frontend.provenance.json'),'utf8'));
  for(const record of provenance.packages){
   assert.match(record.source,/^https:\/\/registry\.npmjs\.org\//);assert.match(record.integrity,/^sha512-/);
   for(const [name,file] of Object.entries(record.files))assert.equal(sha(readFileSync(join(output,name))),file.sha256,name+' provenance hash');
  }
  assert.deepEqual(provenance.packages.slice(0,3).map(p=>[p.alias,p.version]),['htmx.org','htmx4','alpinejs'].map(name=>[name,vendor.dependencies[name].version]));
  assert.match(readFileSync(join(output,'alpine.LICENSE.txt'),'utf8'),/Caleb Porzio/);
  assert.ok(names.includes('alpine-vue-reactivity.LICENSE.txt'));assert.ok(names.includes('alpine-vue-shared.LICENSE.txt'));assert.ok(names.includes('tailwindcss.LICENSE.txt'));
 }finally{rmSync(output,{recursive:true});}
});

test('the adapter declares no independent frontend packages or private bundles',()=>{
 const pkg=JSON.parse(readFileSync(join(webRoot,'package.json')));
 for(const key of ['dependencies','devDependencies','optionalDependencies','peerDependencies','overrides']){
  assert.deepEqual(Object.keys(pkg[key]||{}),[]);
 }
 const {files}=JSON.parse(readFileSync(join(webRoot,'assets/asset-manifest.json')));
 assert.ok(!files.some(file=>/^ui-core(-ws)?\.js$/.test(file.name)));
});
