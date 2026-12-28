"""Shared kit for every 2factory render: palette, materials, shapes, camera, light.

Units are CSS px of the floor (1 px = 0.1 Blender unit). X right, Z up, the
camera looks along +Y from a low height, orthographic, so sprites tile and
stack without parallax errors."""
import bpy, bmesh, math, os, sys
from mathutils import Vector, Matrix

U = 0.1                       # px -> Blender units
ELEV = math.radians(11)       # camera height angle

# ── palette ──
P = dict(
    shell="#2c4b55", teal="#19958b", teal_deep="#0f6b66", eye="#86f3df", amber="#ffb21c", red="#d42f22", kraft="#d99b58", paper="#fffdf6", brass="#c98d3c",
)

def lin(h, a=1.0):
    h = P.get(h, h).lstrip("#")
    c = [int(h[i:i+2], 16) / 255 for i in (0, 2, 4)]
    return tuple((x / 12.92 if x <= .04045 else ((x + .055) / 1.055) ** 2.4) for x in c) + (a,)

# ── scene ──
def reset(samples=48):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    s = bpy.context.scene
    s.render.engine = "CYCLES"
    try:
        pr = bpy.context.preferences.addons["cycles"].preferences
        pr.compute_device_type = "METAL"; pr.get_devices()
        for d in pr.devices: d.use = d.type == "METAL"
        s.cycles.device = "GPU"
    except Exception as e: print("CPU render:", e)
    s.cycles.samples = samples
    s.cycles.use_denoising = True
    s.cycles.max_bounces = 6
    s.render.film_transparent = True
    s.render.image_settings.file_format = "PNG"
    s.render.image_settings.color_mode = "RGBA"
    s.view_settings.view_transform = "Standard"
    s.view_settings.look = "None"
    w = bpy.data.worlds.new("w"); s.world = w; w.use_nodes = True
    world("#dfe8ea", .55)
    MATS.clear()
    return s

def world(color, strength):
    bg = bpy.context.scene.world.node_tree.nodes["Background"]
    bg.inputs[0].default_value = lin(color); bg.inputs[1].default_value = strength

def camera(x0, z0, x1, z1, scale=2, elev=ELEV):
    """Frame the px rectangle x0..x1, z0..z1 (as seen on the plane y=0)."""
    s = bpy.context.scene
    w, h = x1 - x0, z1 - z0
    cam = bpy.data.cameras.new("cam"); o = bpy.data.objects.new("cam", cam)
    s.collection.objects.link(o); s.camera = o
    cam.type = "ORTHO"; cam.sensor_fit = "HORIZONTAL"; cam.ortho_scale = w * U
    cx, cz = (x0 + x1) / 2 * U, (z0 + z1) / 2 * U
    d = Vector((0, -math.cos(elev), math.sin(elev)))
    # screen-vertical is z*cos(elev): keep px true on screen by centring in that space
    up = Vector((0, math.sin(elev), math.cos(elev)))
    o.location = Vector((cx, 0, 0)) + up * cz + d * 100
    o.rotation_euler = (math.pi / 2 - elev, 0, 0)
    cam.clip_end = 300
    s.render.resolution_x, s.render.resolution_y = round(w * scale), round(h * scale)
    s.render.resolution_percentage = 100
    return o

def area(loc, target, size, power, color="#ffffff", spread=180):
    l = bpy.data.lights.new("area", "AREA"); l.shape = "DISK"; l.size = size * U
    l.energy = power; l.color = lin(color)[:3]; l.spread = math.radians(spread)
    o = bpy.data.objects.new("area", l); bpy.context.scene.collection.objects.link(o)
    o.location = Vector(loc) * U
    o.rotation_euler = (Vector(target) * U - o.location).to_track_quat("-Z", "Y").to_euler()
    return o

def render(path, samples=None):
    s = bpy.context.scene
    if samples: s.cycles.samples = samples
    os.makedirs(os.path.dirname(path), exist_ok=True)
    s.render.filepath = path; bpy.ops.render.render(write_still=True)

