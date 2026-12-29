// Location: exit_button.go
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"
	"strconv"
	"sync"

	"rolive/internal/native/kit"
	"rolive/resources"

	"github.com/egoist/mygo"
	style "github.com/egoist/mygo/style"
)

// logoURI memotong tile logo {15,1} dari atlas menjadi data URI.
var logoURI = sync.OnceValue(func() string {
	atlas, err := png.Decode(bytes.NewReader(resources.IconApp))
	if err != nil {
		log.Println("atlas:", err)
		return ""
	}
	tile := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(tile, tile.Bounds(), atlas, image.Pt(15*64, 64), draw.Src)
	var out bytes.Buffer
	if err := png.Encode(&out, tile); err != nil {
		log.Println("logo:", err)
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes())
})

// themeJSON mengirim warna tema aplikasi yang sedang dipakai ke halaman game.
func themeJSON() string {
	dark, id := kit.IsDark.Get(), kit.AccentID.Get()
	p, a := kit.PaletteFor(dark, id), kit.AccentOf(id)
	hex := func(c style.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
	out, _ := json.Marshal(map[string]string{
		"card": hex(p.Card), "line": hex(p.Line), "text": hex(p.Text), "muted": hex(p.Muted),
		"from": a.GradFrom, "to": a.GradTo,
	})
	return string(out)
}

// addBackButton memasang tombol logo yang bisa digeser, dengan konfirmasi keluar.
func addBackButton(base string, win *mygo.Window) {
	mygo.SetOrientations(mygo.OrientationAny)
	win.OnClosed(func() { mygo.SetOrientations(mygo.OrientationPortrait) })

	exit := base + "/__close"
	win.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		if e.URL == exit {
			e.PreventDefault()
			win.Hide()
			win.Close()
		}
	})
	win.Page().OnDOMReady(func() {
		go win.Page().Eval(`(()=>{
  const exit=` + strconv.Quote(exit) + `, logo=` + strconv.Quote(logoURI()) + `, t=` + themeJSON() + `;
  const Z='position:fixed;z-index:2147483647;';
  const el=(tag,css,text)=>{const e=document.createElement(tag);e.style.cssText=css;if(text)e.textContent=text;return e};
  // Sentuhan pada tombol tidak diteruskan ke game.
  const shield=e=>{for(const n of ['pointerdown','pointerup','mousedown','mouseup','touchstart','touchend','click'])e.addEventListener(n,v=>v.stopPropagation())};

  const b=el('div',Z+'left:calc(env(safe-area-inset-left,0px) + 16px);top:calc(env(safe-area-inset-top,0px) + 14px);width:36px;height:36px;box-sizing:border-box;border-radius:50%;background:rgba(14,18,28,.66);border:1px solid rgba(255,255,255,.1);backdrop-filter:blur(8px);display:flex;align-items:center;justify-content:center;touch-action:none;user-select:none;transition:opacity .3s');
  b.setAttribute('role','button');
  b.setAttribute('aria-label','Menu');
  const img=el('img','width:24px;height:24px;pointer-events:none');
  img.src=logo;
  b.appendChild(img);

  let timer;
  const wake=()=>{b.style.opacity='1';clearTimeout(timer);timer=setTimeout(()=>{b.style.opacity='.45'},3000)};
  const place=(x,y)=>{
    b.style.left=Math.max(8,Math.min(x,innerWidth-44))+'px';
    b.style.top=Math.max(8,Math.min(y,innerHeight-44))+'px';
  };
  const key='rolive-btn2:'+location.pathname;
  // Posisi disimpan sebagai sisi dan tinggi relatif, supaya aman saat layar diputar.
  let pos=null;
  try{pos=JSON.parse(localStorage.getItem(key))}catch(e){}
  const restore=()=>{if(pos)place(pos.right?innerWidth:0,pos.y*innerHeight)};

  let dialog=null;
  const close=()=>{if(dialog){dialog.remove();dialog=null}};
  const ask=()=>{
    if(dialog)return;
    dialog=el('div',Z+'inset:0;display:flex;align-items:center;justify-content:center;background:rgba(0,0,0,.55);font:15px sans-serif;color:#fff');
    const card=el('div','box-sizing:border-box;width:280px;max-width:calc(100% - 32px);padding:20px;border-radius:12px;border:1px solid '+t.line+';background:'+t.card+';color:'+t.text+';text-align:left');
    card.appendChild(el('div','font-size:16px;font-weight:700;margin-bottom:8px','Keluar dari game?'));
    card.appendChild(el('div','font-size:13px;margin-bottom:20px;color:'+t.muted,'Permainan akan ditutup.'));
    const row=el('div','display:flex;justify-content:flex-end;gap:8px');
    const btn='padding:9px 16px;border-radius:8px;font:600 14px sans-serif;';
    const no=el('button',btn+'border:1px solid '+t.line+';background:'+t.card+';color:'+t.text,'Lanjut');
    const yes=el('button',btn+'border:1px solid transparent;color:#fff;background:linear-gradient(135deg,'+t.from+','+t.to+')','Keluar');
    no.onclick=close;
    yes.onclick=()=>{location.href=exit};
    row.append(no,yes);
    card.appendChild(row);
    dialog.appendChild(card);
    shield(dialog);
    document.body.appendChild(dialog);
  };

  let start=null,moved=false;
  b.addEventListener('pointerdown',e=>{
    wake();
    const r=b.getBoundingClientRect();
    start={x:e.clientX,y:e.clientY,l:r.left,t:r.top};
    moved=false;
    b.setPointerCapture(e.pointerId);
  });
  b.addEventListener('pointermove',e=>{
    if(!start)return;
    const dx=e.clientX-start.x,dy=e.clientY-start.y;
    if(Math.hypot(dx,dy)>8)moved=true;
    if(moved)place(start.l+dx,start.t+dy);
  });
  b.addEventListener('pointerup',()=>{
    if(!start)return;
    start=null;
    wake();
    if(!moved){ask();return}
    const r=b.getBoundingClientRect();
    pos={right:r.left+18>innerWidth/2,y:r.top/innerHeight};
    restore();
    try{localStorage.setItem(key,JSON.stringify(pos))}catch(e){}
  });
  b.addEventListener('pointercancel',()=>{start=null});
  shield(b);
  document.body.appendChild(b);
  // Game bisa menggeser UI kiri atas agar tidak tertimpa tombol.
  document.documentElement.classList.add('rolive-app');
  addEventListener('resize',restore);
  restore();
  wake();

  // Tombol back HP membuka konfirmasi; tekan lagi untuk menutupnya.
  history.pushState({rolive:1},'');
  addEventListener('popstate',()=>{
    history.pushState({rolive:1},'');
    if(dialog)close();else ask();
  });
})()`)
	})
}
