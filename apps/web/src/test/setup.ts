import { cleanup } from "@testing-library/react";
import { afterEach } from "vitest";

// jsdom does no layout, so it leaves out a few DOM methods the app calls.
// The chat log scrolls to its end, and Radix Select captures the pointer.
const noop = () => {};
if (!Element.prototype.scrollIntoView) {
  Element.prototype.scrollIntoView = noop;
}
if (!Element.prototype.hasPointerCapture) {
  Element.prototype.hasPointerCapture = () => false;
}
if (!Element.prototype.setPointerCapture) {
  Element.prototype.setPointerCapture = noop;
}
if (!Element.prototype.releasePointerCapture) {
  Element.prototype.releasePointerCapture = noop;
}

afterEach(() => {
  cleanup();
  sessionStorage.clear();
  localStorage.clear();
});
