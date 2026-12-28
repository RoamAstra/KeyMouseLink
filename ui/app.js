'use strict';
const $ = id => document.getElementById(id);
const words = {
 welcome:['设置键鼠联屏','Set up KeyMouseLink'],videoStep:['视频接口','Inputs'],usbStep:['共享设备','USB device'],confirmStep:['完成设置','Finish'],
 wiring:['两台电脑的视频线分别直连显示器。在显示器菜单开启 DDC/CI，再选两个不同的输入接口。','Connect both video cables directly to the display. Enable DDC/CI in the monitor menu and select two different inputs.'],
 detected:['当前输入','Current input'],confirmSetup:['确认设置','Review setup'],prev:['上一步','Back'],next:['下一步','Next'],
 saveOn:['保存并启用','Save and enable'],saveOff:['仅保存','Save only'],finished:['设置已保存','Setup saved'],
 doneOn:['联动已开启。接下来直接按 USB 切换器上的按钮即可。','Automatic switching is on. Use the physical USB switch.'],
 doneOff:['联动仍暂停。准备好后，可在托盘菜单或设置中恢复。','Switching is paused. Resume it from the tray or settings when ready.'],
 closeTab:['现在可以关闭此页。程序会在后台运行，点击托盘图标或重新打开程序可以修改配置。','You can close this tab. The app keeps running. Use the tray icon or reopen the app for settings.'],
 openError:['无法打开默认浏览器。','Could not open the default browser.'],

 usbReview:['请核对 USB','Check USB'],
 usbLegacy:['旧配置尚未匹配。若 USB 已在本机，换口后请重选或重新学习并保存。','Previous binding not found. If USB is here and you changed ports, select or learn the device and save.'],
 usbMoved:['发现一个同型号设备，无法核实是否为原设备。请确认键鼠在本机后再绑定新口。','One device of the same model was found. Verify the receiver is here before binding its new port.'],
 usbAmbiguous:['有多个无法区分的同型号设备。请暂时断开其他同型号设备，再重选或学习并保存。','Multiple devices cannot be distinguished. Disconnect the others, then select or learn and save.'],
 usbMismatch:['设备标识与原配置不符，请检查接收器后重新选择。','The identity changed. Check the receiver before selecting it again.'],
 usbConfirm:['请核对共享接收器，重选或重新学习后保存。','Verify the receiver, then select or learn it again and save.'],
 usePort:['确认绑定新口','Confirm new port'],
 verifyUSB:['确认选择的是切换器上的接收器？保存后将使用此设备。','Is this the receiver on the switch? Saving binds this device.'],

 check:['双向自检','Test both ways'],testing:['自检中','Testing'],advanced:['显示技术细节','Technical details'],again:['重新学习','Learn again'],
 usb:['USB 设备','USB device'],panel:['外接显示器','External monitor'],extra:['其他输入','Other input'],
 savedHint:['请先保存配置，再用实体按钮做双向自检。','Save your setup before testing both directions with the switch.'],
 startHere:['请先将 USB 切回本机。','Connect USB here first.'],close:['取消','Cancel'],start:['暂停联动并开始','Pause & start'],
 before:['将 USB 和显示器都切到本机，确认只运行这一个控制端。先找到显示器的实体选源菜单。','Start with USB and video here. Use one controller only. Locate the physical input menu on the monitor.'],
 during:['开始后按一次 USB 按钮。等约 12 秒，记住是否看到另一台桌面。即使黑屏，也再按一次原按钮切回，无需在另一台操作软件。','After starting, press the USB switch once. Wait about 12 seconds and note whether the other desktop appears. Even if blank, press the same button again. No software action is needed on the other computer.'],
 fallback:['若另一台无信号，可在 USB 切过去后轻按 Shift 尝试唤醒。若按回后仍看不到本机，请用显示器菜单选回本机接口。','If the other computer has no signal, try Shift while USB is there. If the second press fails to restore this desktop, select its input from the monitor menu.'],
 consent:['只测试一次往返，限时 90 秒。测试会保存暂停状态，结束后请自行恢复联动。控制机需保持运行。','One round trip within 90 seconds. Automatic switching will remain paused until you resume it. Keep this controller awake.'],
 checkAway:['第 1 步 · 现在按一次 USB 按钮，等约 12 秒，再按一次切回。','Step 1 · Press the switch, wait about 12 seconds, then press it again.'],
 checkBack:['第 2 步 · 记住是否出现另一台桌面。即使黑屏，也请按原按钮切回。','Step 2 · Note whether the other desktop appeared. Press the switch again even if the screen is blank.'],
 checkReturn:['正在核对回程，请保持 USB 在本机。','Checking the return. Keep USB here.'],
 review:['已检测到 USB 往返。请按实际看到的画面填写。','USB returned. Record what you actually saw.'],
 observed:['本次双向切换得到读写记录和画面确认。','Both directions were confirmed by commands, readback and your observations on this run.'],
 demoObserved:['模拟往返完成，真实硬件仍需单独验证。','Simulation completed. Physical hardware remains unverified.'],
 unproven:['本次无法确认单端往返。请核对读写记录、画面和显示器自动选源。','Single-host switching was not established. Check the readings, video and automatic input selection.'],
 expired:['自检超时，已停止发送指令。','Test timed out. No further commands will be sent.'],
 cancelled:['自检已停止。','Test stopped.'],wrongInput:['读到未配置的输入源，自检已停止。','Unexpected input. Test stopped.'],
 stopTest:['停止自检','Stop test'],dismiss:['收起记录','Dismiss'],outbound:['切出','Away'],inbound:['切回','Return'],
 command:['选源指令','Command'],readback:['输入回读','Readback'],desktop:['看到桌面','Desktop visible'],firstInput:['写入前','Before write'],
 sent:['已发送','Sent'],notSent:['未发送','Not sent'],writeFailed:['发送报错','Send error'],pending:['未知','Unknown'],matched:['已确认','Confirmed'],different:['不匹配','Mismatch'],unchanged:['已在目标输入','Already on target'],
 sawOther:['看到了另一台桌面吗？','Saw the other desktop?'],sawHere:['看到了本机桌面吗？','Saw this desktop?'],usedMenu:['手动切过显示器输入吗？','Changed input manually?'],
 yes:['是','Yes'],no:['否','No'],unsure:['不确定','Unsure'],record:['查看结果','Show result'],
 recovery:['若未恢复，先让 USB 回到本机，再用显示器菜单选择本机接口。联动保持暂停，核对后可点「恢复联动」。','To recover, return USB here and select the local input in the monitor menu. Automatic switching stays paused until you resume it.'],
 missingMac:['缺少 m1ddc','m1ddc missing'],missingLinux:['缺少 ddcutil','ddcutil missing'],
 getMac:['仅 Apple 芯片 Mac。安装 Homebrew 后，在控制端终端运行以下命令。','Apple silicon only. With Homebrew installed, run on this controller.'],
 getLinux:['在控制端通过发行版安装 ddcutil。Debian / Ubuntu 可运行以下命令。','Use your distribution package on this controller. On Debian / Ubuntu run the following.'],
 afterMac:['安装后点击「重新检测」。m1ddc 无法列出全部接口，请对照显示器菜单选择。','Rescan after installation. m1ddc cannot list inputs. Check the monitor menu.'],
 afterLinux:['确认普通用户有对应 I²C 权限，运行 ddcutil detect 后点击「重新检测」。','Check user access to the I²C bus, run ddcutil detect and rescan.'],
 manualMac:['m1ddc 无法列出全部输入，请对照显示器菜单手动选择。','m1ddc cannot list available inputs. Match the monitor menu manually.'],

 title:['联动设置','Settings'], quit:['退出','Quit'], pause:['暂停联动','Pause'],resume:['恢复联动','Resume'],
 running:['联动中','Active'],paused:['已暂停','Paused'],setup:['待配置','Setup'],learning:['学习中，禁止切屏','Learning · controls locked'],
 local:['本机','This PC'],other:['另一台','Other PC'],switch:['切至','Use'],demo:['演示模式','Demo'],
 sandbox:['使用虚拟设备。更改不会保存，也不会操作真实硬件。','Simulated devices only. Changes are temporary.'],
 toggle:['模拟按下 USB 按钮','Press USB switch'],video:['显示器与输入源','Display & inputs'],scan:['重新检测','Rescan'],
 monitor:['显示器','Monitor'],here:['本机接口','This computer'],there:['另一台接口','Other computer'],
 receiver:['共享 USB 设备','Shared USB device'],learn:['自动学习','Learn device'],manual:['选择或手动修正设备','Select a device or correct the match'],
 active:['启用自动联动','Enable automatic switching'],login:['登录时启动','Start at login'],save:['保存配置','Save settings'],
 safe:['只启用一个控制端。保存、启动与恢复时不会切换画面。','Use one controller only. Saving, starting and resuming never switch inputs.'],
 tips:['使用条件与故障排查','Requirements & troubleshooting'],
 tip1:['两台电脑的视频线分别直连同一显示器，键鼠接 USB 切换器。开启显示器的 DDC/CI，确认本机和另一台的输入代码。若有旧版或其他控制端正在联动，请勿启用本版。','Connect both video cables directly to the monitor and share peripherals via a USB switch. Enable DDC/CI and check the codes. Keep this controller disabled if another version or host is active.'],
 tip2:['显示器必须允许从非当前接口读写。读取成功不代表可写，输入确认也不代表已经出画。控制机需保持运行。休眠时可能需轻按 Shift。关闭网页后程序继续运行，再次打开程序可返回，彻底停止请点退出。','The inactive port must allow both reads and writes. A read does not prove write access, and an input match does not prove video. Keep this controller awake. Try Shift if the other computer sleeps. Closing this tab leaves the controller running. Relaunch to reopen or use Quit to stop.'],
 darwin:['Apple 芯片需安装 m1ddc（brew install m1ddc）。工具不报告可选源，请手动核对。','Apple silicon requires m1ddc (brew install m1ddc). Check codes manually as it cannot list supported sources.'],
 linux:['需安装 ddcutil，普通用户须有对应 I²C 权限。可用 ddcutil detect 检查。','Install ddcutil and grant your user access to the relevant I²C bus. Check with ddcutil detect.'],
 windows:['Windows 使用系统接口。读不到时检查显示器菜单、显卡驱动或转接器。','Windows uses native APIs. Check the monitor menu, GPU driver and adapters if reads fail.'],
 idle:['等待共享设备变化','Waiting for a USB change'],saved:['配置已保存','Settings saved'],
 attached:['共享设备已连接本机','Shared device connected here'],absent:['共享设备已离开本机','Shared device absent here'],
 noUSB:['未检测到可用 USB 设备','No USB devices detected'],unknownUSB:['USB 状态未知，未判为断开','USB state unknown · no disconnect inferred'],
 chooseUSB:['请选择共享设备','Choose a shared device'],chooseDisplay:['请选择显示器','Choose a display'],last:['上次选择，当前未连接','Last saved · unavailable'],
 hint:['先把键鼠切到本机，再点「自动学习」。按按钮切走，等 3 秒再按回。学习时画面保持不变。','Start with USB here. Choose Learn device, switch away, wait 3 seconds and switch back. Learning leaves the picture unchanged.'],
 away:['请按一次 USB 按钮，切到另一台。等 3 秒后再按回。','Switch USB away. Wait 3 seconds, then switch back.'],
 back:['已检测到移除，请再按一次切回本机。','Removal detected. Press again to return.'],
 settling:['设备正在重新连接…','Waiting for devices to settle…'],choose:['个候选，请确认后保存。','matches · verify your selection and save.'],
 match:['候选','Match'],cancel:['取消学习','Cancel'],timeout:['学习超时，请重新开始','Learning timed out · try again'],
 noDDC:['未找到可用显示器，检查 DDC/CI、线缆和权限。','No usable monitor. Check DDC/CI, cables and permissions.'],
 scanWait:['检测显示器中…','Scanning displays…'],reported:['显示器报告','Reported'],manualCode:['自定义代码','Custom code'],
 noCap:['未报告可选源，请手动核对代码。','No sources reported. Verify codes manually.'],
 reverse:['交换接口','Swap inputs'],reading:['正在读取输入源','Reading current input'],writing:['正在切换','Switching'],
 verifying:['正在等待显示器确认','Waiting for confirmation'],confirmed:['已确认输入源','Input confirmed'],already:['已在目标输入，无需写入','Already selected · no write needed'],
 writeError:['写入报错，正在回读','Write error · checking input'],unreadable:['无法读取输入，未写入','Read failed · nothing written'],
 uncertain:['未能确认输入，请检查画面','Unconfirmed · check the monitor'],mismatch:['输入仍不匹配，已停止重试','Input mismatch · retries stopped'],
 interrupted:['操作已取消，请核对设备状态','Interrupted · check devices'],retry:['再次尝试切换','Retrying'],
 unknown:['输入未知','Input unknown'],waiting:['等待配置','Setup required'],invalid:['请选择设备和两个不同的输入代码（1–255）。','Select devices and two distinct codes (1–255).'],
 missing:['设备不可用，请重新检测或重选。','Device unavailable. Rescan or select again.'],busy:['请等待当前操作完成。','Wait for the current operation.'],
 pauseError:['本次已暂停，但无法保存，重启后请检查。','Paused for this session only. Check settings after restarting.'],
 saveError:['无法写入配置，请检查目录权限。','Cannot save settings. Check permissions.'],badFile:['配置异常，联动未启用','Invalid settings · inactive'],
 loginError:['无法更改登录项，请检查权限和程序路径。','Cannot change login item. Check permissions and app path.'],
 closed:['程序已退出，可以关闭页面。','Controller stopped. You may close this tab.'],
 offline:['连接中断，请重新打开程序。','Disconnected. Reopen the application.'],
 confirm:['请确认只有本机控制显示器，其他版本和另一台电脑均未运行联动。','Confirm this is the only active controller, including any older version.'],
};
let lang = localStorage.getItem('language') || (navigator.language.startsWith('zh')?'zh':'en');
const t=k=>words[k]?.[lang==='zh'?0:1] || k;
let requestCheck=new URLSearchParams(location.search).has('check');
const token=location.hash.slice(1)||sessionStorage.getItem('session');
sessionStorage.setItem('session',token);
history.replaceState(null,'','/');
let state,stopped=false,seq=0,phase='',picked='',selection='',dirty=false;
const detailed=()=>$('advanced').checked;
const usbNames=new Map();
function usbLabel(d,demo){
 if(detailed())return d.Name+(demo?'':' · '+d.ID.slice(-5));
 const name=d.Name.replace(/(?:^USB )?[a-f0-9]{4}:[a-f0-9]{4}$/i,'').trim();
 if(!usbNames.has(d.ID))usbNames.set(d.ID,usbNames.size+1);
 if(!name||name==='USB')return t('usb')+' '+usbNames.get(d.ID);
 return name;
}
const extraInputs=new Map();
function otherInput(n){
 if(detailed())return 'VCP '+n;
 if(!extraInputs.has(n))extraInputs.set(n,extraInputs.size+1);
 return t('extra')+' '+extraInputs.get(n);
}
const title=n=>({1:'VGA',3:'DVI 1',4:'DVI 2',15:'DP 1',16:'DP 2',17:'HDMI 1',18:'HDMI 2',27:'USB-C'}[n]||otherInput(n));
const hex=n=>'0x'+n.toString(16).toUpperCase().padStart(2,'0');
function localize(){
 document.documentElement.lang=lang;
 document.querySelectorAll('[data-t]').forEach(e=>e.textContent=t(e.dataset.t));
 $('lang').textContent=lang==='zh'?'English':'中文';
 $('reverse').title=t('reverse');
}
function options(el,items,value){
 const key=JSON.stringify(items);
 if(el.dataset.key!==key){
  el.replaceChildren(...items.map(([v,s])=>new Option(s,v)));
  el.dataset.key=key;
 }
 el.value=String(value);
}
function code(side){
 const v=$(side).value;
 if(v!=='custom')return Number(v);
 const s=$(side+'Code').value.trim();
 return /^(0x[\da-f]{1,2}|\d{1,3})$/i.test(s)?Number(s):0;
}
function source(side,reported,value){
 const custom=value==='custom'||(detailed()&&value>0&&![1,3,4,15,16,17,18,27,...reported].includes(value));
 const list=[...new Set([...reported,17,18,15,16,27,1,3,4])];
 if(!custom&&value>0&&!list.includes(value))list.push(value);
 options($(side),[['','—'],...list.map(n=>[n,title(n)+(detailed()?' · '+hex(n):'')+(reported.includes(n)?' ✓':'')]),['custom',t('manualCode')]],custom?'custom':value||'');
 $(side+'Code').hidden=!custom;
 if(custom&&value!=='custom')$(side+'Code').value=value;
}
function renderLeg(id,leg,label){
 const box=$(id);
 const heading=document.createElement('b');
 heading.textContent=t(label)+'  ·  '+title(leg.Target);
 const lines=document.createElement('dl');
 let sent=leg.Sent?t('sent')+' × '+leg.Sent:leg.Attempts?t('pending'):t('notSent');
 if(leg.WriteError)sent=leg.Sent?sent+' / '+t('writeFailed'):t('writeFailed');
 const result={confirmed:'matched',already:'unchanged',mismatch:'different'}[leg.Result]||'pending';
 for(const [name,value] of [
   ['firstInput',leg.From?title(leg.From):'—'],
   ['command',sent],['readback',t(result)+(leg.Readback?' · '+title(leg.Readback):'')],['desktop',t(leg.Seen||'pending')]
 ]){
  const term=document.createElement('dt'),data=document.createElement('dd');
  term.textContent=t(name);data.textContent=value;
  lines.append(term,data);
 }
 box.replaceChildren(heading,lines);
}
let lastStage='';
function renderCheck(s,learning,setup){
 const c=s.Check;
 const running=!!c?.Seconds;
 $('check').hidden=learning||!!c;
 $('check').disabled=setup||dirty||s.Scanning||s.Busy;
 $('advice').textContent=dirty?t('savedHint'):'';
 $('report').hidden=!c;
 $('settings').hidden=$('actions').hidden=running;
 if(!c){lastStage='';return}
 if(running){
  $('pause').hidden=true;
  $('mode').textContent=t('testing');
  $('mode').className='';
  $('local').disabled=$('other').disabled=true;
  if(!s.Busy)$('feedback').textContent=t('testing');
 }
 $('stopCheck').textContent=t(running?'stopTest':'dismiss');
 $('count').textContent=running?c.Seconds+' s':'';
 $('guideStep').textContent=t(s.Demo&&c.Stage==='observed'?'demoObserved':c.Stage);
 $('recovery').textContent=t(running?'fallback':'recovery')+(c.Menu?' '+t('usedMenu')+' '+t(c.Menu):'');
 renderLeg('outcomeOut',c.Out,'outbound');
 renderLeg('outcomeBack',c.Back,'inbound');
 $('seen').hidden=c.Stage!=='review';
 for(const key of ['sawOther','sawHere','usedMenu']){
  const el=$(key);
  options(el,[['','—'],...['yes','no','unsure'].map(k=>[k,t(k)])],lastStage===c.Stage?el.value:'');
 }
 lastStage=c.Stage;
}
function guide(){
 const c=state.Config;
 $('route').textContent=t('local')+' · '+title(c.Local)+'   ⇄   '+t('other')+' · '+title(c.Other);
 $('guide').showModal();
}
$('check').onclick=guide;
$('closeGuide').onclick=()=>$('guide').close();
$('start').onclick=()=>{$('guide').close();send('beginCheck')};
$('stopCheck').onclick=()=>send(state.Check?.Seconds?'pause':'dismiss');
$('seen').onsubmit=e=>{
 e.preventDefault();
 send('observations',{Out:$('sawOther').value,Back:$('sawHere').value,Menu:$('usedMenu').value});
};
$('advanced').onchange=()=>render(state);
$('relearn').onclick=()=>send('learn');

