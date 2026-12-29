from playwright.sync_api import sync_playwright
JS='''async()=>{const $=i=>document.getElementById(i),out={},m=async(id)=>{await new Promise(r=>setTimeout(r,30));const t=performance.now();$(id).click();await null;await null;return performance.now()-t};
const med=a=>a.sort((x,y)=>x-y)[a.length>>1];const A={inc:[],create:[],update:[],select:[],clear:[]};
for(let i=0;i<30;i++)A.inc.push(await m('inc'));
for(let k=0;k<9;k++){A.create.push(await m('create'));if(document.querySelectorAll('li').length!=1000)throw Error('rows');A.update.push(await m('update'));if(!document.querySelector('li a').textContent.endsWith('!'))throw Error('upd');A.select.push(await m('select'));A.clear.push(await m('clear'));if(document.querySelector('li'))throw Error('clr')}
for(const k in A)out[k]=+med(A[k]).toFixed(2);return out}'''
with sync_playwright() as p:
    b=p.chromium.launch()
    for f in ['plain','go','plain','go']:
        pg=b.new_page(); pg.on('console',lambda m:print(m.text)); pg.goto(f'http://127.0.0.1:8123/{f}.html'); pg.wait_for_selector('#inc',timeout=60000); pg.wait_for_timeout(3000)
        print(f,pg.evaluate(JS)); pg.close()
