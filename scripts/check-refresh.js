// Run against scripts/preview-panel.go only. Simulate changing hardware and
// delayed network responses without access to speakers, NAS or microphones.
async page=>{
  const base=page.url().split('?')[0];
  if(!/^http:\/\/127\.0\.0\.1:\d+\/app\/heyplay$/.test(base))throw Error('Use the local panel preview');
  const assert=(ok,where)=>{if(!ok)throw Error(where)};
  const touch=await page.evaluate(()=>navigator.maxTouchPoints>0||matchMedia('(pointer:coarse)').matches);
  const click=async q=>touch?page.locator(q).tap():page.locator(q).click();
  const level='#mixer .level:not([hidden]) input';
  const until=fn=>page.waitForFunction(fn,null,{timeout:4000});
  const respond=(route,data)=>route.fulfill({status:200,contentType:'application/json',body:JSON.stringify(data)});
  const refresh=async()=>{
    const state=page.waitForResponse(base+'/state',{timeout:4000});
    await page.evaluate(()=>document.dispatchEvent(new Event('visibilitychange')));
    await (await state).finished();
    await page.evaluate(()=>new Promise(ok=>requestAnimationFrame(()=>requestAnimationFrame(ok))));
  };
  const submit=async n=>page.locator(level).evaluate((e,n)=>{
    e.value=n;e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}));
  },n);
  let posts=0,reads=0;
  const calls=req=>{if(req.method()==='POST')posts++};
  page.on('request',calls);
  const handlers=[];
  async function intercept(url,fn){await page.route(url,fn);handlers.push([url,fn])}
  let release;
  try{
    const idle=await (await page.request.get(base+'?state=idle')).text();
    await page.goto(base+'?state=no-output');
    const rev=await page.locator('[name=rev]').inputValue();
    const html=idle.replace(/name="rev" value="[^"]*"/,'name="rev" value="'+rev+'"');
    const loaded=await page.evaluate(()=>performance.timeOrigin);
    assert(await page.locator('#device').isDisabled(),'unexpected initial speaker');
    await click('#settings .picker:nth-child(2) .choose');
    await click('#chooser .option:nth-child(2)');
    const host=await page.locator('#host').inputValue();
    assert(host&&posts===0,'incomplete draft persisted');
    await click('#settings .picker:nth-child(2) .choose');
    let hotplug=true;
    await intercept(base+'/state',r=>hotplug?respond(r,{revision:rev,inventory:'preview-idle',active:'',problem:''}):r.continue());
    await intercept(base,r=>{
      reads++;
      return hotplug?r.fulfill({status:200,contentType:'text/html',body:html}):r.continue();
    });
    await refresh();
    assert(reads===0&&await page.locator('#chooser').isVisible(),'poll discarded open chooser');
    await click('#chooser .round');
    await refresh();
    await until(()=>!document.querySelector('#device').disabled);
    assert(host===await page.locator('#host').inputValue(),'hotplug lost pending network');
    assert(!await page.locator('#device').inputValue()&&posts===0,'auto-selected or started a speaker');
    assert(loaded===await page.evaluate(()=>performance.timeOrigin),'page reloaded on hotplug');
    await refresh();
    assert(reads===1,'unchanged hardware caused another redraw');
    hotplug=false;
    await page.goto(base+'?state=running');
    await page.request.get(base+'?state=partial');
    await page.locator(level).dispatchEvent('pointerdown',{pointerId:17});
    await refresh();
    assert(reads===1,'poll replaced an active slider');
    await page.locator(level).dispatchEvent('pointercancel',{pointerId:17});
    await refresh();
    await until(()=>!document.querySelector('[name=miplay]').checked);
    assert(reads===2&&posts===0,'wrong number of refreshes');
    // Stop a failed edit in between its POST and the reconciliation GET.
    await page.goto(base+'?state=running');
    const waiting=new Promise(ok=>{release=ok});
    let started;
    const received=new Promise(ok=>{started=ok});
    await intercept(base+'/control',r=>r.fulfill({status:409,body:'conflict'}));
    await intercept(base,async r=>{started();await waiting;await r.continue()});
    await submit(44);
    await Promise.race([received,page.waitForTimeout(2000)]);
    assert(await page.locator('#mixer').evaluate(e=>e.inert),'recovery left slider enabled');
    await submit(99);
    release();
    await until(()=>!document.querySelector('#mixer').hasAttribute('aria-busy'));
    assert(await page.locator(level).inputValue()==='30','failed volume not reconciled');
    assert(await page.locator('#notice').isVisible()&&posts===1,'failed volume replayed');
    await page.unroute(...handlers.pop());await page.unroute(...handlers.pop());
    await submit(26);
    await until(()=>!document.querySelector('#mixer').hasAttribute('aria-busy'));
    assert(posts===2&&await page.locator(level).inputValue()==='26','queued stale volume replayed on next input');
    assert(await page.locator('#notice').isHidden(),'confirmed level kept stale warning');
    await page.goto(base+'?state=multi-playing');
    assert(await page.locator('.activity:visible').count()===2,'parallel sources not marked');
    await click('#mixer .level:not([hidden]) .output-label');
    assert(await page.locator('#chooser .option').filter({hasText:'接收中'}).count()===2,'active speakers missing from volume picker');
    await click('#chooser .round');
    await page.request.get(base+'?state=playing');
    await refresh();
    await until(()=>document.getElementById('active').textContent==='小米妙播');
    assert(await page.locator('.activity:visible').count()===1&&await page.locator('label.row').filter({hasText:'小米妙播'}).locator('.activity').isVisible(),'handoff kept old indicators');
    await page.goto(base+'?state=replaced');
    await click('#assign-open');
    assert(await page.locator('#assign-save').isDisabled(),'changed DAC accepted without confirmation');
    await click('#assign [data-protocol="dlna"]');
    assert(await page.locator('#chooser .option[aria-pressed=true]').count()===0,'replacement appeared selected');
    const replacement=page.locator('#chooser .option').filter({hasText:'Replacement'});
    if(touch)await replacement.tap();else await replacement.click();
    assert(await page.locator('#assign-save').isEnabled(),'cannot select replacement DAC');
    const request=page.waitForRequest(base+'/control',{timeout:4000});
    await click('#assign-save');
    const sent=new URLSearchParams((await request).postData());
    assert(sent.get('dlna_confirm')==='1'&&sent.has('inventory')&&!sent.has('airplay_confirm'),'wrong route confirmed');
    await until(()=>!document.querySelector('main').hasAttribute('aria-busy'));
    assert(await page.locator('#notice').isHidden(),'replacement not applied');
    await page.goto(base+'?state=interrupted');
    await refresh();
    assert(await page.locator('#active').innerText()==='接收已中断','dead receiver shown as ready');
    await click('.power');
    await until(()=>document.querySelector('main').dataset.mode==='off');
    assert(await page.locator('#active').innerText()==='服务已关闭','cannot stop after interruption');
    // A draft must not select a newly attached audio device just because
    // the kernel assigned it the same name and slot.
    await page.goto(base+'?state=idle');
    const current=await page.locator('[name=rev]').inputValue();
    const newHardware=idle.replace(/name="rev" value="[^"]*"/,'name="rev" value="'+current+'"')
      .replace(/name="inventory" value="[^"]*"/,'name="inventory" value="new-hardware"')
      .replace(/data-identity="[^"]*"/g,'data-identity="different-port"');
    await click('#settings .picker:first-child .choose');
    await click('#chooser .option:first-child');
    await click('#chooser .round');
    assert(await page.locator('#device').inputValue(),'speaker draft missing');
    await intercept(base+'/state',r=>respond(r,{revision:current,inventory:'new-hardware',active:'',problem:''}));
    await intercept(base,r=>r.fulfill({status:200,contentType:'text/html',body:newHardware}));
    await refresh();
    await until(()=>document.querySelector('[name=inventory]').value==='new-hardware');
    assert(!await page.locator('#device').inputValue()&&posts===4,'draft followed an unrelated replacement');
    await page.unroute(...handlers.pop());await page.unroute(...handlers.pop());
    await page.goto(base+'?state=replaced');
    await click('#settings .picker:first-child .choose');
    const nextSpeaker=page.locator('#chooser .option').filter({hasText:'Replacement'});
    assert((await nextSpeaker.innerText()).includes('同时更新 DLNA'),'affected pin not disclosed');
    const selected=page.waitForRequest(base+'/control',{timeout:4000});
    if(touch)await nextSpeaker.tap();else await nextSpeaker.click();
    assert(new URLSearchParams((await selected).postData()).get('device_confirm')==='1','explicit default selection lost');
    await until(()=>!document.querySelector('main').hasAttribute('aria-busy'));
    assert((await page.locator('[name=dlna_output]').getAttribute('data-replaced'))!=='1','confirmed pin still marked as replaced');
    // A failed POST and reconciliation GET must lock the controls only
    // while the panel is offline. Reconnect by reading, never by replaying.
    for(const operation of ['level','stop']){
      await page.goto(base+'?state=running');
      const before=posts;
      let offline=true;
      await intercept(base,r=>offline?r.abort():r.continue());
      await intercept(base+'/control',async r=>{
        if(operation==='stop')await r.fetch({maxRedirects:0});
        await r.abort();
      });
      if(operation==='stop')await click('.power');else await submit(98);
      await until(()=>document.querySelector('#settings fieldset').disabled&&!document.querySelector('main').hasAttribute('aria-busy')&&!document.querySelector('#mixer').hasAttribute('aria-busy'));
      assert(await page.locator('.power').isDisabled(),'unknown result left controls enabled');
      offline=false;
      await page.evaluate(()=>window.dispatchEvent(new Event('online')));
      await until(()=>!document.querySelector('#settings fieldset').disabled);
      assert(!await page.locator('#mixer').evaluate(e=>e.inert)&&posts===before+1,'pending operation replayed');
      if(operation==='level')assert(await page.locator(level).inputValue()==='30','offline volume propagated');
      else assert(await page.locator('main').getAttribute('data-mode')==='off','lost stop response ignored');
      await page.unroute(...handlers.pop());await page.unroute(...handlers.pop());
    }
    return {touch,reads,posts};
  }finally{
    release?.();
    for(const pair of handlers.reverse())await page.unroute(...pair);
    page.off('request',calls);
  }
}