let step=1,finished=false;
function validInputs(){
 const a=code('here'),b=code('there');
 return state.Displays?.some(d=>d.ID===selection)&&a>0&&b>0&&a<=255&&b<=255&&a!==b;
}
function validUSB(){
 return !state.USBError&&state.Devices?.some(d=>d.ID===picked)&&(!phase||phase==='choose');
}
function layout(s,setup,d){
 const done=finished&&!setup&&!s.Check&&!s.USBNotice;
 const simple=setup||done;
 $('wizard').hidden=!setup;
 $('complete').hidden=!done;
 $('head').hidden=$('panel').hidden=simple;
 $('check').hidden=$('check').hidden||simple;
 $('finishedText').textContent=t(s.Config.Active?'doneOn':'doneOff')+' '+t('closeTab');
 $('settings').hidden=$('actions').hidden=done||!!s.Check?.Seconds;
 $('videoCard').hidden=setup&&step!==1;
 $('usbCard').hidden=setup&&step!==2;
 $('optionsCard').hidden=setup&&step!==3;
 $('summary').hidden=!setup;
 $('summary').textContent=[d?.Name,title(code('here'))+' ⇄ '+title(code('there')),$('device').selectedOptions[0]?.text].join('  ·  ');
 $('wiring').hidden=$('detected').hidden=!setup;
 $('detected').textContent=t('detected')+' · '+(d?.Current?title(d.Current):t('unknown'));
 $('advice').hidden=setup;
 $('next').hidden=!setup||step===3;
 $('prev').hidden=!setup||step===1;
 $('save').hidden=setup&&step!==3;
 $('save').textContent=t(setup?($('active').checked?'saveOn':'saveOff'):'save');
 $('tech').hidden=setup&&step===3;
 $('next').disabled=step===1?!validInputs():!validUSB();
 $('save').disabled=$('save').disabled||(setup&&(!validInputs()||!validUSB()));
 $('progress').querySelectorAll('li').forEach((li,i)=>{
  li.className=i+1<step?'passed':i+1===step?'current':'';
  li.querySelector('b').textContent=i+1<step?'✓':i+1;
 });
 if(setup&&step===2&&!phase&&['timeout','interrupted'].includes(s.Status))$('steps').textContent=t(s.Status);
}
$('prev').onclick=()=>{step--;render(state)};
$('next').onclick=()=>{step++;render(state)};
$('edit').onclick=()=>{finished=false;render(state)};

