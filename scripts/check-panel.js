// Run with Playwright CLI on scripts/preview-panel.go only.
// The same script exercises mouse or touch according to the device profile.
async page=>{
  const base=page.url().split('?')[0];
  if(!/^http:\/\/127\.0\.0\.1:\d+\/app\/heyplay$/.test(base))throw Error('Use the local panel preview');
  const assert=(ok,where)=>{if(!ok)throw Error(where)};
  const layout=()=>page.evaluate(()=>[...document.querySelectorAll('.hero,#settings .row,.foot,.tools')].map(el=>el.getBoundingClientRect().top));
  const touch=await page.evaluate(()=>navigator.maxTouchPoints>0||matchMedia('(pointer:coarse)').matches);
  const click=async el=>touch?el.tap({timeout:3000}):el.click({timeout:3000});
  const ready=()=>page.locator('main:not([aria-busy])').waitFor({state:'attached',timeout:4000});
  const active=()=>page.locator('#settings input:checked').evaluateAll(all=>all.map(e=>e.name).join(' '));
  const all='airplay dlna miplay auto';
  const pickers=page.locator('.choose');
  const press=async selector=>{await click(page.locator(selector));await ready()};
  const posts=[];
  const record=req=>{if(req.method()==='POST')posts.push(req.url())};
  page.on('request',record);
  try{
    await page.goto(base+'?state=running');
    await page.locator('#bt-summary').getByText('未检测到蓝牙').waitFor({timeout:3000});
    const first=await page.evaluate(()=>performance.timeOrigin);
    const sizes=[[320,500],[375,667],[390,748],[393,751],[430,820],[1100,596]];
    for(const [width,height] of sizes){
      await page.setViewportSize({width,height});
      const result=await page.evaluate(()=>[document.documentElement.scrollWidth-innerWidth,
        document.documentElement.scrollHeight-innerHeight,
        [...document.querySelectorAll('#settings .row')].every(r=>r.getBoundingClientRect().height>=44),
        [...document.querySelectorAll('svg.glyph use')].every(el=>document.querySelector(el.getAttribute('href')))]);
      assert(result[0]<=1&&result[1]<=1&&result[2]&&result[3],width+'px '+JSON.stringify(result));
    }
    await page.setViewportSize({width:390,height:748});
    const before=await layout();
    await page.setViewportSize({width:390,height:667});
    assert(JSON.stringify(before)===JSON.stringify(await layout()),'vertical shift');
    const rings=()=>page.evaluate(()=>[...document.querySelectorAll('#settings .row')].filter(el=>getComputedStyle(el,'::after').outlineStyle==='solid').length);
    for(let i=0;i<2;i++){
      await click(pickers.nth(i));
      const close=page.locator('dialog[open] .round');
      assert(await close.evaluate(el=>getComputedStyle(el).outlineStyle==='none'),'pointer left an outline on dialog close');
      const selected=page.locator('.option[aria-pressed=true] .check svg');
      assert(await selected.count()===1,'selection');
      await click(page.getByRole('button',{name:'取消选择'}));
      assert(await rings()===0,'touch or pointer left a focus outline');
    }
    if(!touch){
      await page.keyboard.press('Tab');
      await page.keyboard.press('Shift+Tab');
      assert(await rings()===1,'keyboard focus');
      await page.keyboard.press('Enter');
      await page.locator('dialog[open] .round').waitFor({state:'visible',timeout:2000});
      assert(await page.locator('dialog[open] .round').evaluate(el=>getComputedStyle(el).outlineStyle==='solid'),'keyboard dialog focus');
      await page.keyboard.press('Escape');
    }
    await press('#bluetooth-button');
    await press('#bt-recheck');
    await page.locator('#bt-recheck:not([aria-busy])').waitFor({timeout:3000});
    await press('#bt-close');
    await press('#help');
    await press('#dismiss');
    assert(posts.length===0&&await active()===all,'dialog changed settings');
    await press('[name=dlna]');
    assert(await active()==='airplay miplay auto','disable DLNA');
    await press('.power');
    assert(await active()==='auto','stop all');
    await press('[name=dlna]');
    assert(await active()==='dlna auto','enable DLNA alone');
    await press('[name=dlna]');
    assert(await active()==='auto','stop last protocol');
    await press('.power');
    assert(await active()===all,'start all');
    for(let i=0;i<2;i++){
      await click(pickers.nth(i));
      await click(page.locator('.option').nth(1));
      await ready();
      assert((await pickers.nth(i).getAttribute('aria-label')).includes(i===0?'3.5 mm':'eth1'),'route change');
    }
    await press('[name=auto]');
    assert(await active()==='airplay dlna miplay','automatic');
    assert(posts.length===8&&posts.every(url=>url===base+'/control'),'post count '+posts.length);
    assert(first===await page.evaluate(()=>performance.timeOrigin),'unexpected page navigation');
    assert(JSON.stringify(before)===JSON.stringify(await layout()),'row moved after submit');
    await page.goto(base);
    assert(await active()==='airplay dlna miplay','saved settings');
    await page.goto(base+'?state=idle');
    await press('.power');
    await click(page.locator('.option').first());
    await page.locator('#choice-title').getByText('网络接口').waitFor({timeout:2000});
    await click(page.locator('.option').first());await ready();
    assert(await active()===all,'initial selection starts all');
    await page.goto(base+'?state=idle');
    await press('[name=dlna]');
    await click(page.locator('.option').first());
    await click(page.locator('.option').first());await ready();
    assert(await active()==='dlna auto','initial selection starts DLNA only');
    await page.goto(base+'?state=idle');
    await press('.power');
    await click(page.locator('.option').first());
    await click(page.getByRole('button',{name:'取消选择'}));
    await click(pickers.nth(1));
    await click(page.locator('.option').first());await ready();
    assert(await active()==='auto','cancelled start must stay off');
    const operations=posts.length;
    for(const state of ['running','playing','idle']){
      await page.goto(base+'?state='+state);
      await press('#diagnose');
      await page.waitForFunction(()=>document.querySelector('#diag-signal').innerText!=='—');
      const test=page.locator('#output-check');
      assert(posts.length===operations+(state==='running'?0:1),'passive dialog opened ALSA');
      if(state==='running'){
        await click(test);
        await page.locator('#diag-result').getByText(/模拟检查通过/).waitFor({timeout:3000});
        assert(posts.length===operations+1&&await active()===all,'probe changed settings');
      }else{
        assert(!await test.isEnabled(),'probe allowed during '+state);
      }
      await press('#diagnostics .round');
    }
    return {touch,layouts:sizes.length,operations,reloadsDuringControls:0,diagnosticStates:3};
  }finally{
    page.off('request',record);
  }
}
