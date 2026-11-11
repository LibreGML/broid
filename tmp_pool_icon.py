from PIL import Image
from collections import deque
import os

src = r"C:\Users\17786\.cursor\projects\c-Users-17786-Test\assets\ic_game_pool_gen.jpg"
img = Image.open(src).convert("RGBA")
w,h = img.size
px = img.load()
vis = [[False]*w for _ in range(h)]
q = deque([(0,0),(w-1,0),(0,h-1),(w-1,h-1)])

def is_bg(r,g,b,a):
    # solid black plate outside rounded table
    return r < 18 and g < 18 and b < 18

while q:
    x,y = q.popleft()
    if not (0<=x<w and 0<=y<h) or vis[y][x]:
        continue
    r,g,b,a = px[x,y]
    if not is_bg(r,g,b,a):
        continue
    vis[y][x] = True
    px[x,y] = (0,0,0,0)
    for dx,dy in ((1,0),(-1,0),(0,1),(0,-1)):
        nx,ny = x+dx,y+dy
        if 0<=nx<w and 0<=ny<h and not vis[ny][nx]:
            q.append((nx,ny))

# Soften anti-aliased black fringe near transparent
for y in range(h):
    for x in range(w):
        r,g,b,a = px[x,y]
        if a==0: continue
        neigh=False
        for dx,dy in ((1,0),(-1,0),(0,1),(0,-1)):
            nx,ny=x+dx,y+dy
            if 0<=nx<w and 0<=ny<h and px[nx,ny][3]==0:
                neigh=True; break
        if neigh and r<40 and g<40 and b<40:
            # fade fringe
            px[x,y]=(0,0,0,0)

out = img.resize((512,512), Image.Resampling.LANCZOS)
trans=sum(1 for p in out.getdata() if p[3]==0)
print("transparent pct", round(100*trans/(512*512),1), "corner", out.getpixel((0,0)), "near edge", out.getpixel((40,40)), "center", out.getpixel((256,256)))
dst = r"C:\Users\17786\Test\ugb-android\app\src\main\res\drawable\ic_game_pool.webp"
out.save(dst, "WEBP", quality=92, method=6)
png = r"C:\Users\17786\Test\ugb-android\app\src\main\res\drawable\ic_game_pool.png"
if os.path.exists(png):
    os.remove(png)
print("saved", dst, os.path.getsize(dst))
