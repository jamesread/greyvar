#!/usr/bin/env python3
"""Pick the kept chop/dig frames from PixelLab's six, strip ground and
flying dirt (anything not joined to the figure, or below the feet line),
and turn the tool's wood and dirt, which PixelLab draws in the hair ramp,
into the tool's browns so they go on the never-recoloured tool layer
(hair-coloured pixels other than the head's hair and the shoes).

Usage: python3 clean_tool_frames.py DIR, where DIR/raw/ holds PixelLab's
frames as <chop|dig>_<dir>_<i>.png (the urls in base_v2/download.cfg);
writes DIR/clean/<anim>_<dir>_<n>.png (copy them into base_v2/) and a
6x preview sheet per animation."""
import sys,os
from PIL import Image
D=sys.argv[1]; FEET=36; HEAD_TOP=10  # rows on PixelLab's 48px canvas
KEEP={'chop':{'south':[0,2,4,5],'east':[1,2,4,5],'north':[1,2,4],'west':[1,2,4,5]},
      'dig':{'south':[1,2,3,5],'east':[1,2,4],'north':[1,2,5],'west':[0,1,2,3]}}
SHIRT={(0x85,0x16,0x67),(0xa6,0x16,0x84),(0xc4,0x2f,0x95)}
PANTS={(0x1e,0x2a,0x5e),(0x2e,0x3e,0x86),(0x4a,0x5e,0xa8)}
DIRT={(0x3e,0x28,0x2b):(0x68,0x32,0x06),(0x4e,0x2c,0x29):(0x68,0x32,0x06),(0x61,0x3a,0x41):(0xa0,0x66,0x22)}
os.makedirs(D+'/clean',exist_ok=True)
for a,dirs in KEEP.items():
    for d,idx in dirs.items():
        for n,i in enumerate(idx):
            im=Image.open(f'{D}/raw/{a}_{d}_{i}.png').convert('RGBA'); W,H=im.size; px=im.load()
            # Seen from the front, the raised axe is behind the head, drawn
            # in the hair browns: crop what pokes above the head top
            # (HEAD_TOP), or it would sit on the hair layer as a tuft.
            top=HEAD_TOP if (a,d)==('chop','south') else 0
            pts={(x,y) for x in range(W) for y in range(H) if px[x,y][3]>0 and top<=y<=FEET}
            comps=[];seen=set()
            for s in pts:
                if s in seen: continue
                c=set();todo=[s]
                while todo:
                    p=todo.pop()
                    if p in c or p not in pts: continue
                    c.add(p);x,y=p
                    todo+=[(x+dx,y+dy) for dx in(-1,0,1) for dy in(-1,0,1)]
                seen|=c;comps.append(c)
            keep=max(comps,key=len)
            collar=min((y for (x,y) in keep if px[x,y][:3] in SHIRT),default=H)
            # Shoes are drawn in the hair browns too: a hair-coloured piece
            # touching the trousers is a shoe, not dirt.
            # The hair: hair-coloured pixels joined to the top of the head,
            # above the collar. Any other hair-coloured pixel is the tool's
            # wood (PixelLab draws handles in the hair browns) or dirt.
            browns={(x,y) for (x,y) in keep if px[x,y][:3] in DIRT}
            above=[q for q in browns if q[1]<=collar]
            parts=[];seen=set()
            for q0 in above:
                if q0 in seen: continue
                c=set();todo=[q0]
                while todo:
                    q=todo.pop()
                    if q in c or q not in browns or q[1]>collar: continue
                    c.add(q);x,y=q
                    todo+=[(x+1,y),(x-1,y),(x,y+1),(x,y-1)]
                seen|=c;parts.append(c)
            # the hair is the piece filling most of the head's rows
            head=max(parts,key=lambda c:sum(1 for _,y in c if HEAD_TOP<=y<HEAD_TOP+8),default=set())
            hairy=browns-head
            shoes=set()
            for s0 in hairy:
                if s0 in shoes: continue
                c=set();todo=[s0]
                while todo:
                    q=todo.pop()
                    if q in c or q not in hairy: continue
                    c.add(q);x,y=q
                    todo+=[(x+1,y),(x-1,y),(x,y+1),(x,y-1)]
                if min(y for _,y in c)>=FEET-4 and any((x+dx,y+dy) in keep and px[x+dx,y+dy][:3] in PANTS for (x,y) in c for dx in(-1,0,1) for dy in(-1,0,1)):
                    shoes|=c
            out=Image.new('RGBA',(W,H)); n_dirt=0
            for (x,y) in keep:
                c=px[x,y][:3]
                if (x,y) in hairy and (x,y) not in shoes:
                    c=DIRT[c]; n_dirt+=1
                out.putpixel((x,y),c+(255,))
            out.save(f'{D}/clean/{a}_{d}_{n}.png')
            if n_dirt: print(a,d,i,'dirt recoloured',n_dirt)
S=6
for a in KEEP:
    sheet=Image.new('RGBA',(4*(48*S+4),4*(48*S+4)),(120,170,90,255))
    for r,d in enumerate(['south','east','north','west']):
        for c in range(len(KEEP[a][d])):
            im=Image.open(f'{D}/clean/{a}_{d}_{c}.png')
            sheet.alpha_composite(im.resize((48*S,48*S),Image.NEAREST),(c*(48*S+4),r*(48*S+4)))
    sheet.save(f'{D}/{a}_clean.png')
