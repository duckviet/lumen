import { defineCloudflareConfig } from "@opennextjs/cloudflare";

// No ISR/"use cache" in the app (every page is client-rendered behind a session check), so no R2 cache.
export default defineCloudflareConfig({});
