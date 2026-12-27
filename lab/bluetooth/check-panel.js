async page => {
  if (!['127.0.0.1','localhost'].includes(new URL(page.url()).hostname) ||
      await page.title()!=='HeyPlay · 完整面板预览') throw Error('Open the local HeyPlay preview first');
  const errs=[], sizes=[];
  page.on('pageerror',e=>errs.push(String(e)));
  const button=n=>page.getByRole('button',{name:n,exact:typeof n==='string'});
  const tap=n=>button(n).click({timeout:1800});
  const panel=()=>tap(/^蓝牙接收/), back=()=>tap('返回主面板');
  const check=async (sel,part)=>{
    const value=await page.locator(sel).textContent({timeout:1500});
    if(!value.includes(part))throw Error(sel+' expected '+part+', actual '+value);
  };
  const state=async (air,dlna,mi,auto)=>{
    const expect=[air,dlna,mi,auto].join();
    const cur=await page.locator('#settings input[type=checkbox]').evaluateAll(all=>all.map(e=>Number(e.checked)).join());
    if(cur!==expect)throw Error('switches '+cur+' expected '+expect);
    await check('.power',air||dlna||mi?'停止服务':'开启服务');
  };
  const toggle=n=>page.locator('input[name="'+n+'"]').click({timeout:2000});
  await page.clock.install();
  await page.reload();
  for(const [width,height] of [[320,500],[360,568],[360,600],[360,621],[375,667],[378,692],[390,748],[430,850],[1024,750]]){
    await page.setViewportSize({width,height});
    await page.emulateMedia({colorScheme:width===1024?'dark':'light'});
    const metrics=await page.evaluate(()=>[document.documentElement.scrollWidth-innerWidth,document.documentElement.scrollHeight-innerHeight,document.querySelector('.speaker').getBoundingClientRect().width]);
    sizes.push([width,height,metrics]);
    if(metrics[0]>0 || metrics[1]>0 || metrics[2]<70)throw Error('layout failure '+JSON.stringify(sizes));
    if(width!==360)await page.screenshot({path:'main-'+width+'.png'});
  }
  await state(1,1,1,1);
  await page.setViewportSize({width:390,height:748});
  await page.emulateMedia({colorScheme:'light'});
  await panel();
  await page.screenshot({path:'pairing-sheet.png'});
  await back();
  await tap('投送指南');await check('#guide','小米妙播');await tap('关闭指南');
  await panel();await tap('连接新设备');await back();await check('#bt-summary','可发现');
  await toggle('dlna');await state(1,0,1,1);await check('#bt-summary','可发现');
  await toggle('auto');await state(1,0,1,0);
  await tap(/^音频输出/);await tap(/3.5 mm 模拟输出/);
  await tap(/^网络接口/);await tap(/^eth1/);
  await panel();await tap('模拟手机请求');
  await page.screenshot({path:'pairing-approval.png'});
  await tap('确认配对');await back();
  await state(1,0,1,0);await check('#bt-summary','已连接');
  await check('#active','等待投送');
  await tap('停止服务');await state(0,0,0,0);await check('#bt-summary','服务已关闭');
  await panel();if(!await button('连接新设备').isDisabled())throw Error('pairing enabled when stopped');await back();
  await toggle('dlna');await state(0,1,0,0);
  await toggle('dlna');await state(0,0,0,0);
  await tap('开启服务');await state(1,1,1,0);await check('#bt-summary','仅已配对');
  await check('.picker:has(#host) .value','eth1');await check('.picker:has(#device) .value','3.5 mm');
  await panel();await tap('模拟回连');await check('#devices','已连接');await back();
  await toggle('airplay');await toggle('miplay');await state(0,1,0,0);
  await check('#bt-summary','已连接');
  await page.setViewportSize({width:375,height:667});
  await panel();await tap('连接新设备');await tap('模拟手机请求');await tap('拒绝');await check('#feedback','已拒绝');
  await page.clock.fastForward(121000);await check('#feedback','时间已到');await check('#devices','已连接');
  await tap('持续');await tap('连接新设备');await tap('持续可发现');
  await page.clock.fastForward(3700000);
  await tap('模拟手机请求');await tap('确认配对');await check('#status','持续可发现');
  await back();await state(0,1,0,0);
  await tap('停止服务');await tap('开启服务');await state(1,1,1,0);await panel();
  if(await button('2 分钟').getAttribute('aria-pressed')!=='true')throw Error('pairing window persisted');
  await back();
  if(errs.length)throw Error(errs.join(' / '));
  return {sizes,tests:'3 protocols, service, guide, both pickers, auto, pairing, reconnect, expiry, continuous, stop, restart'};
}
