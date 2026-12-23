// lt3d.js: a place built once in CSS 3D and filmed from named views (references/07-production.md, "A place built once,
// filmed from several sides"). The scaffold copies it to assets/kit/lt3d.js; load it after GSAP and the channel's kit.
// Flat 2D drawing on planes and boxes in a preserve-3d world; figures stand in it as SVG cards that turn to face the lens
// (cylindrical: they stay upright). Every frame is a pure function of one camera object tweened by the scene's paused GSAP
// timeline, so HyperFrames can seek in any order. No requestAnimationFrame, no clock, no layout reads after build.
//
// World units are px. y is up-negative: the floor is y = 0, a 400-tall wall spans y = -400..0. +z comes toward the lens.
// The camera is an eye: x, z = where it stands on the floor plan, h = eye height, yaw = turn (0 looks toward -z, 90 toward +x),
// tilt = look down (negative looks up), roll. It turns about itself.
//
//   const S = LT3D.stage(rootEl, { id: "B03", w: 1080, h: 1920, P: 900, horizon: 0.5, bg: "#..." });
//   S.plane("wall", { w: 1200, h: 700, at: [0, -700, -400], html: "<svg>..</svg>" });   // at = top-left corner, then rot
//   S.plane("floor", { w: 1600, h: 1600, at: [-800, 0, -800], rot: [90, 0, 0], html });  // rot [x, y, z] degrees
//   S.box("table", { w: 300, h: 120, d: 200, at: [200, 0, 100], faces: { front, left, right, top, back } });  // at = foot centre
//   const c = S.card("lan", { key: "lan", o: { pose: "stand" }, at: [-120, 0, 60], height: 300, shadow: true });
//        a figure from the kit (window.LT.put; height scales it by LT.CAST[key].size.h), or { svg, s } for any SVG drawn
//        about its feet. c.fig is the figure id for the kit's actor helpers. back: true = a dark, defocused silhouette, for
//        the near person of an over-the-shoulder shot (a card always shows its front); back: { dim: 0.06, blur: 14 } sets
//        how dark and how soft, the blur in screen px at any distance (default { dim: 0.12, blur: 10 }). rez: k = the card
//        is laid out k times bigger, so it stays sharp when the lens magnifies it up to ~k; left out, S.views sets it from
//        the closest view the card is seen in (3 to 8). Make the cards before S.views.
//   S.views({ wide: { z: 600, h: 320 }, close: { x: -120, z: 250, h: 260, tilt: 6, frame: { lan: "MCU" } } }); S.view("wide");
//        frame: { card: size } is the shot list's size for that view (ECU CU MCU MS MWS WS EWS, or a share 0-1): S.views
//        measures the card's share of the frame height and logs a console error when it is under 0.9 of the size's share,
//        so `npx hyperframes check` fails before a snapshot is looked at.
//   S.go(tl, t, "close", 1.2)          a move: a tween of the camera (stay on one side of the set)
//   S.drift(tl, t, dur, "close", { z: -40 })   the slow move after a move, by absolute targets
//   S.cut(tl, t, "reverse")            a hard cut: a change of side is a cut, a tween would walk the lens through the set
//   S.check("reverse")                 without rendering: per card {p, x, y, hpx, fill} = lens scale, screen centre, screen
//        height, and the share of the frame height it covers on screen.
//        p >= 50 means the card is at or behind the lens. Place every view with it before the first snapshot.
//
// Line weight on screen (07-production "Set the line weight on screen"): a card is drawn with its outline at the kit's
// width; the lens scales it again by p = P / (P - z), z its depth in camera space, so a push would thicken the outline.
// Each card's stroke widths become calc(N * var(--lw)) and frame() sets --lw = 1 / p: the outline keeps its px at any
// distance. Set pieces keep their drawn weight (they are meant to scale).
(() => {
  const SVGNS = "http://www.w3.org/2000/svg";
  const R = Math.PI / 180;
  const CAM0 = { x: 0, h: 300, z: 600, yaw: 0, tilt: 0, roll: 0 };
  // the subject's share of the frame height per shot size: the same table as mvflib/shots.py SIZES (a test keeps them equal)
  const SIZES = { ECU: 0.95, CU: 0.7, MCU: 0.55, MS: 0.45, MWS: 0.33, WS: 0.2, EWS: 0.08 };
  const FRAME_SLACK = 0.9;
  const REZ_MIN = 3, REZ_MAX = 8;

  function px(v) { return `${+v.toFixed(3)}px`; }

  // stroke-width="N" / stroke-width:N  ->  style stroke-width: calc(N * var(--lw)), so one CSS variable rescales every line
  function liveLines(svg) {
    svg.querySelectorAll("[stroke-width]").forEach((el) => {
      const n = parseFloat(el.getAttribute("stroke-width"));
      if (!isFinite(n)) return;
      el.removeAttribute("stroke-width");
      el.style.strokeWidth = `calc(${n}px * var(--lw, 1))`;
    });
    svg.querySelectorAll("[style*='stroke-width']").forEach((el) => {
      const m = /stroke-width:\s*([\d.]+)(px)?/.exec(el.getAttribute("style"));
      if (m && !/var\(--lw/.test(el.style.strokeWidth)) el.style.strokeWidth = `calc(${m[1]}px * var(--lw, 1))`;
    });
  }

  function stage(root, o = {}) {
    const id = o.id || root.dataset.compositionId || "set";
    const W = o.w || 1080, H = o.h || 1920, P = o.P || 1500;
    const ox = W / 2, oy = H * (o.horizon ?? 0.42);
    const vp = document.createElement("div");
    vp.id = `${id}-3d`;
    Object.assign(vp.style, { position: "absolute", left: 0, top: 0, width: px(W), height: px(H), overflow: "hidden",
      perspective: px(P), perspectiveOrigin: `${px(ox)} ${px(oy)}`, background: o.bg || "transparent" });
    const world = document.createElement("div");
    world.id = `${id}-world`;
    Object.assign(world.style, { position: "absolute", left: px(ox), top: px(oy), width: 0, height: 0, transformStyle: "preserve-3d" });
    vp.appendChild(world);
    (o.before ? root.insertBefore(vp, o.before) : root.appendChild(vp));

    const cam = { ...CAM0, ...(o.cam || {}) };
    const cards = [];
    let views = {};

    function el(name, w, h, html) {
      const d = document.createElement("div");
      d.id = `${id}-${name}`;
      Object.assign(d.style, { position: "absolute", left: 0, top: 0, width: px(w), height: px(h), transformStyle: "preserve-3d",
        backfaceVisibility: o.backfaces ? "visible" : "hidden" });
      if (html) d.innerHTML = html;
      return d;
    }
    const T = (at, rot = [0, 0, 0]) =>
      `translate3d(${px(at[0])},${px(at[1])},${px(at[2])}) rotateX(${rot[0]}deg) rotateY(${rot[1]}deg) rotateZ(${rot[2]}deg)`;

    // a flat set piece; at = where its top-left corner sits before rot (rot turns it about that corner)
    function plane(name, p) {
      const d = el(name, p.w, p.h, p.html);
      d.style.transformOrigin = "0 0";
      d.style.transform = T(p.at, p.rot);
      if (p.css) Object.assign(d.style, p.css);
      world.appendChild(d);
      return d;
    }
    // a box standing on the floor; at = centre of its foot; faces: html per face (missing faces are not drawn)
    function box(name, b) {
      const g = el(name, 0, 0);
      g.style.transform = T(b.at, [0, b.ry || 0, 0]);
      const { w, h, d } = b, f = b.faces || {};
      const put = (k, fw, fh, t) => {
        if (!f[k]) return;
        const s = el(`${name}-${k}`, fw, fh, f[k]);
        s.style.transformOrigin = "0 0";
        s.style.transform = t;
        g.appendChild(s);
      };
      put("front", w, h, `translate3d(${px(-w / 2)},${px(-h)},${px(d / 2)})`);
      put("back", w, h, `translate3d(${px(w / 2)},${px(-h)},${px(-d / 2)}) rotateY(180deg)`);
      put("right", d, h, `translate3d(${px(w / 2)},${px(-h)},${px(d / 2)}) rotateY(90deg)`);
      put("left", d, h, `translate3d(${px(-w / 2)},${px(-h)},${px(-d / 2)}) rotateY(-90deg)`);
      put("top", w, d, `translate3d(${px(-w / 2)},${px(-h)},${px(-d / 2)}) rotateX(90deg)`);
      world.appendChild(g);
      return g;
    }
    // a kit figure on a card that faces the lens; at = its feet. c.fig is the figure id for LT.actor.
    function card(name, c) {
      const fig = `${id}-${name}`;
      const svg = document.createElementNS(SVGNS, "svg");
      const s = c.height ? c.height / LT.CAST[c.key].size.h : (c.s || 1);   // height: the figure's height in world px (kit)
      svg.innerHTML = c.svg || LT.put(c.key, { id: fig, ...(c.o || {}) }, 0, 0, s, !!c.flip);
      const holder = el(`${name}-card`, 10, 10);
      holder.appendChild(svg);
      world.appendChild(holder);
      const b = svg.getBBox();                       // once, at build time: the drawing's own frame
      const pad = 40 * s;
      const bw = b.width + 2 * pad, bh = b.height + 2 * pad;
      svg.setAttribute("viewBox", `${b.x - pad} ${b.y - pad} ${bw} ${bh}`);
      svg.style.overflow = "visible";
      const footX = -(b.x - pad), footY = -(b.y - pad);  // the figure's origin (feet) inside the card
      liveLines(svg);
      // back: the figure as a dark silhouette, for a person seen from behind (a card always shows its front). Darkened only,
      // its eye still read as facing the lens; frame() blurs it by a screen-px radius whatever the card's k and distance.
      const back = !c.back ? null : { dim: 0.12, blur: 10, ...(typeof c.back === "object" ? c.back : c.back === true ? {} : { dim: c.back }) };
      let sh = null;
      if (c.shadow) {
        sh = el(`${name}-shadow`, 10, 10);
        sh.innerHTML = `<div style="width:${px(b.width * 0.9)};height:${px(b.width * 0.32)};border-radius:50%;` +
          `background:radial-gradient(closest-side, rgba(20,12,6,${c.shadow === true ? 0.35 : c.shadow}), rgba(20,12,6,0))"></div>`;
        world.insertBefore(sh, holder);
      }
      const rec = { name, fig, holder, svg, sh, at: [...c.at], footX, footY, k: 0, rez: c.rez || 0, back, bw, bh, h: b.height,
        sw: b.width, p: 1 };
      setK(rec, c.rez || REZ_MIN);
      cards.push(rec);
      if (Object.keys(views).length) fit();
      return rec;
    }

    // rez: the card is laid out k times bigger and shrunk back in its transform, so a push that magnifies it up to k times
    // stays sharp (a 3D card is rasterized at its own layout size, then magnified: at p 3 a k=1 card is visibly pixelated)
    function setK(c, k) {
      if (c.k === k) return;
      c.k = k;
      c.svg.setAttribute("width", c.bw * k); c.svg.setAttribute("height", c.bh * k);
      c.holder.style.width = px(c.bw * k); c.holder.style.height = px(c.bh * k);
    }
    // a card without its own rez gets one from the closest view it is on screen in (one more than that view's p)
    function fit() {
      for (const c of cards) {
        if (c.rez) continue;
        let p = 1;
        for (const name of Object.keys(views)) {
          const q = project(c.at[0], c.at[1] - c.h / 2, c.at[2], viewState(name));
          if (q.p < 50 && q.x > -W / 2 && q.x < 1.5 * W) p = Math.max(p, q.p);
        }
        setK(c, Math.min(REZ_MAX, Math.max(REZ_MIN, Math.ceil(p) + 1)));
      }
    }

    // depth of a world point in camera space, the same transform frame() writes (point -> eye-relative -> yaw -> tilt -> +P)
    function camZ(x, y, z) {
      const a = cam.yaw * R, b = -cam.tilt * R;
      const dx = x - cam.x, dy = y + cam.h, dz = z - cam.z;
      const z1 = -dx * Math.sin(a) + dz * Math.cos(a);
      const z2 = dy * Math.sin(b) + z1 * Math.cos(b);
      return P + z2;
    }
    const scaleAt = (x, y, z) => P / Math.max(1, P - camZ(x, y, z));

    function frame() {
      world.style.transform = `translateZ(${px(P)}) rotateZ(${cam.roll}deg) rotateX(${-cam.tilt}deg) rotateY(${cam.yaw}deg) ` +
        `translate3d(${px(-cam.x)},${px(cam.h)},${px(-cam.z)})`;
      for (const c of cards) {
        const [x, y, z] = c.at;
        c.holder.style.transformOrigin = `${px(c.footX * c.k)} ${px(c.footY * c.k)}`;
        c.holder.style.transform = `translate3d(${px(x - c.footX * c.k)},${px(y - c.footY * c.k)},${px(z)}) rotateY(${-cam.yaw}deg) scale(${1 / c.k})`;
        c.p = scaleAt(x, y - c.h / 2, z);
        c.holder.style.setProperty("--lw", (1 / c.p).toFixed(4));
        if (c.back) c.svg.style.filter = `brightness(${c.back.dim})` + (c.back.blur ? ` blur(${px(c.back.blur * c.k / c.p)})` : "");
        if (c.sh) {
          const w = c.sw * 0.9, h = c.sw * 0.32;
          c.sh.style.transform = `translate3d(${px(x - w / 2)},${px(y - h / 2)},${px(z)}) rotateX(90deg)`;
          c.sh.style.transformOrigin = "50% 50%";
        }
      }
    }

    // a world point through the lens: p (scale), screen x/y; the same math as frame()
    function project(x, y, z, at = cam) {
      const a = at.yaw * R, b = -at.tilt * R;
      const dx = x - at.x, dy = y + at.h, dz = z - at.z;
      const x1 = dx * Math.cos(a) + dz * Math.sin(a), z1 = -dx * Math.sin(a) + dz * Math.cos(a);
      const y2 = dy * Math.cos(b) - z1 * Math.sin(b), z2 = dy * Math.sin(b) + z1 * Math.cos(b);
      const p = P / Math.max(P / 50, -z2);
      return { p: +p.toFixed(2), x: Math.round(ox + x1 * p), y: Math.round(oy + y2 * p) };
    }
    function check(name) {
      const at = viewState(name), out = {};
      for (const c of cards) {
        const q = project(c.at[0], c.at[1] - c.h / 2, c.at[2], at);
        const top = project(c.at[0], c.at[1] - c.h, c.at[2], at).y, foot = project(c.at[0], c.at[1], c.at[2], at).y;
        const seen = q.p < 50 && q.x >= 0 && q.x <= W;
        const fill = seen ? Math.max(0, Math.min(H, foot) - Math.max(0, top)) / H : 0;
        out[c.name] = { ...q, hpx: Math.round(c.h * q.p), fill: +fill.toFixed(3) };
      }
      return out;
    }
    // frame: { card: size } on a view = the shot list's size; a subject under it is a console error (hyperframes check fails)
    function gate(v) {
      const bad = [];
      for (const name of Object.keys(v)) {
        const want = v[name].frame;
        if (!want) continue;
        const got = check(name);
        for (const [card, size] of Object.entries(want)) {
          const need = typeof size === "number" ? size : SIZES[String(size).toUpperCase()];
          if (need === undefined) { bad.push(`view "${name}": size ${size} is none of ${Object.keys(SIZES).join(" ")}`); continue; }
          if (!got[card]) { bad.push(`view "${name}": no card "${card}" (make the cards before S.views)`); continue; }
          if (got[card].fill < need * FRAME_SLACK)
            bad.push(`view "${name}": ${card} fills ${Math.round(got[card].fill * 100)}% of the frame height, ${size} wants ` +
              `${Math.round(need * 100)}% (p ${got[card].p}, screen y ${got[card].y}): move the camera closer or lower the size`);
        }
      }
      for (const m of bad) console.error(`lt3d ${id} ${m}`);
      return bad;
    }

    function views_(v = {}) {   // S.views() with nothing reads the map
      views = { ...views, ...v };
      fit();
      gate(v);
      if (cards.length) frame();
      return views;
    }
    function viewState(name) {
      if (!views[name]) throw new Error(`lt3d: no view "${name}" (have ${Object.keys(views).join(", ")})`);
      return { ...CAM0, ...views[name] };
    }
    function view(name) { Object.assign(cam, viewState(name)); frame(); }
    function go(tl, t, name, dur, ease = "power2.inOut") {
      tl.to(cam, { ...viewState(name), duration: dur, ease, onUpdate: frame }, t);
      return t + dur;
    }
    // the slow move after a move, never a dead stop: from view `from` by `by` (absolute targets, so a seek in any order agrees)
    function drift(tl, t, dur, from, by, ease = "sine.out") {
      const s = viewState(from), to = {};
      for (const k of Object.keys(by)) to[k] = s[k] + by[k];
      tl.to(cam, { ...to, duration: dur, ease, onUpdate: frame }, t);
      return t + dur;
    }
    // a hard cut to a view at t (a change of side is a cut: a tween would walk the lens through the set)
    function cut(tl, t, name) { tl.set(cam, { ...viewState(name), onUpdate: frame }, t); return t; }
    function bind(tl) { tl.eventCallback("onUpdate", frame); return tl; }

    return { id, cam, world, view: view, views: views_, go, cut, drift, check, project, frame, bind, plane, box, card, cards, scaleAt, camZ, W, H, P };
  }

  window.LT3D = { stage, liveLines };
})();
