// Roda com `node --import ./dist/instrumentation.js dist/main.js`: o
// OpenTelemetry precisa carregar antes de tudo (ADR 0031).

import { startService } from "@doni/service-kit-ts/nest";
import { loadVolunteerConfig } from "./config.js";
import { volunteerService } from "./volunteer.module.js";

await startService(volunteerService(loadVolunteerConfig()));
