import { Canvas, useFrame, useThree } from "@react-three/fiber";
import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type MutableRefObject,
} from "react";
import * as THREE from "three";
import "./HeroParticleOrb.css";

const RADIUS = 1.35;
const INFLUENCE = 0.72;
const INFLUENCE_SQ = INFLUENCE * INFLUENCE;
const PUSH = 2.8;
const SPRING = 14;
const DAMP = 0.86;
const SETTLE_EPS = 1e-5;
const SETTLE_POS_EPS = 1e-5;

function pickCount() {
  if (typeof window === "undefined") return 1400;
  const cores = navigator.hardwareConcurrency || 4;
  const mem = (navigator as Navigator & { deviceMemory?: number }).deviceMemory ?? 4;
  const mobile = window.matchMedia("(max-width: 640px)").matches;
  if (mobile || cores <= 4 || mem <= 4) return 1000;
  if (cores <= 6 || mem <= 6) return 1400;
  return 1800;
}

function makeDotTexture() {
  const size = 32;
  const canvas = document.createElement("canvas");
  canvas.width = size;
  canvas.height = size;
  const ctx = canvas.getContext("2d");
  if (!ctx) return null;
  const g = ctx.createRadialGradient(size / 2, size / 2, 0, size / 2, size / 2, size / 2);
  g.addColorStop(0, "rgba(255,255,255,1)");
  g.addColorStop(0.4, "rgba(180,230,255,0.8)");
  g.addColorStop(1, "rgba(0,0,0,0)");
  ctx.fillStyle = g;
  ctx.fillRect(0, 0, size, size);
  const tex = new THREE.CanvasTexture(canvas);
  tex.generateMipmaps = false;
  tex.minFilter = THREE.LinearFilter;
  tex.magFilter = THREE.LinearFilter;
  tex.needsUpdate = true;
  return tex;
}

function fibonacciSphere(i: number, n: number, r: number) {
  const t = (i + 0.5) / n;
  const y = 1 - 2 * t;
  const rad = Math.sqrt(Math.max(0, 1 - y * y));
  const phi = Math.PI * (3 - Math.sqrt(5)) * i;
  return [Math.cos(phi) * rad * r, y * r, Math.sin(phi) * rad * r] as const;
}

type PointerState = {
  active: boolean;
  x: number;
  y: number;
  z: number;
};