function render(s){
 if(!state){
  if(s.Language) {lang=s.Language;localize()}
  else if(s.Language==='')send('language',{Language:lang});
 }
 state=s;
 const c=s.Config,ds=s.Displays||[],devices=s.Devices||[],matches=s.Candidates||[];
 const setup=!c.USB,learning=!!s.Phase;
 if(!dirty){picked=c.USB;selection=c.Display;$('active').checked=c.Active}
 if(!selection&&ds.length===1)selection=ds[0].ID;
 const useSavedSources=!dirty;
 if(setup&&s.Phase&&phase!==s.Phase)step=2;
 if(s.Phase==='choose'&&phase!=='choose'){
  dirty=true;picked=matches.length===1?matches[0].ID:'';
 }
 phase=s.Phase;
 const d=ds.find(x=>x.ID===selection), reported=d?.Sources||[];
 const panels=ds.map((x,i)=>[x.ID,(detailed()?x.Name:x.Name.replace(/ · I²C \d+$/,'').replace(/^I²C \d+$/,t('panel')))+(s.Demo?'':detailed()?' · '+x.ID.slice(-4):ds.length>1?' · '+(i+1):'')]);
 if(selection&&!d)panels.push([selection,t('last')]);
 options($('display'),[['',t('chooseDisplay')],...panels],selection);
 const labels=devices.map(x=>usbLabel(x,s.Demo));
 const items=devices.map((x,i)=>{
  const name=labels[i]+(labels.indexOf(labels[i])===labels.lastIndexOf(labels[i])?'':' · '+usbNames.get(x.ID));
  return [x.ID,(matches.some(m=>m.ID===x.ID)?'★ '+t('match')+' · ':'')+name];
 });
 if(picked&&!devices.some(x=>x.ID===picked))items.push([picked,t('last')]);
 options($('device'),[['',t('chooseUSB')],...items],picked);
 for(const side of ['here','there']){
  const value=!useSavedSources?($(side).value==='custom'?'custom':code(side)):(side==='here'?c.Local:c.Other);
  source(side,reported,value);
 }
 $('version').textContent='v'+s.Version;
 $('loginLabel').hidden=s.Demo;
 $('demo').hidden=!s.Demo;
 $('login').checked=s.Login;
 $('platform').textContent=t(s.OS);
 $('mode').textContent=t(learning?'learning':setup?'setup':c.Active?'running':'paused');
 $('mode').className=!learning&&c.Active?'':'off';
 $('pause').hidden=setup||learning;
 $('pause').textContent=t(c.Active?'pause':'resume');
 $('monitor').textContent=(d?$('display').selectedOptions[0].text:t('monitor'))+(detailed()?'  /  DDC/CI':'');
 document.querySelector('.dot').classList.toggle('unknown',!d?.Current);
 $('source').textContent=s.Scanning?t('scanWait'):d?.Current?title(d.Current):t('unknown');
 $('feedback').textContent=learning?t('learning'):s.Status==='idle'&&setup?t('waiting'):(s.Status==='idle'&&!c.Active?t('paused'):t(s.Status))+(s.Busy?' → '+title(s.Target):'');
 $('usbState').textContent=t(s.USBError?'unknownUSB':setup?'chooseUSB':s.Attached?'attached':'absent');
 ['local','other'].forEach((side,i)=>{
  const v=i?c.Other:c.Local;
  $(side).textContent=t('switch')+' '+(v?title(v):t(side));
  $(side).disabled=setup||learning||dirty||s.Scanning||(s.Busy&&s.Target===v);

 });
 $('cap').textContent=s.Scanning?t('scanWait'):s.ScanError?t(s.ScanError==='helper'?(s.OS==='darwin'?'missingMac':'missingLinux'):s.ScanError):reported.length?t('reported')+' · '+reported.map(n=>title(n)+(detailed()?' '+hex(n):'')).join(' / '):t(s.OS==='darwin'?'manualMac':'noCap');
 $('help').hidden=s.ScanError!=='helper';
 if(!$('help').hidden){
  const mac=s.OS==='darwin';
  $('need').textContent=t(mac?'missingMac':'missingLinux');
  $('install').textContent=t(mac?'getMac':'getLinux');
  $('installCmd').textContent=mac?'brew install m1ddc':'sudo apt install ddcutil';
  $('afterInstall').textContent=t(mac?'afterMac':'afterLinux');
 }
 $('relearn').hidden=phase!=='choose';
 $('learn').textContent=t(learning?'cancel':'learn');
 $('steps').className='hint'+(learning?' live':'');
 $('steps').textContent=matches.length?matches.length+' '+t('choose'):learning?t(s.Phase)+' '+s.Remaining+' s':s.USBError?t('unknownUSB'):!devices.length?t('noUSB'):t('hint');
 const notice=s.USBError?'':s.USBNotice;
 $('usbWarning').hidden=!notice||learning;
 $('usbWarning').textContent=notice?t(notice):'';
 $('usePort').hidden=!s.USBSuggestion||!notice||learning||dirty;
 if(!$('usePort').hidden)$('usePort').textContent=t('usePort')+' · '+items.find(x=>x[0]===s.USBSuggestion)?.[1];
 if(notice&&!learning){
  $('mode').textContent=t('usbReview');
  $('mode').className='off';
  $('usbState').textContent=t('usbReview');
 }
 $('save').disabled=learning&&phase!=='choose';
 $('refresh').disabled=s.Scanning||s.Busy;
 renderCheck(s,learning,setup);
 layout(s,setup,d);
 if(requestCheck&&!s.Scanning){
  requestCheck=false;
  if(!setup&&!s.Check&&!learning)guide();
 }
}
function message(k){$('error').hidden=!k;$('error').textContent=k?t(k):''}
async function send(op,body={}){
 if(stopped)return;
 const n=++seq;
 try{
  if(op){
   const res=await fetch('/action',{method:'POST',headers:{'X-KeyMouseLink':token,'Content-Type':'application/json'},body:JSON.stringify({Op:op,...body})});
   if(!res.ok)throw Error();
   const {error}=await res.json();
   message(error);
   if(!error){
    if(op==='quit'){stopped=true;message('closed');document.querySelectorAll('button,select,input').forEach(el=>el.disabled=true);return}
    if(op==='save'&&!state.Config.USB)finished=true;
    if(op==='save'||op==='beginCheck'||(op==='cancel'&&state.Config.USB))dirty=false;
    if(op==='cancel'&&!state.Config.USB)picked='';
    if(op==='resume'||op==='pause')$('active').checked=op==='resume';
   }
  }
  const res=await fetch('/state',{headers:{'X-KeyMouseLink':token}});
  if(!res.ok)throw Error();
  const s=await res.json();
  if(n===seq&&!stopped){
   if($('error').textContent===t('offline'))message('');
   render(s);
  }
 }catch{if(!stopped)message('offline')}
}
$('lang').onclick=()=>{lang=lang==='zh'?'en':'zh';localStorage.setItem('language',lang);localize();message('');if(state){render(state);send('language',{Language:lang})}};
for(const op of ['local','other','toggle','refresh','quit'])$(op).onclick=()=>send(op);
$('learn').onclick=()=>send(phase?'cancel':'learn');
$('login').onchange=()=>send('login',{Value:$('login').checked});
$('pause').onclick=()=>{
 if(state.Config.Active||state.Demo||confirm(t('confirm')))send(state.Config.Active?'pause':'resume');
};
for(const name of ['display','device','here','there','active']){
 $(name).onchange=()=>{dirty=true;selection=$('display').value;picked=$('device').value;render(state)};
}
for(const side of ['here','there']){
 $(side+'Code').oninput=()=>{dirty=true;render(state)};
}
$('reverse').onclick=()=>{
 dirty=true;
 for(const suffix of ['','Code']){
  const a=$('here'+suffix),b=$('there'+suffix);
  [a.value,b.value]=[b.value,a.value];
 }
 render(state);
};
$('usePort').onclick=()=>{
 if(state.USBSuggestion&&!dirty)send('confirmPort',{Config:{USB:state.USBSuggestion}});
};
$('save').onclick=()=>{
 const Config={Display:selection,USB:picked,Local:code('here'),Other:code('there'),Active:$('active').checked};
 if(Config.Active&&!state.Config.Active&&!state.Demo&&!confirm(t('confirm')))return;
 const ConfirmUSB=!!state.USBNotice&&state.USBNotice!=='usbLegacy';
 if(ConfirmUSB&&!confirm(t('verifyUSB')))return;
 send('save',{Config,ConfirmUSB});
};
localize();
(async function poll(){await send();if(!stopped)setTimeout(poll,450)})();
