// From repository root: node presentation/scripts/guide.mjs
// Build-only tools: Node 24+, marked 17, mermaid 11, playwright and Chromium.
// Output contains static Mermaid SVGs and a small, offline price inspector.
import { readFileSync, writeFileSync, existsSync } from 'node:fs';
import { createRequire } from 'node:module';
import { execFileSync } from 'node:child_process';
import { resolve } from 'node:path';
const require = createRequire(import.meta.url);
const { marked } = require('marked');
const { chromium } = require('playwright');
const read = name => readFileSync(name, 'utf8');
const source = read('docs/WALKTHROUGH.md');
const guide = read('presentation/source/guide.html');

function run(args) {
  const go = existsSync('.tools/go/bin/go') ? '.tools/go/bin/go' : 'go';
  const log = execFileSync(go, ['run', './cmd/eventlab', '-simulate', ...args], {
    env: {...process.env, GOCACHE:resolve('.cache/go-build')}, encoding:'utf8'
  });
  const r = log.trim().split('\n').map(s=>JSON.parse(s))
    .find(e=>e.record && e.key==='lab-momentum').record.result;
  if (r.dataset !== 'synthetic-v1' || r.curve.length !== 240) throw Error('Unexpected dataset');
  return {curve:r.curve.map(p=>[p.price_cents,p.cash_cents,p.quantity,p.equity_cents,p.timestamp.slice(11,16)]),
    orders:r.orders.map(o=>[o.signal_sequence,o.fill_sequence,o.side,o.price_cents,o.fee_cents,o.reason,o.status])};
}
const runs = [run([]),run(['-max-order-cents','184000']),run(['-slippage-bps','20'])];
const html = marked.parse(source);
const browser = await chromium.launch({headless:true,executablePath:process.env.CHROMIUM_PATH || undefined});
try {
  const page = await browser.newPage({viewport:{width:1400,height:1000}});
  await page.route('**/*', route=>route.abort());
  await page.setContent('<!DOCTYPE html><html><body><article>'+html+'</article></body></html>');
  await page.addScriptTag({path:process.env.MERMAID_JS || require.resolve('mermaid/dist/mermaid.min.js')});
  const {article,nav,count} = await page.evaluate(async()=>{
    const root=document.querySelector('article');
    root.querySelector('h1').remove();
    const nav=[];
    root.querySelectorAll('h2').forEach((el,i)=>{
      el.id='chapter-'+(i+1);
      const label=el.textContent;
      nav.push('<a href="#'+el.id+'"><b>0'+(i+1)+'</b>'+label+'</a>');
      el.innerHTML='<small>0'+(i+1)+'</small>'+label;
    });
    root.querySelectorAll('table').forEach(t=>{
      const holder=document.createElement('div');
      holder.className='scroll';
      t.replaceWith(holder);
      holder.append(t);
    });
    mermaid.initialize({startOnLoad:false,securityLevel:'strict',theme:'base',htmlLabels:false,
      deterministicIds:true,deterministicIDSeed:'leviathan',fontFamily:'Arial, sans-serif',
      themeVariables:{fontSize:'16px',primaryColor:'#e3f6f1',primaryTextColor:'#102a36',
        primaryBorderColor:'#268579',secondaryColor:'#fff1d6',tertiaryColor:'#ecf3fa',
        lineColor:'#35526c',edgeLabelBackground:'#ffffff',actorBkg:'#e3f6f1',actorBorder:'#31867c',
        actorTextColor:'#142d37',signalColor:'#35526c',signalTextColor:'#112f43',labelBoxBkgColor:'#edf6ff',
        labelBoxBorderColor:'#7294a8',labelTextColor:'#132d3e',loopTextColor:'#152d42'},
      flowchart:{htmlLabels:false,curve:'basis',nodeSpacing:30,rankSpacing:44,padding:12},
      sequence:{useMaxWidth:true,actorMargin:44,width:128,height:44,mirrorActors:false,wrap:true,messageMargin:36}});
    let count=0;
    for(const code of root.querySelectorAll('code.language-mermaid')){
      const pre=code.parentElement;
      const {svg}=await mermaid.render('levDiagram'+(++count),code.textContent.trim());
      const fig=document.createElement('figure');
      fig.innerHTML='<div class="diagram">'+svg+'</div><details><summary>Mermaid source</summary></details>';
      pre.replaceWith(fig);
      fig.querySelector('details').append(pre);
      const image=fig.querySelector('svg');
      const descriptions=['Two local entry points','Signal at event 12 and execution at event 13','Simulated order states','Lost acknowledgment and recovery','Proposed experiment queue','Proposed home and AWS routing','Research and validation stages'];
      image.setAttribute('aria-label',descriptions[count-1]);
      image.style.setProperty('--natural-width',image.viewBox.baseVal.width+'px');
      if (!image.getAttribute('viewBox')) throw Error('Diagram without viewBox');
    }
    return {article:root.innerHTML,nav:nav.join(''),count};
  });
  if (count !== 7) throw Error('Unexpected diagram count '+count);
  const [body,inspector]=guide.split('<!-- inspector template -->');
  const final=body.replace('<!-- nav -->',()=>nav).replace('<!-- article -->',()=>article)
    .replace('<!-- interactive-replay -->',()=>inspector)
    .replace('/* snapshots */',()=>JSON.stringify(runs).replaceAll('<','\\u003c'));
  if (!final.includes('id="inspector"')) throw Error('Inspector missing');
  writeFileSync('docs/Leviathan.html',final);
  console.log(count+' rendered diagrams and '+runs.length+' verified synthetic momentum runs');
} finally {
  await browser.close();
}
