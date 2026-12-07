/**
 * Builds a size×size height field (0..1) from a transparent picture's alpha
 * channel: thick in the middle of the body, thin at the outline. Pure function.
 */
export function depthFromAlpha({ data, width, height }, size = 96) {
  let field = new Float32Array(size * size);
  for (let y = 0; y < size; y += 1) {
    for (let x = 0; x < size; x += 1) {
      const sx = Math.floor((x / size) * width);
      const sy = Math.floor((y / size) * height);
      field[y * size + x] = data[(sy * width + sx) * 4 + 3] > 127 ? 1 : 0;
    }
  }
  const radius = Math.round(size / 14);
  const blur = (source, dx, dy) => {
    const out = new Float32Array(source.length);
    for (let y = 0; y < size; y += 1) {
      for (let x = 0; x < size; x += 1) {
        let sum = 0;
        for (let k = -radius; k <= radius; k += 1) {
          const nx = x + k * dx;
          const ny = y + k * dy;
          if (nx >= 0 && nx < size && ny >= 0 && ny < size) sum += source[ny * size + nx];
        }
        out[y * size + x] = sum / (radius * 2 + 1);
      }
    }
    return out;
  };
  for (let pass = 0; pass < 3; pass += 1) field = blur(blur(field, 1, 0), 0, 1);
  return field;
}
