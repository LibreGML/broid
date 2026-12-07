/** 探测 WebGL 是否可用：不可用时不加载 3D 粒子，改用 CSS 降级背景（#62.4）。 */
export function hasWebGL(): boolean {
  if (typeof window === "undefined") return false;
  try {
    const canvas = document.createElement("canvas");
    const gl =
      canvas.getContext("webgl2") ??
      canvas.getContext("webgl") ??
      canvas.getContext("experimental-webgl");
    return gl != null;
  } catch {
    // 某些隐私模式/驱动会直接抛异常，也按不可用处理。
    return false;
  }
}
