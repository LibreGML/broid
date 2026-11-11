from PIL import Image
from collections import deque
import os

src = r"C:\Users\\17786\.cursor\projects\c-Users-17786-Test\assets\ic_game_pool_cutout.jpg"
img = Image.open(src).convert("RGBA")
w,h = img.size
px = img.load()

def is_bg(r,g,b,a):
    luma = 0.2126*r + 0.7152*g + 0.0722*b
    # white / light gray / cream plate / soft beige shadow disc
    if r < 18 and g < 18 and b < 18: return True
    if luma > 200 and abs(r-g)<30 and abs(g-b)<30: return True
    if luma > 160 and abs(r-g)<25 and abs(g-b)<25 and min(r,g,b) > 130: return True
    # warm beige plate under table
    if r > 170 and g > 150 and b > 120 and abs(r-g)<40 and (r-b)>20 and luma > 155: return True
    if r > 190 and g > 175 and b > 150 and luma > 175: return True
    return False

vis=[[False]*w for _ in range(h)]
q=deque([(0,0),(w-1,0),(0,h-1),(w-1,h-1),(w//2,0),(0,h//2),(w-1,h//2),(w//2,h-1),
         (w//4,0),(3*w//4,0),(0,h//4),(0,3*h//4)])
while q:
    x,y=q.popleft()
    if not (0<=x<w and 0<=y<h) or vis[y][x]: continue
    r,g,b,a=px[x,y]
    if not is_bg(r,g,b,a): continue
    vis[y][x]=True
    px[x,y]=(0,0,0,0)
    for dx,dy in ((1,0),(-1,0),(0,1),(0,-1)):
        q.append((x+dx,y+dy))

# expand punch for soft fringe
for _ in range(2):
  for y in range(h):
    for x in range(w):
      r,g,b,a=px[x,y]
      if a==0: continue
      neigh=any(0<=x+dx<w and 0<=y+dy<h and px[x+dx,y+dy][3]==0 for dx,dy in ((1,0),(-1,0),(0,1),(0,-1),(2,0),(-2,0),(0,2),(0,-2)))
      if neigh and (is_bg(r,g,b,a) or (luma:=0.2126*r+0.7152*g+0.0722*b)>145 and abs(r-g)<35 and min(r,g,b)>110):
        px[x,y]=(0,0,0,0)

out=img.resize((512,512), Image.Resampling.LANCZOS)
trans=sum(1 for p in out.getdata() if p[3]==0)
print("transparent pct", round(100*trans/(512*512),1), "bbox", out.getbbox(), "corner", out.getpixel((0,0)), "c", out.getpixel((256,256)))
dst=r"C:\Users\17786\Test\ugb-android\app\src\main\res\drawable\ic_game_pool.webp"
out.save(dst,"WEBP",quality=92,method=6)
print("saved", os.path.getsize(dst))
