'use client';

import { Float } from '@react-three/drei';
import { Canvas, useFrame } from '@react-three/fiber';
import { useEffect, useMemo, useRef } from 'react';
import * as THREE from 'three';

const CAT_SIZE = 3.6;
const DEPTH = 0.55;

/** The picture mapped on a plane that bulges according to its silhouette. */
function Cat({ cutout, tapRef }) {
  const group = useRef(null);

  const texture = useMemo(() => {
    const map = new THREE.CanvasTexture(cutout.canvas);
    map.colorSpace = THREE.SRGBColorSpace;
    map.anisotropy = 4;
    return map;
  }, [cutout]);

  const geometry = useMemo(() => {
    const size = Math.round(Math.sqrt(cutout.depth.length));
    const plane = new THREE.PlaneGeometry(CAT_SIZE, CAT_SIZE, size - 1, size - 1);
    const position = plane.attributes.position;
    for (let i = 0; i < position.count; i += 1) {
      position.setZ(i, Math.sqrt(cutout.depth[i]) * DEPTH);
    }
    plane.computeVertexNormals();
    return plane;
  }, [cutout]);

  useEffect(() => () => texture.dispose(), [texture]);
  useEffect(() => () => geometry.dispose(), [geometry]);

  useFrame(() => {
    // Damped squash-and-stretch after a tap.
    const t = (performance.now() - tapRef.current) / 1000;
    const wave = t < 1.2 ? Math.sin(t * 16) * Math.exp(-t * 4.5) : 0;
    group.current.scale.set(1 - wave * 0.1, 1 + wave * 0.14, 1);
    group.current.position.y = Math.max(0, wave) * 0.12;
  });

  return (
    <group ref={group}>
      <mesh geometry={geometry} position={[0, 0, -DEPTH / 2]}>
        {/* Mostly self-lit so the artwork keeps its colours; lights add the mood tint. */}
        <meshStandardMaterial
          map={texture}
          color="#8c8c8c"
          emissive="#ffffff"
          emissiveMap={texture}
          emissiveIntensity={0.74}
          roughness={0.85}
          transparent
          alphaTest={0.08}
        />
      </mesh>
    </group>
  );
}

function shapeOf(kind) {
  const shape = new THREE.Shape();
  if (kind === 'heart') {
    shape.moveTo(0, -0.9);
    shape.bezierCurveTo(-1.5, 0.1, -0.9, 1.2, 0, 0.45);
    shape.bezierCurveTo(0.9, 1.2, 1.5, 0.1, 0, -0.9);
  } else if (kind === 'star') {
    for (let i = 0; i < 10; i += 1) {
      const radius = i % 2 ? 0.45 : 1;
      const angle = (i * Math.PI) / 5 + Math.PI / 2;
      shape[i ? 'lineTo' : 'moveTo'](Math.cos(angle) * radius, Math.sin(angle) * radius);
    }
  } else {
    // crescent moon
    shape.absarc(0, 0, 1, Math.PI * 0.35, Math.PI * 1.65, false);
    shape.quadraticCurveTo(-0.7, 0, Math.cos(Math.PI * 0.35), Math.sin(Math.PI * 0.35));
  }
  return shape;
}

const PARTICLES = [
  ['heart', [-1.75, 1.05, 0.2], 0.17, '#ff8a80'],
  ['star', [1.7, 1.25, -0.3], 0.16, '#ffd54f'],
  ['moon', [-1.55, -0.25, -0.6], 0.2, '#b39ddb'],
  ['heart', [1.8, -0.15, 0.3], 0.12, '#f48fb1'],
  ['star', [-0.95, 1.65, -0.8], 0.1, '#ffd54f'],
  ['moon', [1.25, 0.55, -1], 0.13, '#9fa8da'],
  ['star', [1.55, -1.15, 0.1], 0.09, '#f8bbd0'],
];

function Particles({ calm }) {
  const shapes = useMemo(() => ({ heart: shapeOf('heart'), star: shapeOf('star'), moon: shapeOf('moon') }), []);

  return PARTICLES.map(([kind, position, scale, color], index) => (
    <Float
      key={position.join()}
      speed={calm ? 0 : 1.4 + (index % 3) * 0.5}
      rotationIntensity={1.2}
      floatIntensity={1.4}
    >
      <mesh position={position} scale={scale}>
        <shapeGeometry args={[shapes[kind]]} />
        <meshStandardMaterial color={color} emissive={color} emissiveIntensity={0.45} side={THREE.DoubleSide} />
      </mesh>
    </Float>
  ));
}

/** Tilts the whole stage toward the pointer or finger. */
function Rig({ pointerRef, children }) {
  const group = useRef(null);
  useFrame((_, delta) => {
    const { x, y } = pointerRef.current;
    const rotation = group.current.rotation;
    rotation.y = THREE.MathUtils.damp(rotation.y, x * 0.42, 5, delta);
    rotation.x = THREE.MathUtils.damp(rotation.x, y * 0.22, 5, delta);
  });
  return <group ref={group}>{children}</group>;
}

function Shadow() {
  const texture = useMemo(() => {
    const canvas = document.createElement('canvas');
    canvas.width = canvas.height = 128;
    const ctx = canvas.getContext('2d');
    const gradient = ctx.createRadialGradient(64, 64, 4, 64, 64, 64);
    gradient.addColorStop(0, 'rgba(120, 80, 70, 0.32)');
    gradient.addColorStop(1, 'rgba(120, 80, 70, 0)');
    ctx.fillStyle = gradient;
    ctx.fillRect(0, 0, 128, 128);
    return new THREE.CanvasTexture(canvas);
  }, []);
  useEffect(() => () => texture.dispose(), [texture]);

  return (
    <mesh position={[0, -1.35, -0.45]} scale={[2.8, 0.55, 1]}>
      <planeGeometry />
      <meshBasicMaterial map={texture} transparent depthWrite={false} />
    </mesh>
  );
}

export default function MascotScene({ cutout, mood, pointerRef, tapRef, calm, onContextLost }) {
  return (
    <Canvas
      flat
      dpr={[1, 2]}
      camera={{ position: [0, 0, 6], fov: 36 }}
      gl={{ alpha: true, antialias: true }}
      style={{ touchAction: 'pan-y' }}
      onCreated={({ gl }) => gl.domElement.addEventListener('webglcontextlost', onContextLost, { once: true })}
    >
      <ambientLight color={mood.ambient} intensity={1.1} />
      <pointLight position={[2.4, 1.6, 2.2]} color={mood.light} intensity={9} />
      <pointLight position={[-2.6, -0.6, 1.8]} color={mood.light} intensity={3.5} />
      {/* Sits a little low to leave room for the speech bubble. */}
      <group position={[0, -0.28, 0]}>
        <Shadow />
        <Rig pointerRef={pointerRef}>
          <Float speed={calm ? 0 : 2} rotationIntensity={0.12} floatIntensity={0.45} floatingRange={[-0.09, 0.09]}>
            <Cat cutout={cutout} tapRef={tapRef} />
          </Float>
          <Particles calm={calm} />
        </Rig>
      </group>
    </Canvas>
  );
}