function ParticleSphere({
  pointer,
  count,
}: {
  pointer: MutableRefObject<PointerState>;
  count: number;
}) {
  const points = useRef<THREE.Points>(null);
  const rot = useRef(0);
  const settled = useRef(false);
  const inv = useMemo(() => new THREE.Matrix4(), []);
  const map = useMemo(() => makeDotTexture(), []);

  const { geometry, base, vel } = useMemo(() => {
    const baseArr = new Float32Array(count * 3);
    const colorArr = new Float32Array(count * 3);
    const velArr = new Float32Array(count * 3);
    const cNear = new THREE.Color("#bae6fd");
    const cMid = new THREE.Color("#38bdf8");
    const cFar = new THREE.Color("#0369a1");
    const tmpC = new THREE.Color();

    for (let i = 0; i < count; i += 1) {
      const [x, y, z] = fibonacciSphere(i, count, RADIUS);
      const shell = 0.84 + ((i * 19) % 18) * 0.009;
      const i3 = i * 3;
      baseArr[i3] = x * shell;
      baseArr[i3 + 1] = y * shell;
      baseArr[i3 + 2] = z * shell;

      const mix = (i % 7) / 6;
      tmpC.copy(cNear).lerp(cMid, mix).lerp(cFar, mix * 0.45);
      colorArr[i3] = tmpC.r;
      colorArr[i3 + 1] = tmpC.g;
      colorArr[i3 + 2] = tmpC.b;
    }

    const geom = new THREE.BufferGeometry();
    geom.setAttribute("position", new THREE.BufferAttribute(baseArr.slice(), 3));
    geom.setAttribute("color", new THREE.BufferAttribute(colorArr, 3));
    return { geometry: geom, base: baseArr, vel: velArr };
  }, [count]);

  useFrame((_, dt) => {
    const mesh = points.current;
    if (!mesh) return;

    const clamped = dt > 0.033 ? 0.033 : dt;
    rot.current += clamped * 0.18;
    mesh.rotation.y = rot.current;
    mesh.rotation.x = Math.sin(rot.current * 0.35) * 0.12;

    const p = pointer.current;
    const active = p.active;

    // Idle cloud: rotate only — same look, near-zero CPU
    if (!active && settled.current) return;

    let ix = 0;
    let iy = 0;
    let iz = 0;
    if (active) {
      inv.copy(mesh.matrixWorld).invert();
      const e = inv.elements;
      const x = p.x;
      const y = p.y;
      const z = p.z;
      ix = e[0] * x + e[4] * y + e[8] * z + e[12];
      iy = e[1] * x + e[5] * y + e[9] * z + e[13];
      iz = e[2] * x + e[6] * y + e[10] * z + e[14];
    }

    const attr = mesh.geometry.getAttribute("position") as THREE.BufferAttribute;
    const arr = attr.array as Float32Array;
    const springK = SPRING * clamped;
    const impulseScale = PUSH * clamped * 18;
    let hot = 0;
    let moving = 0;
    let wrote = 0;

    for (let i = 0; i < count; i += 1) {
      const i3 = i * 3;
      let px = arr[i3];
      let py = arr[i3 + 1];
      let pz = arr[i3 + 2];

      let vx = vel[i3];
      let vy = vel[i3 + 1];
      let vz = vel[i3 + 2];

      const ox = px - base[i3];
      const oy = py - base[i3 + 1];
      const oz = pz - base[i3 + 2];
      const offsetSq = ox * ox + oy * oy + oz * oz;
      const speedSq = vx * vx + vy * vy + vz * vz;

      let inRange = false;
      let dx = 0;
      let dy = 0;
      let dz = 0;
      let distSq = 0;

      if (active) {
        dx = px - ix;
        dy = py - iy;
        dz = pz - iz;
        distSq = dx * dx + dy * dy + dz * dz;
        inRange = distSq < INFLUENCE_SQ && distSq > 1e-8;
      }

      // Local scatter: skip particles far from cursor that already rest at home
      if (!inRange && speedSq < SETTLE_EPS && offsetSq < SETTLE_POS_EPS) {
        continue;
      }

      vx += (base[i3] - px) * springK;
      vy += (base[i3 + 1] - py) * springK;
      vz += (base[i3 + 2] - pz) * springK;

      if (inRange) {
        const dist = Math.sqrt(distSq);
        const t = 1 - dist / INFLUENCE;
        const falloff = t * t * (3 - 2 * t);
        if (falloff > hot) hot = falloff;
        const invDist = 1 / dist;
        let nx = dx * invDist;
        let ny = dy * invDist;
        let nz = dz * invDist;
        const plen = Math.sqrt(px * px + py * py + pz * pz) || 1;
        nx = nx * 0.65 + (px / plen) * 0.35;
        ny = ny * 0.65 + (py / plen) * 0.35;
        nz = nz * 0.65 + (pz / plen) * 0.35;
        const nlen = Math.sqrt(nx * nx + ny * ny + nz * nz) || 1;
        const impulse = (falloff * impulseScale) / nlen;
        vx += nx * impulse;
        vy += ny * impulse;
        vz += nz * impulse;
      }

      vx *= DAMP;
      vy *= DAMP;
      vz *= DAMP;

      px += vx * clamped;
      py += vy * clamped;
      pz += vz * clamped;

      vel[i3] = vx;
      vel[i3 + 1] = vy;
      vel[i3 + 2] = vz;
      arr[i3] = px;
      arr[i3 + 1] = py;
      arr[i3 + 2] = pz;
      wrote += 1;

      if (
        vx * vx + vy * vy + vz * vz > SETTLE_EPS ||
        (px - base[i3]) * (px - base[i3]) +
          (py - base[i3 + 1]) * (py - base[i3 + 1]) +
          (pz - base[i3 + 2]) * (pz - base[i3 + 2]) >
          SETTLE_POS_EPS
      ) {
        moving = 1;
      }
    }

    if (wrote > 0) attr.needsUpdate = true;
    settled.current = !moving && !active;

    const mat = mesh.material as THREE.PointsMaterial;
    mat.size = 0.055 + hot * 0.012;
  });

  return (
    <points ref={points} geometry={geometry} frustumCulled={false}>
      <pointsMaterial
        map={map ?? undefined}
        size={0.055}
        vertexColors
        transparent
        opacity={0.92}
        depthWrite={false}
        depthTest
        sizeAttenuation
        blending={THREE.AdditiveBlending}
      />
    </points>
  );
}

