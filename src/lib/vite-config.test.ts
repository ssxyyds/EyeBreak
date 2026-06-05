import { describe, expect, it } from "vitest";
import config from "../../vite.config";

describe("vite config", () => {
  it("uses relative built asset paths for Tauri app resources", () => {
    expect(config.base).toBe("./");
  });

  it("builds only the main Tauri window entry", () => {
    expect(config.build?.rollupOptions?.input).toEqual({
      main: "index.html",
    });
  });
});
