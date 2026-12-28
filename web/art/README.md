# The floor's pictures

Blender scripts for the machines, gate, belts, roof and tools of the
factory floor. Their output is `web/src/factory/sprites/`; change it here, never
there.

```bash
web/art/build.sh              # everything, a few minutes
web/art/build.sh 't-*,gate*'  # only these, after one full run
```

It needs Blender 5 (set `BLENDER` if it is not in `/Applications`) and Python 3
with Pillow. Renders go to `web/art/.raw/`, which git ignores.

| File | Makes |
|---|---|
| `common.py` | Camera, light, materials and shapes that all scenes share |
| `factory.py` | Machines, gate, room, belts, roof, lamp, beacon, packages |
| `tools.py` | What a worker holds |
| `pack.py` | Crops the renders into sheets and writes `sprites.css` |

- Everything is lit evenly. Day, night and lamp light are CSS
  (`web/src/factory/scene.css`), so never render a mood.
- A `-on` picture holds only what glows. It lies over the room's light.
- The machine for a new stage is a scene `m-<kind>` in `factory.py`, a row in
  `KIND` (`layout.ts`) and the scene's width in `FRAME` (`machines.tsx`). Without
  them the stage gets `m-generic`.
- Workers are not here. They are drawn in code, in `Worker.tsx`.
