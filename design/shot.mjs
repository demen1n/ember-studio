import {chromium} from 'playwright-core';
const exe=process.env.EXE, base=process.env.URL||'http://localhost:5199', out=process.env.OUT||'shots/after';
const b=await chromium.launch({executablePath:exe});
async function page(theme,extra={}){const p=await b.newPage({viewport:{width:1440,height:900},deviceScaleFactor:1});
 await p.addInitScript(([t,e])=>{window.__theme=t;Object.assign(window,e)},[theme,extra]);
 await p.addInitScript({path:'mock.js'});p.on('console',m=>/UNMOCKED|LOG|rror/.test(m.text())&&console.log(m.text().slice(0,200)));p.on('pageerror',e=>console.log('PE',e.message.slice(0,200)));
 await p.goto(base);await p.waitForTimeout(1200);return p}
const snap=async(p,n)=>{await p.waitForTimeout(700);await p.screenshot({path:`${out}/${n}.png`});console.log(n)};
const step=async(n,f)=>{try{await f()}catch(e){console.log('FAIL',n,e.message.slice(0,300))}};
for(const th of ['dark','light']){
 await step('sql',async()=>{const p=await page(th,{__dirty:th==='light'});await snap(p,`${th}-1-start`);
  await p.dblclick('text=Склад — разработка');await p.waitForTimeout(2500);
  await p.click('button:has-text("Выполнить")');await snap(p,`${th}-2-sql`);
  await p.locator('.tree').locator('.tree-node').filter({hasText:/^\s*[]?\s*INVOICE$/}).first().dblclick();await snap(p,`${th}-3-table`);
  await p.locator('.tree').locator('.tree-node').filter({hasText:/^\s*[]?\s*INVOICE$/}).first().click({button:'right'});await snap(p,`${th}-4-menu`);await p.keyboard.press('Escape');
  await p.click('button:has-text("Мониторинг")');await snap(p,`${th}-5-monitor`);
  await p.click('.conn-add');await p.waitForTimeout(200);await snap(p,`${th}-8-connect`);await p.dblclick('.picker-modal li:has-text("Бухгалтерия")');await p.waitForTimeout(1800);await snap(p,`${th}-9-two`);await p.click('.app-status-conn');await snap(p,`${th}-10-switch`);await p.close()});
 await step('small',async()=>{for(const [n,name] of [['dev','Склад — разработка'],['prod','Бухгалтерия']]){const p=await page(th,{__dirty:true});await p.setViewportSize({width:800,height:500});await snap(p,`${th}-11-small-start`);await p.dblclick(`text=${name}`);await p.waitForTimeout(1800);await p.click('button:has-text("Выполнить")');await snap(p,`${th}-12-small-${n}`);await p.click('[aria-pressed=true][title*="колонку"]');await snap(p,`${th}-13-small-${n}-wide`);await p.close()}});
 await step('empty',async()=>{const p=await page(th,{__empty:true});await snap(p,`${th}-14-empty`);await p.close()});
 await step('prod',async()=>{const p=await page(th);await p.dblclick('text=Бухгалтерия');await p.waitForTimeout(2000);await p.click('button:has-text("Выполнить")');await snap(p,`${th}-6-prod`);await p.close()});
 await step('form',async()=>{const p=await page(th);await p.click('.picker-new');await snap(p,`${th}-7-form`);await p.close()});
}
await b.close();