# ── materials ──
MATS = {}
def mat(color, rough=.45, metal=0., coat=0., emit=0.):
    key = (color, rough, metal, coat, emit)
    if key in MATS: return MATS[key]
    m = bpy.data.materials.new(str(color)); m.use_nodes = True
    b = m.node_tree.nodes["Principled BSDF"].inputs
    b["Base Color"].default_value = lin(color); b["Roughness"].default_value = rough; b["Metallic"].default_value = metal
    b["Coat Weight"].default_value = coat; b["Coat Roughness"].default_value = .12
    if emit:
        b["Emission Color"].default_value = lin(color); b["Emission Strength"].default_value = emit
    MATS[key] = m
    return m

def glow_mat(hi, lo, strength=1.0, base="#fff3d8"):
    """Opal glass: bright in the middle, deeper at the rim."""
    m = bpy.data.materials.new("glow"); m.use_nodes = True; nt = m.node_tree
    b = nt.nodes["Principled BSDF"]
    b.inputs["Base Color"].default_value = lin(base); b.inputs["Roughness"].default_value = .22
    b.inputs["Coat Weight"].default_value = .6; b.inputs["Coat Roughness"].default_value = .08
    lw = nt.nodes.new("ShaderNodeLayerWeight"); lw.inputs[0].default_value = .35
    r = nt.nodes.new("ShaderNodeValToRGB")
    r.color_ramp.elements[0].color = lin(hi); r.color_ramp.elements[0].position = .12
    r.color_ramp.elements[1].color = lin(lo); r.color_ramp.elements[1].position = .92
    nt.links.new(lw.outputs["Facing"], r.inputs[0]); nt.links.new(r.outputs[0], b.inputs["Emission Color"])
    b.inputs["Emission Strength"].default_value = strength
    return m

# ── shapes (all take px) ──
def _obj(name, bm, m, smooth=40, bevel=0, sub=0):
    me = bpy.data.meshes.new(name); bm.normal_update(); bm.to_mesh(me); bm.free()
    o = bpy.data.objects.new(name, me); bpy.context.scene.collection.objects.link(o)
    if m: me.materials.append(m)
    for p in me.polygons: p.use_smooth = True
    if bevel:
        b = o.modifiers.new("b", "BEVEL"); b.width = bevel * U; b.segments = 4; b.limit_method = "ANGLE"; b.angle_limit = math.radians(35); b.harden_normals = True
    elif smooth: me.set_sharp_from_angle(angle=math.radians(smooth))
    if sub:
        s = o.modifiers.new("s", "SUBSURF"); s.levels = s.render_levels = sub
    return o

def box(loc, size, m, bevel=1.5, rot=(0, 0, 0), name="box"):
    bm = bmesh.new(); bmesh.ops.create_cube(bm, size=1)
    bmesh.ops.scale(bm, vec=Vector(size) * U, verts=bm.verts)
    o = _obj(name, bm, m, 0, min(bevel, min(size) * .48)); o.location = Vector(loc) * U; o.rotation_euler = [math.radians(a) for a in rot]
    return o

def cyl(loc, r, depth, m, bevel=1., rot=(0, 0, 0), r2=None, segs=56, name="cyl"):
    bm = bmesh.new(); bmesh.ops.create_cone(bm, cap_ends=True, segments=segs, radius1=r * U, radius2=(r if r2 is None else r2) * U, depth=depth * U)
    o = _obj(name, bm, m, 0, bevel); o.location = Vector(loc) * U; o.rotation_euler = [math.radians(a) for a in rot]
    return o

def ball(loc, r, m, scale=(1, 1, 1), rot=(0, 0, 0), name="ball"):
    bm = bmesh.new(); bmesh.ops.create_uvsphere(bm, u_segments=48, v_segments=28, radius=r * U)
    o = _obj(name, bm, m, 0); o.location = Vector(loc) * U; o.scale = scale; o.rotation_euler = [math.radians(a) for a in rot]
    return o

