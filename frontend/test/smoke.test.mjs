import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";

test("PWA manifest and embeddable widget exist", () => {
  const manifest = JSON.parse(fs.readFileSync("public/manifest.webmanifest", "utf8"));
  assert.equal(manifest.display, "standalone");
  const widget = fs.readFileSync("public/widgets/vaidya-widget.js", "utf8");
  assert.match(widget, /VaidyaWidget/);
});
