import { test } from "node:test";
import assert from "node:assert/strict";
import { chartPath } from "../src/chart.mjs";
test("constant / one-point / invalid series cannot render NaN", () => {
  assert.equal(chartPath([]), "");
  assert.equal(chartPath([Infinity]), "");
  for (const values of [[100], [100, 100, 100], [-10, 0, 10]]) {
    const path = chartPath(values);
    assert.ok(path.startsWith("M"));
    assert.ok(!/NaN|Infinity/.test(path));
  }
});
test("time advances left to right and higher values move upward", () => {
  assert.equal(chartPath([0, 10], 100, 100, 10), "M10.00,90.00 L90.00,10.00");
});

test("comparison curves use a shared scale and identical starting value", () => {
  const rising = chartPath([100, 110], 100, 100, 10, 90, 110);
  const falling = chartPath([100, 90], 100, 100, 10, 90, 110);
  assert.equal(rising, "M10.00,50.00 L90.00,10.00");
  assert.equal(falling, "M10.00,50.00 L90.00,90.00");
});