def lathe(profile, m, loc=(0, 0, 0), rot=(0, 0, 0), segs=64, thick=0, scale=(1, 1, 1), smooth=40, name="lathe"):
    """Revolve [(radius, z)…] around Z. Points are joined by a smooth curve through them."""
    pts = [Vector((r * U, 0, z * U)) for r, z in profile]
    bm = bmesh.new(); vs = [bm.verts.new(p) for p in pts]
    es = [bm.edges.new(e) for e in zip(vs, vs[1:])]
    bmesh.ops.spin(bm, geom=vs + es, axis=(0, 0, 1), cent=(0, 0, 0), dvec=(0, 0, 0), angle=math.tau, steps=segs, use_merge=True)
    bmesh.ops.remove_doubles(bm, verts=bm.verts, dist=1e-4); bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    o = _obj(name, bm, m, smooth); o.location = Vector(loc) * U; o.rotation_euler = [math.radians(a) for a in rot]; o.scale = scale
    if thick:
        t = o.modifiers.new("t", "SOLIDIFY"); t.thickness = thick * U; t.offset = 0
        b = o.modifiers.new("b", "BEVEL"); b.width = thick * .35 * U; b.segments = 3; b.angle_limit = math.radians(50)
    return o

def curve_profile(pts, n=8):
    """Catmull-Rom through (r, z) control points."""
    out = []; q = [pts[0]] + list(pts) + [pts[-1]]
    for i in range(1, len(q) - 2):
        for k in range(n):
            t = k / n
            out.append(tuple(.5 * (2 * q[i][a] + (q[i+1][a] - q[i-1][a]) * t + (2*q[i-1][a] - 5*q[i][a] + 4*q[i+1][a] - q[i+2][a]) * t*t + (3*q[i][a] - q[i-1][a] - 3*q[i+1][a] + q[i+2][a]) * t**3) for a in (0, 1)))
    out.append(tuple(pts[-1])); return [(max(0, r), z) for r, z in out]

def tube(points, r, m, cyclic=False, smooth=True, radii=None, name="tube"):
    cu = bpy.data.curves.new(name, "CURVE"); cu.dimensions = "3D"; cu.bevel_depth = r * U; cu.bevel_resolution = 8; cu.use_fill_caps = True; cu.resolution_u = 16
    if smooth:
        sp = cu.splines.new("BEZIER"); sp.bezier_points.add(len(points) - 1)
        for i, p in enumerate(points):
            b = sp.bezier_points[i]; b.co = Vector(p) * U; b.handle_left_type = b.handle_right_type = "AUTO"
            if radii: b.radius = radii[i]
    else:
        sp = cu.splines.new("POLY"); sp.points.add(len(points) - 1)
        for i, p in enumerate(points): sp.points[i].co = (*(Vector(p) * U), 1)
    sp.use_cyclic_u = cyclic
    o = bpy.data.objects.new(name, cu); bpy.context.scene.collection.objects.link(o); cu.materials.append(m)
    return o

def plate(points, depth, m, y=0, bevel=.6, name="plate"):
    """Flat outline in the XZ plane given in px, extruded along Y."""
    bm = bmesh.new(); f = bm.faces.new([bm.verts.new((x * U, 0, z * U)) for x, z in points])
    g = bmesh.ops.extrude_face_region(bm, geom=[f]); bmesh.ops.translate(bm, vec=(0, depth * U, 0), verts=[v for v in g["geom"] if isinstance(v, bmesh.types.BMVert)])
    bmesh.ops.recalc_face_normals(bm, faces=bm.faces)
    o = _obj(name, bm, m, 0, bevel); o.location = (0, y * U, 0)
    return o

def empty(loc=(0, 0, 0), name="grp"):
    o = bpy.data.objects.new(name, None); bpy.context.scene.collection.objects.link(o); o.location = Vector(loc) * U
    return o

def parent(objs, to):
    """Parent and keep world transforms."""
    bpy.context.view_layer.update()
    for o in objs:
        w = o.matrix_world.copy(); o.parent = to; o.matrix_parent_inverse = to.matrix_world.inverted(); o.matrix_world = w
    return to

def newest(before): return [o for o in bpy.context.scene.objects if o not in before]
def snap(): return set(bpy.context.scene.objects)

def group(before, loc=(0, 0, 0), turn=(0, 0, 0)):
    """Everything made since `before`, moved and turned as one."""
    e = empty(); parent([o for o in newest(before) if o != e], e); e.location = Vector(loc) * U; rot(e, *turn); return e

def rot(o, x=0, y=0, z=0): o.rotation_euler = [math.radians(a) for a in (x, y, z)]
def args(): return sys.argv[sys.argv.index("--") + 1:] if "--" in sys.argv else []
