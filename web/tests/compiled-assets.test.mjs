import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,mkdtempSync,rmSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {fileURLToPath} from 'node:url';
import vm from 'node:vm';
import {compileRuntimeAssets,runtimeNames,assetInventory} from '../scripts/compile-runtime.mjs';

const webRoot=fileURLToPath(new URL('../',import.meta.url));
const modules=process.env.GO_HTMX_UI_NODE_MODULES||join(webRoot,'node_modules');
const sha=bytes=>createHash('sha256').update(bytes).digest('hex');

test('compiled runtimes coexist with application lexical bindings and expose no helper globals',()=>{
 const context=vm.createContext({window:{addEventListener(){},matchMedia:()=>({matches:false,addEventListener(){}})},document:{readyState:'loading',addEventListener(){}}});
 const globals=Reflect.ownKeys(context);
 const names=[...'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ'];
 vm.runInContext('const '+names.map((name,index)=>name+'='+index).join(',')+';',context);
 for(const name of runtimeNames) {
  assert.doesNotThrow(()=>vm.runInContext(readFileSync(join(webRoot,'assets',name),'utf8'),context,{filename:name}));
 }
 assert.deepEqual(Reflect.ownKeys(context),globals,'compiler helpers escaped into global scope');
 assert.deepEqual(Array.from(vm.runInContext('['+names.join(',')+']',context)),names.map((_,index)=>index));
 assert.equal(context.window.GoHTMXUI.echartsFormat.compile({unit:'count'})(0),'0');
 for(const [namespace,method] of [['ui','setAppearance'],['feedback','openModal'],['echarts','render']])assert.equal(typeof context.window.GoHTMXUI[namespace][method],'function');
});

test('embedded authored runtimes reproduce the pinned compiler output without source or maps',()=>{
 const output=mkdtempSync(join(tmpdir(),'go-htmx-ui-compile-test-'));
 try {
  const names=compileRuntimeAssets({webRoot,modules,output});
  const provenance=JSON.parse(readFileSync(join(output,'compiled.provenance.json'),'utf8'));
  assert.equal(provenance.options.minify,true);
  assert.equal(provenance.options.sourcemap,false);
  assert.deepEqual(provenance.files.map(file=>file.name),runtimeNames);
  for(const name of names)assert.deepEqual(readFileSync(join(output,name)),readFileSync(join(webRoot,'assets',name)),name+' compilation drift');
  for(const file of provenance.files){
   const original=readFileSync(join(webRoot,file.source),'utf8').replaceAll('\r\n','\n');
   const compiled=readFileSync(join(output,file.name));
   assert.equal(sha(original),file.sourceSHA256);
   assert.equal(sha(compiled),file.sha256);
   assert.notEqual(compiled.toString(),original);
   assert.ok(compiled.length<Buffer.byteLength(original),file.name+' was not minified');
   assert.doesNotMatch(compiled.toString(),/sourceMappingURL|sourcesContent/);
  }
 }finally{rmSync(output,{recursive:true});}
});

test('distribution inventory rejects source file types and embedded source maps',()=>{
 const output=mkdtempSync(join(tmpdir(),'go-htmx-ui-inventory-test-'));
 try {
  writeFileSync(join(output,'source.templ'),'package web');
  assert.throws(()=>assetInventory(output,['source.templ']),/Unapproved distribution asset/);
  writeFileSync(join(output,'runtime.js'),'//# sourceMappingURL=data:application/json;base64,e30=');
  assert.throws(()=>assetInventory(output,['runtime.js']),/Source\/map/);
 }finally{rmSync(output,{recursive:true});}
});
