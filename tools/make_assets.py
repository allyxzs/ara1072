#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#4da3ff"; ACCENT2 = "#38bdf8"
def font(size, bold=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        if os.path.exists(p): return ImageFont.truetype(p, size)
    return ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
# lanes: (region, [(highway, [(start_frac,end_frac,color,place)], gap_or_None)])
LANES = [
 ("SOUTHEAST", [("ROD-101", [(0.0,0.40,"#4da3ff","Porto Azul"),(0.52,1.0,"#facc15","Baia Clara")], (0.40,0.52)),
                ("ROD-040", [(0.0,0.58,"#4da3ff","Ouro Velho"),(0.58,1.0,"#f472b6","Pedra Lisa")], None)]),
 ("SOUTH", [("ROD-116", [(0.0,0.37,"#4da3ff","Campo Verde"),(0.37,0.72,"#2dd4bf","Mirante"),(0.72,1.0,"#a78bfa","Rio Manso")], None)]),
 ("NORTHEAST", [("ROD-230", [(0.0,0.55,"#4da3ff","Costa Serena"),(0.55,1.0,"#2dd4bf","Duna Branca")], None)]),
]
def frame(t=0.0):
    W,H=1200,750
    img=Image.new("RGB",(W,H),(5,11,22)); d=ImageDraw.Draw(img,"RGBA")
    for y in range(H):
        r=int(5+8*y/H); g=int(11+16*y/H); b=int(22+30*y/H)
        d.line([(0,y),(W,y)],fill=(r,g,b))
    d.ellipse([760,-240,1320,300],fill=hx(ACCENT)+(55,))
    d.ellipse([-240,460,320,920],fill=hx(ACCENT2)+(40,))
    d.rounded_rectangle([48,36,560,92],28,fill=(255,255,255,18),outline=(255,255,255,45))
    d.text((72,50),"ARA 1072 · Road Atlas",font=font(26,True),fill=(235,244,255))
    for i,lab in enumerate(["EN","PT","ES"]):
        x=930+i*72
        d.rounded_rectangle([x,36,x+60,92],28,fill=hx(ACCENT) if i==0 else (255,255,255,20))
        d.text((x+16,52),lab,font=font(20,True),fill=(3,20,38) if i==0 else (220,236,250))
    d.text((52,118),"Schematic road map · by region",font=font(30,True),fill=(240,248,255))
    # hero panel: schematic lanes
    d.rounded_rectangle([48,180,820,690],32,fill=(255,255,255,16),outline=(255,255,255,50),width=2)
    x0,x1=210,780; y=214
    for region, rows in LANES:
        d.text((76,y),region,font=font(19,True),fill=hx(ACCENT)); y+=34
        for hw, segs, gap in rows:
            d.text((76,y+2),hw,font=font(18,True),fill=(207,228,255))
            d.line([(x0,y+14),(x1,y+14)],fill=(255,255,255,60),width=4)
            if gap:
                gx0=x0+gap[0]*(x1-x0); gx1=x0+gap[1]*(x1-x0)
                d.rounded_rectangle([gx0,y+4,gx1,y+24],10,fill=(251,191,36,60),outline=(251,191,36,255),width=2)
                d.text(((gx0+gx1)/2-26,y+30),"gap 50 km",font=font(15,True),fill=(251,191,36))
            for a,b,col,place in segs:
                sx=x0+a*(x1-x0); ex=x0+b*(x1-x0); cx=(sx+ex)/2
                d.rounded_rectangle([sx,y+4,ex,y+24],10,fill=hx(ACCENT)+(120,),outline=hx(ACCENT)+(255,),width=2)
                r=9+int(2*t)
                d.ellipse([cx-r,y+14-r,cx+r,y+14+r],fill=hx(col),outline=(5,11,22),width=2)
                tw=d.textlength(place,font=font(15))
                d.text((cx-tw/2,y+32),place,font=font(15),fill=(157,191,221))
            y+=74
        y+=10
    # travelling marker on first lane
    mx=x0+ (0.05+0.9*t)*(x1-x0)
    d.ellipse([mx-8,240,mx+8,256],fill=(255,255,255),outline=hx(ACCENT),width=3)
    cards=[('COVERED','974 km'),('COVERAGE','95.1%'),('GAPS','1 · 50 km')]
    for i,(lab,val) in enumerate(cards):
        yy=180+i*132
        d.rounded_rectangle([852,yy,1152,yy+112],28,fill=(255,255,255,18),outline=(255,255,255,45))
        d.text((882,yy+18),lab,font=font(19,True),fill=hx(ACCENT))
        d.text((882,yy+48),val,font=font(38,True),fill=(255,255,255))
    d.rounded_rectangle([852,576,1152,690],28,fill=(255,255,255,18),outline=(255,255,255,45))
    d.text((882,594),"LONGEST",font=font(19,True),fill=hx(ACCENT))
    d.text((882,624),"Baia Clara 108 km",font=font(26,True),fill=(255,255,255))
    return img
def main():
    os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
    frame(0.35).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=140,loop=0)
    print("assets ok")
if __name__=="__main__": main()
