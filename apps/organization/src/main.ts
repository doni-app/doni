// Roda com `node --import ./dist/instrumentation.js dist/main.js`: o
// OpenTelemetry precisa carregar antes de tudo (ADR 0031).

import { startService } from "@doni/service-kit-ts/nest";
import { loadOrganizationConfig } from "./config.js";
import { organizationService } from "./organization.module.js";

await startService(organizationService(loadOrganizationConfig()));