function PointerBridge({
  pointer,
  onHot,
}: {
  pointer: MutableRefObject<PointerState>;
  onHot: (hot: boolean) => void;
}) {
  const { gl, camera } = useThree();
  const raycaster = useMemo(() => new THREE.Raycaster(), []);
  const ndc = useMemo(() => new THREE.Vector2(), []);
  const hitSphere = useMemo(
    () => new THREE.Sphere(new THREE.Vector3(0, 0, 0), RADIUS * 1.05),
    [],
  );
  const hitPoint = useMemo(() => new THREE.Vector3(), []);
  const closest = useMemo(() => new THREE.Vector3(), []);
  const hotRef = useRef(false);

  useEffect(() => {
    const el = gl.domElement;
    let raf = 0;
    let pendingX = 0;
    let pendingY = 0;
    let dirty = false;

    const setHot = (hot: boolean) => {
      if (hotRef.current === hot) return;
      hotRef.current = hot;
      onHot(hot);
    };

    const apply = (clientX: number, clientY: number) => {
      const rect = el.getBoundingClientRect();
      const w = rect.width || 1;
      const h = rect.height || 1;
      ndc.x = ((clientX - rect.left) / w) * 2 - 1;
      ndc.y = -(((clientY - rect.top) / h) * 2 - 1);
      raycaster.setFromCamera(ndc, camera);
      const ok = raycaster.ray.intersectSphere(hitSphere, hitPoint);
      if (ok) {
        pointer.current.active = true;
        pointer.current.x = hitPoint.x;
        pointer.current.y = hitPoint.y;
        pointer.current.z = hitPoint.z;
        setHot(true);
        return;
      }
      raycaster.ray.closestPointToPoint(hitSphere.center, closest);
      const dist = closest.distanceTo(hitSphere.center);
      if (dist < RADIUS * 1.55) {
        closest.sub(hitSphere.center).setLength(RADIUS * 0.92).add(hitSphere.center);
        pointer.current.active = true;
        pointer.current.x = closest.x;
        pointer.current.y = closest.y;
        pointer.current.z = closest.z;
        setHot(true);
      } else {
        pointer.current.active = false;
        setHot(false);
      }
    };

    const flush = () => {
      raf = 0;
      if (!dirty) return;
      dirty = false;
      apply(pendingX, pendingY);
    };

    const onMove = (e: PointerEvent) => {
      pendingX = e.clientX;
      pendingY = e.clientY;
      dirty = true;
      if (!raf) raf = requestAnimationFrame(flush);
    };

    const onLeave = () => {
      dirty = false;
      if (raf) {
        cancelAnimationFrame(raf);
        raf = 0;
      }
      pointer.current.active = false;
      setHot(false);
    };

    el.addEventListener("pointermove", onMove, { passive: true });
    el.addEventListener("pointerleave", onLeave);
    el.addEventListener("pointerdown", onMove, { passive: true });
    return () => {
      if (raf) cancelAnimationFrame(raf);
      el.removeEventListener("pointermove", onMove);
      el.removeEventListener("pointerleave", onLeave);
      el.removeEventListener("pointerdown", onMove);
    };
  }, [gl, camera, raycaster, ndc, hitSphere, hitPoint, closest, pointer, onHot]);

  return null;
}

export function HeroParticleOrb() {
  const count = useMemo(() => pickCount(), []);
  const pointer = useRef<PointerState>({
    active: false,
    x: 0,
    y: 0,
    z: 0,
  });
  const glowRef = useRef<HTMLDivElement>(null);
  const hostRef = useRef<HTMLDivElement>(null);
  const [inView, setInView] = useState(true);
  const [pageVisible, setPageVisible] = useState(
    typeof document === "undefined" ? true : !document.hidden,
  );
  const dprMax =
    typeof window !== "undefined" && window.devicePixelRatio > 1.5 ? 1.5 : 1.25;

  useEffect(() => {
    const el = hostRef.current;
    if (!el) return;
    const io = new IntersectionObserver(
      ([entry]) => setInView(entry.isIntersecting && entry.intersectionRatio > 0.05),
      { threshold: [0, 0.05, 0.2] },
    );
    io.observe(el);
    const onVis = () => setPageVisible(!document.hidden);
    document.addEventListener("visibilitychange", onVis);
    return () => {
      io.disconnect();
      document.removeEventListener("visibilitychange", onVis);
    };
  }, []);

  const onHot = useCallback((hot: boolean) => {
    glowRef.current?.classList.toggle("is-hot", hot);
  }, []);

  const running = inView && pageVisible;

  return (
    <div className="hero-orb" aria-hidden ref={hostRef}>
      <Canvas
        dpr={[1, dprMax]}
        camera={{ position: [0, 0, 3.85], fov: 40 }}
        gl={{
          antialias: false,
          alpha: true,
          powerPreference: "high-performance",
          stencil: false,
          depth: true,
        }}
        frameloop={running ? "always" : "never"}
        performance={{ min: 0.5 }}
      >
        <ambientLight intensity={0.7} />
        <pointLight position={[2.4, 2, 3]} intensity={1.6} color="#7dd3fc" />
        <ParticleSphere pointer={pointer} count={count} />
        <PointerBridge pointer={pointer} onHot={onHot} />
      </Canvas>
      <div ref={glowRef} className="hero-orb-glow" />
    </div>
  );
}
