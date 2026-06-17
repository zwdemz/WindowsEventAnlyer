"""生成 Windows Event 日志分析器应用图标(1024x1024 PNG)。
风格:圆角深蓝背景 + 盾牌轮廓 + 三条日志线条 + 右上角放大镜,呼应"日志分析"主题。
"""
from PIL import Image, ImageDraw


SIZE = 1024
img = Image.new("RGBA", (SIZE, SIZE), (0, 0, 0, 0))
d = ImageDraw.Draw(img)

# 配色
BG_TOP = (30, 58, 138)       # 深蓝
BG_BOTTOM = (14, 165, 233)   # 青蓝
SHIELD_FILL = (239, 246, 255, 235)
LINE_BLUE = (37, 99, 235)
LINE_AMBER = (245, 158, 11)
LINE_GREEN = (16, 185, 129)
LENS_RING = (255, 255, 255, 235)
LENS_HANDLE = (255, 255, 255, 235)

# 1. 圆角背景(纵向渐变,模拟盾牌底座)
for y in range(SIZE):
    t = y / SIZE
    r = int(BG_TOP[0] + (BG_BOTTOM[0] - BG_TOP[0]) * t)
    g = int(BG_TOP[1] + (BG_BOTTOM[1] - BG_TOP[1]) * t)
    b = int(BG_TOP[2] + (BG_BOTTOM[2] - BG_TOP[2]) * t)
    d.line([(0, y), (SIZE, y)], fill=(r, g, b, 255))

# 外层圆角遮罩:用蒙版裁出圆角
radius = 230
mask = Image.new("L", (SIZE, SIZE), 0)
md = ImageDraw.Draw(mask)
md.rounded_rectangle([0, 0, SIZE, SIZE], radius=radius, fill=255)
rounded = Image.new("RGBA", (SIZE, SIZE), (0, 0, 0, 0))
rounded.paste(img, (0, 0), mask)
img = rounded
d = ImageDraw.Draw(img)

# 2. 盾牌轮廓(居中偏上)
sw = 460          # 盾牌宽度
sh = 560          # 盾牌高度
cx = SIZE // 2
top = 150
left = cx - sw // 2
right = cx + sw // 2
bottom = top + sh
shoulder = top + 150   # 肩部转折点
mid = top + 360        # 收腰点
tip = bottom + 60      # 底部尖端

shield = [
    (left, top),                         # 左上
    (right, top),                        # 右上
    (right, shoulder),                   # 右肩
    (cx + 90, mid),                      # 右腰
    (cx, tip),                           # 底尖
    (cx - 90, mid),                      # 左腰
    (left, shoulder),                    # 左肩
]
# 盾牌外描边(浅色描边提升层次)
d.polygon(shield, outline=(219, 234, 254, 255), width=8)
# 内缩填充盾牌
inner = [(p[0], p[1]) for p in shield]
for i, (x, y) in enumerate(inner):
    if x > cx:
        inner[i] = (x - 4, y)
    elif x < cx:
        inner[i] = (x + 4, y)
d.polygon(inner, fill=SHIELD_FILL)

# 3. 盾牌内的三条日志线条(代表事件日志)
line_left = left + 70
line_right = right - 70
line_y = top + 200
gap = 70
for i, color in enumerate([LINE_BLUE, LINE_AMBER, LINE_GREEN]):
    y = line_y + i * gap
    # 短竖线(日志条目标记)
    d.rounded_rectangle([line_left, y, line_left + 16, y + 40], radius=4, fill=color)
    # 横向日志文本条(长短不一,模拟内容)
    w = [320, 220, 280][i]
    d.rounded_rectangle([line_left + 36, y + 8, line_left + 36 + w, y + 32], radius=8, fill=(color[0], color[1], color[2], 200))

# 4. 右上角放大镜(代表"分析")
lcx, lcy, lr = 720, 300, 110
# 镜片(半透明深蓝填充 + 白色描边)
d.ellipse([lcx - lr, lcy - lr, lcx + lr, lcy + lr], outline=LENS_RING, width=22)
# 把手
hx1, hy1 = lcx + int(lr * 0.72), lcy + int(lr * 0.72)
hx2, hy2 = hx1 + 90, hy1 + 90
d.line([(hx1, hy1), (hx2, hy2)], fill=LENS_HANDLE, width=34)

img.save("build/appicon.png")
print("已生成 build/appicon.png", img.size)
