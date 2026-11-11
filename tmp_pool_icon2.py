from PIL import Image
from collections import deque
import os

src = r"C:\Users\17786\.cursor\projects\c-Users-17786-Test\assets\ic_game_pool_cutout.jpg"
img = Image.open(src).convert("RGBA")
w,h = img.size
px = img.load()
print("size", w,h, "corners", px[0,0], px[w-1,0], px[0,h-1], px[w-1,h-1])

def is_bg(r,g,b,a):
    luma = 0.2126*r + 0.7152*g + 0.0722*b
    if r < 22 and g < 22 and b < 22: return True
    if luma > 210 and abs(r-g)<20 and abs(g-b)<20: return True
    if luma > 185 and abs(r-g)<12 and abs(g-b)<12 and min(r,g,b)>160: return True
    return False

vis = [[False]*w for _ in range(h)]
q = deque([(0,0),(w-1,0),(0,h-1),(w-1,h-1),(w//2,0),(0,h//2),(w-1,h//2),(w//2,h-1)])
while q:
    x,y = q.popleft()
    if not (0<=x<w and 0<=y<h) or vis[y][x]:
        continue
    r,g,b,a = px[x,y]
    if not is_bg(r,g,b,a):
        continue
    vis[y][x]=True
    px[x,y]=(0,0,0,0)
    for dx,dy in ((1,0),(-1,0),(0,1),(0,-1)):
        q.append((x+dx,y+dy))

# fringe cleanup
for y in range(h):
    for x in range(w):
        r,g,b,a = px[x,y]
        if a==0: continue
        neigh=False
        for dx,dy in ((1,0),(-1,0),(0,1),(0,-1),(2,0),(-2,0),(0,2),(0,-2)):
            nx,ny=x+dx,y+dy
            if 0<=nx<w and 0<=ny<h and px[nx,ny][3]==0:
                neigh=True; break
        if neigh and is_bg(r,g,b,a):
            px[x,y]=(0,0,0,0)
        elif neigh and r<45 and g<45 and b<45:
            px[x,y]=(0,0,0,0)

out = img.resize((512,512), Image.Resampling.LANCZOS)
trans=sum(1 for p in out.getdata() if p[3]==0)
print("transparent pct", round(100*trans/(512*512),1), "corner", out.getpixel((0,0)), "edge40", out.getpixel((40,40)), "center", out.getpixel((256,256)))
dst = r"C:\Users\17786\Test\ugb-android\app\src\main\res\drawable\ic_game_pool.webp"
out.save(dst, "WEBP", quality=92, method=6)
print("saved", os.path.getsize(dst))
