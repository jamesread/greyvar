"""Hairstyles drawn here rather than by PixelLab (assemble.py): built on the
short style's hair (the scalp it covers, its outline), in the hair slot's key
colours (dark, mid, light) and the rig's outline, for each direction's
standing pose; assemble.py moves them with the head like every style.

    spiky   the short hair with a row of spikes up from the crown (leaning
            back seen from the side), lit from the left
    mohawk  a crest down the middle of the head, front to back, the sides
            shaved (the body layer's bald head shows)
"""

OUTLINE = (0x15, 0x12, 0x15)
# Nothing above this row in the standing pose: the head bobs up a pixel in
# some frames and the bump pose lifts the hair one more (rig bumpUp).
TOP_ROW = 2
DARK, MID, LIGHT = (0x3e, 0x28, 0x2b), (0x4e, 0x2c, 0x29), (0x61, 0x3a, 0x41)


def _top(px, x):
    ys = [y for (xx, y) in px if xx == x]
    return min(ys) if ys else None


def _outline(fill, base_outline=frozenset()):
    """fill {p: colour}: pixels on its edge (a 4-neighbour outside it) become
    the outline; pixels that were outline but are now inside stay as filled."""
    out = dict(fill)
    for (x, y) in fill:
        if any((x + dx, y + dy) not in fill for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
            out[(x, y)] = OUTLINE
    return out


def _centre(short):
    xs = [x for (x, y) in short]
    return (min(xs) + max(xs)) // 2


def _spike(fill, tip_x, tip_y, base_y, lean, half=1.5):
    """A spike: from its tip down to base_y, widening, leaning by lean px
    from tip to base; lit on the left, shaded on the right, dark at its foot."""
    rows = max(base_y - tip_y, 1)
    for y in range(tip_y, base_y + 1):
        t = (y - tip_y) / rows
        cx = tip_x + lean * t
        w = half * t + 0.5
        for x in range(round(cx - w), round(cx + w) + 1):
            c = LIGHT if x < cx - 0.25 else (MID if x > cx + 0.25 else LIGHT)
            if y >= base_y - 1 and t > 0.8:
                c = DARK if x > cx else MID
            fill[(x, y)] = c


def spiky(direction, short):
    fill = {p: c for p, c in short.items()}
    # the short style's outline on top of the head becomes hair under the spikes
    for p, c in short.items():
        if c == OUTLINE:
            fill[p] = DARK
    cx = _centre(short)
    if direction in ('south', 'north'):
        tips = [(-6, 1, -1.5), (-3, 2, -0.5), (0, 3, 0), (3, 2, 0.5), (6, 1, 1.5)]  # (dx, height, lean)
    else:
        back = 1 if direction == 'west' else -1  # the back of the head, seen from the side
        tips = [(-4 * back, 1, 1.5 * back), (-1 * back, 2, 1.5 * back), (2 * back, 3, 2 * back), (5 * back, 2, 2 * back)]
    for dx, h, lean in tips:
        x = cx + dx
        top = _top(short, x)
        if top is None:
            continue
        _spike(fill, x - round(lean), max(top - h, TOP_ROW), top + 1, lean)
    return _outline(fill)


def mohawk(direction, short):
    cx = _centre(short)
    top = {x: _top(short, x) for x in {x for (x, y) in short}}
    fill = {}
    if direction in ('south', 'north'):
        # the crest seen end on: a strip down the middle, standing up
        for (x, y), c in short.items():
            if abs(x - cx) <= 2 and y <= top[x] + 5:
                fill[(x, y)] = LIGHT if x < cx else (MID if x > cx else LIGHT)
        heights = {cx - 2: 0, cx - 1: 2, cx: 3, cx + 1: 2, cx + 2: 0}
        for x, h in heights.items():
            for y in range(max(top[x] - h, TOP_ROW), top[x] + 1):
                fill[(x, y)] = LIGHT if x < cx else (MID if x > cx else LIGHT)
    else:
        # seen from the side: a fin along the top, front to back, with points
        back = 1 if direction == 'west' else -1
        xs = sorted(top)
        for x in xs[1:-1]:
            for y in range(top[x], top[x] + 3):
                fill[(x, y)] = MID if y > top[x] else LIGHT
            # points rising towards the back of the head, a tip every other
            # column: the crest seen side on
            i = (xs[-1] - x) if back > 0 else (x - xs[0])  # 0 at the front
            h = (i * 2) // max(len(xs) - 1, 1) + (1 if i % 2 == 1 else 0) + 1
            h = min(h, top[x] - TOP_ROW)
            for y in range(top[x] - h, top[x]):
                fill[(x, y)] = LIGHT if (y - (top[x] - h)) < (h + 1) // 2 else MID
    return _outline(fill)


STYLES = {'spiky': spiky, 'mohawk': mohawk}
