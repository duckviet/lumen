import { defineConfig } from "orval";

export default defineConfig({
  api: {
    input: "../backend/openapi/openapi.yaml",
    output: {
      target: "src/shared/api/generated/api.ts",
      schemas: "src/shared/api/generated/model",
      client: "react-query",
      httpClient: "fetch",
      clean: true,
      formatter: "prettier",
      override: {
        fetch: { includeHttpResponseReturnType: false },
        mutator: { path: "./src/shared/api/api-client.ts", name: "apiClient" },
      },
    },
  },
});
