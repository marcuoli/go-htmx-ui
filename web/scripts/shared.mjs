import {execFileSync} from 'node:child_process';
import {readFileSync} from 'node:fs';
import {join} from 'node:path';

// Go module verification covers both the compiler code and the npm lock.
// Resolve through go.mod so a build cannot silently use a sibling checkout.
const cwd=join(import.meta.dirname,'../..');
const name='github.com/marcuoli/htmx-ui-assets';
const go=(...args)=>execFileSync('go',args,{cwd,encoding:'utf8',env:{...process.env,GOWORK:'off'}});
const mod=JSON.parse(go('list','-m','-json',name));
if(mod.Replace||!mod.Version)throw Error('Use a published shared release');
const info=JSON.parse(go('mod','download','-json',name+'@'+mod.Version));
export const shared=info.Dir;
const read=file=>JSON.parse(readFileSync(join(shared,file)));
export const vendor=read('dist/vendor.json');
const pkg=read('package.json');
if(!info.Sum||'v'+pkg.version!==mod.Version)throw Error('Shared release mismatch');
const selected=go('list','-m','-f','{{.Version}}','github.com/evanw/esbuild').trim();
if(selected!=='v'+pkg.devDependencies.esbuild)throw Error('Go compiler dependency differs from the shared pin');
