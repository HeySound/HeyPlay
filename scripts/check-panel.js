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
  const posts=[],forms=[];
  const record=req=>{
    if(req.method()==='POST'){
      posts.push(req.url());
      forms.push(new URLSearchParams(req.postData()));
    }
  };
  page.on('request',record);
  try{
    await page.goto(base+'?state=running');
    await page.locator('#bt-summary').getByText('未检测到蓝牙').waitFor({timeout:3000});
    const first=await page.evaluate(()=>performance.timeOrigin);
    const sizes=[[320,500],[360,600],[360,640],[375,667],[390,748],[393,751],[414,703],[430,820],[600,812],[768,648],[820,590],[1100,596]];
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
        assert(!await test.isEnabled()&&!await page.locator('#test-tone').isEnabled(),'probe allowed during '+state);
      }
      await press('#diagnostics .round');
    }
    const routed=key=>page.locator('#assign [data-protocol="'+key+'"]');
    const tab=key=>page.locator('#diag-tabs [data-protocol="'+key+'"]');
    const choice=async(key,label)=>{
      await click(routed(key));
      await click(page.locator('#chooser .option').filter({hasText:label}));
    };
    const matches=async(selector,pattern)=>{
      await page.locator(selector).filter({hasText:pattern}).waitFor({timeout:3000});
    };
    const enabled=async(id)=>page.locator(id+':enabled').waitFor({timeout:3000});
    const assignmentStart=posts.length;
    await press('#assign-open');
    assert(await page.locator('#assign').isHidden(),'empty settings allowed assignment');
    await page.goto(base+'?state=running');
    const origin=await page.evaluate(()=>performance.timeOrigin);
    await press('#assign-open');
    await choice('dlna','3.5 mm');
    await click(routed('miplay'));
    await click(page.getByRole('button',{name:'取消选择'}));
    assert((await routed('dlna').innerText()).includes('3.5 mm'),'closing nested chooser lost draft');
    await click(page.getByRole('button',{name:'取消分配'}));
    await press('#assign-open');
    assert(!await page.locator('#assign-save').isEnabled()&&posts.length===assignmentStart,'cancelled assignment persisted');
    await choice('dlna','3.5 mm');
    await choice('miplay','FiiO');
    await press('#assign-save');
    const assigned=forms[assignmentStart];
    assert(posts.length===assignmentStart+1&&assigned.get('action')==='assign'&&
      assigned.get('airplay_output')===''&&assigned.get('dlna_output').includes('PCH')&&assigned.get('miplay_output').includes('DAC'),'assignment not atomic');
    await matches('#assign-count',/3 路/);
    assert(await active()===all&&origin===await page.evaluate(()=>performance.timeOrigin),'assignment restarted panel or changed switches');
    await press('#diagnose');
    await matches('#diag-device',/Audioengine/);
    await click(tab('dlna'));
    await matches('#diag-device',/3.5 mm/);
    const mic=page.locator('#mic-input');
    const pickMic=async label=>{
      await click(page.locator('#mic-choose'));
      await click(page.locator('#chooser .option').filter({hasText:label}));
    };
    assert(await mic.inputValue()===''&&await mic.isEnabled(),'mic should start off');
    await pickMic('Studio Mic');
    await matches('#tone-tip',/最多 3 秒/);
    await press('#output-check');
    await matches('#diag-result',/模拟检查通过/);
    assert(forms.at(-1).get('protocol')==='dlna'&&!forms.at(-1).has('mic'),'wrong probe route or recording while silent');
    await enabled('#output-check-all');
    await click(tab('miplay'));
    await matches('#diag-device',/FiiO/);
    assert(!(await page.locator('#diag-result').innerText()).includes('通过'),'stale probe result on different output');
    assert(await mic.inputValue()==='','mic retained across routes');
    await pickMic('Analog');
    await press('#output-check-all');
    await matches('#diag-result',/共 3 路/);
    assert(forms.at(-1).get('action')==='check-all'&&!forms.at(-1).has('mic')&&posts.length===assignmentStart+3,'wrong simultaneous probe');
    await press('#diagnostics .round');
    await press('[name=airplay]');
    await press('#diagnose');
    await matches('#diag-device',/3.5 mm/);
    assert(await tab('airplay').count()===0&&await tab('dlna').getAttribute('aria-pressed')==='true','inactive diagnostic tab');
    await press('#diagnostics .round');
    await press('.power');
    await page.goto(base);
    await press('#assign-open');
    assert((await routed('dlna').innerText()).includes('3.5 mm')&&(await routed('miplay').innerText()).includes('FiiO'),'missing saved assignment');
    await press('#assign-reset');
    await press('#assign-save');
    assert(await active()==='auto'&&await page.locator('#assign-count').isHidden(),'reset started receiver');
    await press('.power');
    await press('#diagnose');
    await matches('#diag-device',/Audioengine/);
    assert(await page.locator('#diag-tabs').isHidden()&&await page.locator('#output-check-all').isHidden(),'shared route showed multiple tests');
    await page.goto(base+'?state=multi-playing');
    await press('#diagnose');
    await matches('#diag-source',/AirPlay/);
    await click(tab('dlna'));
    await matches('#diag-source',/^DLNA$/);
    assert(!await page.locator('#output-check').isEnabled(),'active output allowed probe');
    await click(tab('miplay'));
    await matches('#diag-source',/等待投送/);
    assert(await page.locator('#output-check').isEnabled()&&!await page.locator('#output-check-all').isEnabled(),'independent output busy guard');
    await page.goto(base+'?state=disconnected');
    await press('#assign-open');
    assert((await routed('miplay').innerText()).includes('离线'),'unplugged route hidden');
    await press('#assign-reset');
    await press('#assign-save');
    assert(await page.locator('#notice').isHidden(),'cannot recover missing output');
    await page.goto(base+'?state=twins');
    await matches('#settings .picker:first-child .value',/hw:2,0/);
    await matches('#settings .panels section:first-child .row:nth-child(2) small',/hw:3,0/);
    await press('#assign-open');
    await matches('#assign-default',/hw:2,0/);
    assert((await routed('dlna').innerText()).includes('hw:3,0'),'identical USB labels not distinguished');
    for(const [width,height] of sizes){
      await page.setViewportSize({width,height});
      await page.goto(base+'?state=multi');
      await matches('#assign-count',/3 路/);
      const visible=await page.evaluate(()=>{
        const a=document.querySelector('#assign-open'), box=a.getBoundingClientRect();
        return box.height>=44&&a.contains(document.elementFromPoint(box.x+box.width/2,box.y+box.height/2))&&
          document.documentElement.scrollWidth<=innerWidth+1&&document.documentElement.scrollHeight<=innerHeight+1;
      });
      assert(visible,'assignment button or panel clipped at '+width);
      await press('#assign-open');
      await click(routed('dlna'));
      assert(await page.locator('#chooser .option[aria-pressed=true]').count()===1,'wrong output selection');
      assert(await page.locator('#chooser').evaluate(el=>el.scrollWidth<=el.clientWidth+1),'chooser overflow at '+width);
    }
    const routePosts=posts.length-assignmentStart;
    await page.setViewportSize({width:390,height:667});
    await page.goto(base+'?state=playing');
    const startVolume=posts.length;
    const playing=await page.evaluate(()=>performance.timeOrigin);
    const slider=page.locator('#mixer .level:not([hidden]) input');
    const volume=page.locator('#mixer .level:not([hidden]) output');
    const mute=page.locator('#mixer .level:not([hidden]) .silence');
    const done=()=>page.locator('#mixer:not([aria-busy])').waitFor({state:'visible',timeout:5000});
    const checkLevel=async n=>{
      await done();
      assert(await slider.inputValue()===String(n)&&await volume.innerText()===n+'%','incorrect level '+n);
      assert(await mute.getAttribute('aria-pressed')===String(!n),'incorrect mute state');
    };
    await checkLevel(30);
    const bar=await slider.boundingBox();
    assert(bar.width>100&&bar.height>=44,'touch target');
    const point={position:{x:Math.round(bar.width*.72),y:22}};
    if(touch)await slider.tap(point);else await slider.click(point);
    await done();
    const tapped=Number(await slider.inputValue());
    assert(tapped>60&&tapped<90,'slider touch');
    await click(mute);await checkLevel(0);
    await click(mute);await checkLevel(tapped);
    await slider.press('ArrowRight');await checkLevel(tapped+1);
    // A fast drag must coalesce intermediate values and commit the final one.
    await slider.evaluate(el=>{
      for(let n=99;n>=42;n--){
        el.value=n;el.dispatchEvent(new Event('input',{bubbles:true}));
      }
      el.dispatchEvent(new Event('change',{bubbles:true}));
    });
    await checkLevel(42);
    assert(await page.evaluate(()=>performance.timeOrigin)===playing&&await active()===all,'volume disturbed playback');
    await page.goto(base);
    await checkLevel(42);
    await page.goto(base+'?state=multi-playing');
    await click(page.locator('#mixer .level:not([hidden]) .output-label'));
    await click(page.locator('#chooser .option').filter({hasText:'DLNA'}));
    await slider.press('End');await checkLevel(100);
    const levels=await page.locator('#mixer input').evaluateAll(els=>els.map(el=>el.value).join(','));
    assert(levels==='30,100,30'&&forms.at(-1).get('protocol')==='dlna','volume leaked across outputs');
    assert(forms.slice(startVolume).every(f=>f.get('action')==='volume')&&posts.length-startVolume<=8,'unexpected control during volume change');
    await press('.power');await ready();
    assert(await active()==='auto','stale revision after volume edit');
    const volumePosts=posts.length-startVolume-1;
    await page.goto(base+'?state=running');
    await click(mute);await checkLevel(0);
    await press('#diagnose');
    await matches('#tone-tip',/取消静音/);
    assert(!await page.locator('#test-tone').isEnabled()&&await page.locator('#output-check').isEnabled(),'muted audio bypass');
    await press('#diagnostics .round');
    await click(mute);await checkLevel(30);
    await press('#diagnose');
    await matches('#tone-tip',/1.2 秒/);
    const prior=posts.length;
    await press('#test-tone');
    await matches('#diag-result',/模拟试听/);
    assert(!forms.at(-1).has('mic')&&forms.at(-1).get('action')==='test-tone','unexpected mic');
    await enabled('#mic-choose');
    await pickMic('Studio Mic');
    await press('#test-tone');
    await matches('#diag-result',/模拟检测完成/);
    assert(forms.at(-1).get('mic')==='demo-usb'&&forms.at(-1).get('protocol')==='airplay'&&posts.length===prior+2,'explicit mic');
    await press('#diagnostics .round');
    await press('#diagnose');
    await matches('#tone-tip',/1.2 秒/);
    assert(await mic.inputValue()==='','mic persisted on reopen');
    await page.goto(base+'?state=disconnected');
    await press('#diagnose');
    await matches('#tone-tip',/1.2 秒/);
    assert(!await mic.isEnabled()&&await page.locator('#test-tone').isEnabled(),'missing mic blocked manual tone');
    return {touch,layouts:sizes.length,operations,reloadsDuringControls:0,diagnosticStates:5,routePosts,volumePosts,tonePosts:2};
  }finally{
    page.off('request',record);
  }
}
