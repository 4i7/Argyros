"use strict";
function refreshAge(){
  document.querySelectorAll("[data-observed]").forEach(el=>{
    const age=(Date.now()-Date.parse(el.dataset.observed))/3600000;
    const state=!Number.isFinite(age)||age< -2/60?"invalid":age>=3?"expired":age>=1?"stale":"fresh";
    el.dataset.state=state;
    el.textContent=state==="invalid"?"観測日時を確認できません":state==="expired"?"3時間以上経過・即時判断不可":state==="stale"?"1時間以上経過・参考値":"観測から1時間未満";
  });
}
function refreshCollector(){
 const el=document.getElementById("collector-delay");
 if(!el)return;
 const now=Date.now(),next=Date.parse(el.dataset.next),attempt=Date.parse(el.dataset.attempt);
 const overdue=Number.isFinite(next)&&Number.isFinite(attempt)&&now>=next+60*60000;
 el.hidden=!overdue;
 if(overdue)el.textContent="収集遅延：次回取得許可から1時間以上、新しい試行記録がありません。市場の価格変動とは無関係です。";
}
refreshAge();refreshCollector();setInterval(()=>{refreshAge();refreshCollector();},60000);
const theme=document.getElementById("theme");
try{const saved=localStorage.getItem("argyros-theme");if(saved==="light"||saved==="dark")document.documentElement.dataset.theme=saved;}catch{}
theme?.addEventListener("click",()=>{
  const now=document.documentElement.dataset.theme|| (matchMedia("(prefers-color-scheme: dark)").matches?"dark":"light");
  const next=now==="dark"?"light":"dark";document.documentElement.dataset.theme=next;
  try{localStorage.setItem("argyros-theme",next);}catch{}
});
const table=document.getElementById("materials");
if(table){
 const body=table.tBodies[0],rows=Array.from(body.rows),search=document.getElementById("search"),sort=document.getElementById("sort"),listed=document.getElementById("listed");
 const value=(r,k)=>{const s=r.dataset[k].replace(/[,％%]/g,"");return s==="—"||s===""?null:Number(s);};
 function update(){
   const q=search.value.trim().toLowerCase();const [key,dir]=sort.value.split("-");
   rows.sort((a,b)=>{
     if(key==="id")return Number(a.dataset.id)-Number(b.dataset.id);
     const x=value(a,key),y=value(b,key);if(x===null||!Number.isFinite(x))return y===null||!Number.isFinite(y)?0:1;if(y===null||!Number.isFinite(y))return -1;
     return (x-y)*(dir==="desc"?-1:1)||Number(a.dataset.id)-Number(b.dataset.id);
   });
   let n=0;for(const r of rows){r.hidden=!((r.textContent+" "+Array.from(r.querySelectorAll("[data-name-ja]")).map(e=>e.dataset.nameJa+" "+e.dataset.nameEn).join(" ")).toLowerCase().includes(q)&&(!listed.checked||r.dataset.listed==="出品あり"));if(!r.hidden)n++;body.append(r);}
   document.getElementById("result-count").textContent=n+" / "+rows.length+" 件";
 }
 search.addEventListener("input",update);sort.addEventListener("change",update);listed.addEventListener("change",update);update();
}

const nameSelect=document.getElementById("item-lang");
let nameLang="ja";
try{if(localStorage.getItem("argyros-item-lang")==="en")nameLang="en";}catch{}
function applyNames(){
 document.querySelectorAll("[data-name-ja][data-name-en]").forEach(el=>{
  el.textContent=nameLang==="en"?el.dataset.nameEn:el.dataset.nameJa;
  if(el.dataset.nameMissing==="true")el.title=nameLang==="ja"?"日本語名未確認（英語を表示）":"English name";
 });
 if(nameSelect)nameSelect.value=nameLang;
 const h=document.querySelector("h1 [data-name-ja]");if(h)document.title=h.textContent+" | Argyros";
}
nameSelect?.addEventListener("change",()=>{nameLang=nameSelect.value==="en"?"en":"ja";try{localStorage.setItem("argyros-item-lang",nameLang);}catch{}applyNames();document.getElementById("search")?.dispatchEvent(new Event("input"));});
applyNames();
