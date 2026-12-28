import {spawnSync} from 'node:child_process';
import {mkdtempSync,writeFileSync,copyFileSync,rmSync,mkdirSync} from 'node:fs';
import {join,resolve,isAbsolute} from 'node:path';
import {tmpdir} from 'node:os';
import {shared,vendor} from './shared.mjs';
import {copyFrontendAssets} from './frontend-assets.mjs';
import {copyRuntimeAssets,assetInventory,embedSource} from './compile-runtime.mjs';

const webRoot=resolve(import.meta.dirname,'..');
const args=process.argv.slice(2);let output,promote=args.length===0;
for(let i=0;i<args.length;i++){
 if(args[i]==='--output-dir' && args[i+1] && isAbsolute(args[i+1]))output=resolve(args[++i]);
 else if(args[i]==='--write-source')promote=true;
 else throw new Error('Use --output-dir ABSOLUTE_PATH and optional --write-source.');
}
const scratch=mkdtempSync(join(tmpdir(),'go-htmx-ui-assets-'));
function run(command,args,cwd){
 const result=spawnSync(command,args,{cwd,stdio:'inherit'});
 if(result.error)throw result.error;
 if(result.status!==0)throw Error('Shared toolchain failed: '+result.status);
}
try {
 output=output||join(scratch,'output');mkdirSync(output,{recursive:true});
 // Install the exact upstream lock outside both the checkout and module cache.
 // Copy individual files so read-only module directory modes cannot prevent cleanup.
 mkdirSync(join(scratch,'tools'));
 for(const name of ['package.json','package-lock.json','tools/styles.mjs','tools/theme-css.mjs']){
  copyFileSync(join(shared,name),join(scratch,name));
 }
 if(!process.env.npm_execpath)throw Error('Run npm --prefix web run build');
 run(process.execPath,[process.env.npm_execpath,'ci','--prefix',scratch,'--ignore-scripts','--no-fund'],scratch);
 run(process.execPath,[join(scratch,'tools/styles.mjs'),join(output,'ui.css')],webRoot);
 const names=['ui.css',...copyFrontendAssets({output}),...copyRuntimeAssets({webRoot,output})];
 writeFileSync(join(output,'asset-manifest.json'),JSON.stringify(assetInventory(output,names),null,2)+'\n');
 names.push('asset-manifest.json');
 if(promote){
  for(const name of names)copyFileSync(join(output,name),join(webRoot,'assets',name));
  writeFileSync(join(webRoot,'embedded_assets.go'),embedSource(names));
 }
 console.log('Verified shared assets',vendor.versions);
}finally{rmSync(scratch,{recursive:true,force:true});}
