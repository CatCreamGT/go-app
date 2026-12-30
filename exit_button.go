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

func addBackButton(base string, win *mygo.Window) {
	mygo.SetOrientations(mygo.OrientationAny)
	mygo.SystemBars.SetHidden(true)
	win.OnClosed(func() {
		mygo.SystemBars.SetHidden(false)
		mygo.SetOrientations(mygo.OrientationPortrait)
	})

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
  const shield=e=>{for(const n of ['pointerdown','pointerup','mousedown','mouseup','touchstart','touchend','click'])e.addEventListener(n,v=>v.stopPropagation())};

  const b=el('div',Z+'left:14px;top:12px;width:44px;height:44px;border-radius:50%;background:rgba(18,18,21,.88);display:flex;align-items:center;justify-content:center;cursor:pointer;touch-action:none;user-select:none;-webkit-tap-highlight-color:transparent');
  b.setAttribute('role','button');
  b.setAttribute('aria-label','Menu');
  const img=el('img','width:24px;height:24px;pointer-events:none');
  img.src=logo;
  b.appendChild(img);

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

  b.addEventListener('click',ask);
  shield(b);
  document.body.appendChild(b);
  document.documentElement.classList.add('rolive-app');

  const arm=()=>{if(!history.state||!history.state.rolive)history.pushState({rolive:1},'')};
  for(const n of ['pointerup','touchend','click','keydown'])addEventListener(n,arm,true);
  addEventListener('popstate',()=>{if(dialog)close();else ask()});
})()`)
	})
}
