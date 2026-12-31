// Return finite SVG coordinates even for constant or empty series.
export function chartPath(
  values,
  width = 900,
  height = 240,
  padding = 12,
  domainMin,
  domainMax,
) {
  if (!values.length || values.some((v) => !Number.isFinite(v))) return "";
  const min = domainMin ?? Math.min(...values),
    max = domainMax ?? Math.max(...values),
    span = max - min || 1;
  return values
    .map(
      (v, i) =>
        `${i ? "L" : "M"}${(padding + (i / Math.max(1, values.length - 1)) * (width - padding * 2)).toFixed(2)},${(height - padding - ((v - min) / span) * (height - padding * 2)).toFixed(2)}`,
    )
    .join(" ");
}
