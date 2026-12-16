// Roda com `node --import ./dist/instrumentation.js dist/main.js`: o
// OpenTelemetry precisa carregar antes de tudo (ADR 0031).

import { startService } from "@doni/service-kit-ts/nest";
import { campaignService } from "./campaign.module.js";
import { loadCampaignConfig } from "./config.js";

await startService(campaignService(loadCampaignConfig()));
