// Run with Playwright CLI against the showcase. Exercises compiled runtimes.
async (page) => {
 const origin=new URL(page.url()).origin, errors=[],external=[];
 const check=(value,message)=>{if(!value)throw new Error(message);};
 page.on('pageerror',error=>errors.push(error.message));
 // Classic application scripts may own lexical names that a minifier chooses
 // for helpers. Library snapshots must load alongside all these bindings.
 await page.addInitScript('const '+[...'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ'].map((name,index)=>name+'='+index).join(',')+';');
 await page.route('**/*',async route=>{
  if(new URL(route.request().url()).origin!==origin){external.push(route.request().url());await route.abort();}
  else await route.continue();
 });
 await page.goto(origin+'/themes');
 await page.waitForFunction(()=>window.GoHTMXUI?.ui&&window.echarts?.getInstanceByDom(document.querySelector('#theme-live-chart')));
 const root=page.locator('#theme-app'), toggle=root.locator('[data-ui-mode-toggle]').first();
 const mode=()=>root.getAttribute('data-ui-resolved-mode');
 const set=patch=>page.evaluate(patch=>GoHTMXUI.ui.setAppearance(document.querySelector('#theme-app'),patch),patch);
 await set({mode:'light'});
 await toggle.focus();await toggle.press('Enter');check(await mode()==='dark','Enter activation');
 await toggle.press('Space');check(await mode()==='light','Space activation');
 await toggle.locator('svg:not([hidden])').click();check(await mode()==='dark','SVG activation');
 check(await toggle.getAttribute('aria-label')==='Switch to light mode','Accessible action name');
 await page.reload();await page.waitForFunction(()=>document.querySelector('#theme-app')?.dataset.uiResolvedMode==='dark');
 await set({mode:'system'});await page.emulateMedia({colorScheme:'light'});await page.waitForFunction(()=>document.querySelector('#theme-app').dataset.uiResolvedMode==='light');
 await page.emulateMedia({colorScheme:'dark'});await page.waitForFunction(()=>document.querySelector('#theme-app').dataset.uiResolvedMode==='dark');
 const other=await page.context().newPage();
 try {
  await other.goto(origin+'/themes');await other.waitForFunction(()=>window.GoHTMXUI?.ui);
  await other.evaluate(()=>GoHTMXUI.ui.setAppearance(document.querySelector('#theme-app'),{mode:'light'}));
  await page.waitForFunction(()=>document.querySelector('#theme-app').dataset.uiMode==='light');
 } finally {await other.close();}
 const nested=await page.locator('#preview-ocean-dark').getAttribute('data-ui-mode');
 await set({mode:'dark',theme:'forest'});
 check(await page.locator('#preview-ocean-dark').getAttribute('data-ui-mode')===nested,'Nested root changed with outer root');
 await page.locator('#load-theme-fragment').click();
 await page.waitForFunction(()=>{const button=document.querySelector('#theme-fragment [data-ui-mode-toggle]');return button&&!button.disabled;});
 await page.locator('#theme-fragment [data-ui-mode-toggle]').click();
 const fragmentMode=await page.locator('#theme-fragment').getAttribute('data-ui-mode');
 await page.locator('#load-theme-fragment').click();
 await page.waitForFunction(mode=>document.querySelector('#theme-fragment')?.dataset.uiMode===mode,fragmentMode);
 const geometry=[];
 for(const width of [360,480,768,1280]) {
  await page.setViewportSize({width,height:1000});
  for(const theme of ['standard','ocean','forest'])for(const mode of ['light','dark'])for(const density of ['comfortable','compact']) {
   await set({theme,mode,density});
   const result=await toggle.evaluate(button=>{
    const svg=button.querySelector('svg:not([hidden])').getBoundingClientRect(),rect=button.getBoundingClientRect();
    return {glyph:[svg.width,svg.height],inside:rect.left>=0&&rect.right<=innerWidth};
   });
   check(result.glyph.every(size=>size===20)&&result.inside,'Appearance geometry '+JSON.stringify({width,theme,mode,density,result}));
   geometry.push({width,theme,mode,density});
  }
 }
 await page.emulateMedia({reducedMotion:'reduce'});
 check(await page.locator('.ghtui-status-dot').first().evaluate(node=>getComputedStyle(node,'::after').animationName)==='none','Reduced motion ring');
 const chart=await page.evaluate(()=>{const node=document.querySelector('#theme-live-chart'),instance=echarts.getInstanceByDom(node);GoHTMXUI.ui.setAppearance(document.querySelector('#theme-app'),{theme:'ocean'});return instance===echarts.getInstanceByDom(node);});
 check(chart,'Theme change replaced native chart');
 await page.goto(origin+'/feedback');await page.getByRole('button',{name:'Edit project',exact:true}).waitFor();
 const trigger=page.getByRole('button',{name:'Edit project',exact:true});
 await trigger.click();await page.waitForFunction(()=>document.querySelector('#edit-project').open);
 check(await page.locator('#edit-project').evaluate(node=>node.contains(document.activeElement)),'Modal focus');
 await page.keyboard.press('Escape');await page.waitForFunction(()=>!document.querySelector('#edit-project').open);
 check(await trigger.evaluate(node=>node===document.activeElement),'Modal return focus');
 const alert=page.locator('[data-ui-alert]').filter({hasText:'Changes saved'});
 await alert.locator('button').click();check(await alert.count()===0,'Alert dismissal');
 await page.locator('#show-server-toast').click();await page.waitForFunction(()=>document.querySelector('#feedback-toasts [data-ui-toast]'));
 await page.locator('#feedback-toasts [data-ui-toast] button').click();check(await page.locator('#feedback-toasts [data-ui-toast]').count()===0,'Toast dismissal');
 await page.locator('#load-feedback-fragment').click();await page.getByRole('button',{name:'Open fragment modal',exact:true}).click();
 await page.waitForFunction(()=>document.querySelector('#fragment-modal')?.open);await page.keyboard.press('Escape');
 await page.addInitScript(()=>{Object.defineProperty(window,'localStorage',{get(){throw new DOMException('Disabled','SecurityError');}});});
 await page.goto(origin+'/themes');await page.waitForFunction(()=>{const button=document.querySelector('#theme-app [data-ui-mode-toggle]');return button&&!button.disabled;});
 await set({mode:'light'});await toggle.click();check(await mode()==='dark','Unavailable storage broke appearance');
 check(!await page.locator('script[src*="htmx-ws"]').count(),'Unrelated page loaded WebSocket');
 check(!external.length&&!errors.length,JSON.stringify({external,errors}));
 return {geometryCases:geometry.length,keyboard:true,svg:true,system:true,persistence:true,crossTab:true,nested:true,dynamic:true,blockedStorage:true,reducedMotion:true,nativeChart:true,modal:true,alert:true,toast:true,external,errors};
}
