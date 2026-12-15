// Roda com `node --import ./dist/instrumentation.js dist/main.js`: o
// OpenTelemetry precisa carregar antes de tudo (ADR 0031).

import { startService } from "@doni/service-kit-ts/nest";
import { loadIdentityConfig } from "./config.js";
import { identityService } from "./identity.module.js";

await startService(identityService(loadIdentityConfig()));
