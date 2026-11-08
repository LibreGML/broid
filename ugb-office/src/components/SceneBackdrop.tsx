import { Canvas, useFrame } from "@react-three/fiber";
import { Stars } from "@react-three/drei";
import { useEffect, useMemo, useRef, useState } from "react";
import * as THREE from "three";
import "./SceneBackdrop.css";

function Orbits() {
  const group = useRef<THREE.Group>(null);
  const ring = useRef<THREE.Mesh>(null);

  useFrame((_, dt) => {
    const g = group.current;
    if (g) g.rotation.y += dt * 0.08;
    const r = ring.current;
    if (r) {
      r.rotation.z += dt * 0.12;
      r.rotation.x += dt * 0.04;
    }
  });

  const dust = useMemo(() => {
    const n = 28;
    const pos = new Float32Array(n * 3);
    for (let i = 0; i < n; i += 1) {
      const s = (i + 1) * 12.9898;
      const rx = ((Math.sin(s) * 43758.5453) % 1 + 1) % 1;
      const ry = ((Math.sin(s * 1.7) * 23421.631) % 1 + 1) % 1;
      const rz = ((Math.sin(s * 2.3) * 19234.112) % 1 + 1) % 1;
      pos[i * 3] = (rx - 0.5) * 10;
      pos[i * 3 + 1] = (ry - 0.5) * 6;
      pos[i * 3 + 2] = (rz - 0.5) * 8;
    }
    const geom = new THREE.BufferGeometry();
    geom.setAttribute("position", new THREE.BufferAttribute(pos, 3));
    return geom;
  }, []);

  return (
    <group ref={group}>
      <mesh position={[-1.6, 0.4, -1]}>
        <icosahedronGeometry args={[1.1, 0]} />
        <meshStandardMaterial
          color="#d4af7a"
          metalness={0.85}
          roughness={0.22}
          emissive="#8a6a3c"
          emissiveIntensity={0.25}
          wireframe
        />
      </mesh>
      <mesh position={[2.1, -0.3, -0.4]} ref={ring}>
        <torusGeometry args={[1.35, 0.035, 10, 48]} />
        <meshStandardMaterial
          color="#5eead4"
          metalness={0.7}
          roughness={0.15}
          emissive="#0f766e"
          emissiveIntensity={0.35}
        />
      </mesh>
      <mesh position={[0.2, -1.2, -2]}>
        <sphereGeometry args={[0.55, 12, 12]} />
        <meshStandardMaterial
          color="#1a1612"
          metalness={0.9}
          roughness={0.18}
          emissive="#d4af7a"
          emissiveIntensity={0.12}
        />
      </mesh>
      <points geometry={dust}>
        <pointsMaterial
          color="#f0d9a8"
          size={0.045}
          transparent
          opacity={0.5}
          depthWrite={false}
          sizeAttenuation
        />
      </points>
    </group>
  );
}

export function SceneBackdrop() {
  const mobile =
    typeof window !== "undefined" && window.matchMedia("(max-width: 640px)").matches;
  const starCount = mobile ? 180 : 320;
  const dprMax = mobile ? 1 : 1.25;
  const [pageVisible, setPageVisible] = useState(
    typeof document === "undefined" ? true : !document.hidden,
  );
  const [scrolledAway, setScrolledAway] = useState(false);

  useEffect(() => {
    const onVis = () => setPageVisible(!document.hidden);
    document.addEventListener("visibilitychange", onVis);

    let ticking = false;
    const onScroll = () => {
      if (ticking) return;
      ticking = true;
      requestAnimationFrame(() => {
        ticking = false;
        // Pause heavy backdrop once user leaves the top fold
        setScrolledAway(window.scrollY > window.innerHeight * 1.15);
      });
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    onScroll();
    return () => {
      document.removeEventListener("visibilitychange", onVis);
      window.removeEventListener("scroll", onScroll);
    };
  }, []);

  const running = pageVisible && !scrolledAway;

  return (
    <div className="scene-backdrop" aria-hidden>
      <Canvas
        dpr={[1, dprMax]}
        camera={{ position: [0, 0, 6.2], fov: 42 }}
        gl={{
          antialias: false,
          alpha: true,
          powerPreference: "high-performance",
          stencil: false,
        }}
        frameloop={running ? "always" : "never"}
        performance={{ min: 0.35 }}
      >
        <ambientLight intensity={0.35} />
        <directionalLight position={[4, 3, 2]} intensity={1.0} color="#f0d9a8" />
        <pointLight position={[-3, -2, 2]} intensity={0.55} color="#5eead4" />
        <Stars
          radius={40}
          depth={24}
          count={starCount}
          factor={2}
          saturation={0}
          fade
          speed={0.18}
        />
        <Orbits />
      </Canvas>
      <div className="scene-veil" />
    </div>
  );
}
