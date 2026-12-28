import {readFileSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {join} from 'node:path';
import {shared,vendor} from './shared.mjs';

// The Rust private bundles have a different global contract. Only the Go
// selection crosses this boundary, even when upstream adds other variants.
const names=[
 'alpine-vue-reactivity.LICENSE.txt','alpine-vue-shared.LICENSE.txt','alpine.LICENSE.txt','alpine.min.js',
 'echarts-d3.LICENSE.txt','echarts.LICENSE.txt','echarts.NOTICE.txt','echarts.min.js','echarts.provenance.json',
 'frontend.provenance.json','htmx-ws.LICENSE.txt','htmx-ws.min.js','htmx.LICENSE.txt','htmx.min.js',
 'htmx4-alpine-compat.min.js','htmx4.LICENSE.txt','htmx4.min.js','tailwindcss.LICENSE.txt',
 'tslib.CopyrightNotice.txt','tslib.LICENSE.txt','zrender.LICENSE.txt'
];
export function copyFrontendAssets({output,root=shared}){
 for(const name of names){
  const bytes=readFileSync(join(root,'dist/frameworks',name));
  if(createHash('sha256').update(bytes).digest('hex')!==vendor.files[name])throw Error('Shared framework mismatch: '+name);
  writeFileSync(join(output,name),bytes);
 }
 return names;
}
