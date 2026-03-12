import { defineConfig } from "orval";

export default defineConfig({
  tripPlanner: {
    input: "../../docs/api/openapi.yaml",
    output: {
      mode: "tags-split",
      target: "src/api/generated",
      client: "react-query",
      httpClient: "axios",
      override: {
        mutator: {
          path: "src/lib/axios.ts",
          name: "default",
        },
      },
    },
  },
});
