// Playwright runner for scripts/preview-panel.go. Never control a live receiver.
async (page,shots)=>{
  const base=page.url().split('?')[0];
  if(!/^http:\/\/127\.0\.0\.1:\d+\/app\/heyplay$/.test(base))throw Error('Preview only');
  const touch=await page.evaluate(()=>navigator.maxTouchPoints>0||matchMedia("(pointer:coarse)").matches);
  const click=async q=>touch?page.locator(q).tap({timeout:3500}):page.locator(q).click({timeout:3500});
  const test=(ok,why)=>{if(!ok)throw Error(why)};
  const save=async()=>{
    const before=await page.locator('[name=rev]').inputValue();
    await click('#rooms-save');
    await page.waitForFunction(r=>document.querySelector('[name=rev]').value!==r,before,{timeout:3000});
  };
  await page.goto(base+'?state=running');
  const requests=[];
  page.on('request',r=>{if(r.method()==='POST')requests.push(new URLSearchParams(r.postData()))});
  await click('#rooms-open');
  test(requests.length===0,'unexpected scan');
  await click('#rooms-find');
  await page.locator('#rooms-list .option').nth(2).waitFor({timeout:3500});
  await click('#rooms-list .option:nth-child(1)');
  await click('#rooms-list .option:nth-child(2)');
  await click('#rooms-local');
  await click('#rooms-options summary');
  await click('#rooms-delay [data-ms="350"]');
  await page.locator('#rooms-trim').press('ArrowRight');
  test(await page.locator('#rooms').evaluate(el=>el.scrollWidth<=el.clientWidth+1),'sheet overflow');
  if(shots)await shots('sheet');
  await save();
  const post=requests.at(-1);
  test(post.get('action')==='group'&&post.get('members')==='one,two'&&post.get('delay')==='350'&&post.get('local')==='1','wrong group');
  test(await page.locator('#air-mode').evaluate(e=>e.textContent.includes('2 台')),'missing summary');
  if(shots)await shots('saved');
  await page.goto(base);
  await click('#rooms-open');
  test(await page.locator('#rooms-local').isChecked(),'restore local');
  test(await page.locator('#rooms-delay [data-ms="350"]').getAttribute('aria-pressed')==='true','restore buffer');
  test(await page.locator('#rooms-trim').inputValue()===post.get('trim'),'restore trim');
  await click('#rooms-clear');
  await click('#rooms .round');
  await click('#rooms-open');
  test(await page.locator('#rooms-list [aria-pressed=true]').count()===2,'cancel edits');
  await click('#rooms-clear');
  await save();
  test(requests.length===3&&requests.at(-1).get('members')==='','clear');
  test(await page.locator('#settings input[type=checkbox]:checked').count()===4,'protocol regression');
  return {touch,requests:requests.length};
}
