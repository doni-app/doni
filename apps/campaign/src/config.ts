import { baseConfig, loadConfig, z } from "@doni/service-kit-ts/config";

/** Variáveis do campaign, conferidas na partida (ADR 0080). */
export const campaignConfig = baseConfig.extend({
	DATABASE_URL: z.url(),
	/** O Zitadel: emissor dos tokens e de onde vem o JWKS (ADR 0083). */
	AUTH_ISSUER: z.url(),
	/** O id do projeto no Zitadel. */
	AUTH_AUDIENCE: z.string().min(1),
});

export type CampaignConfig = z.output<typeof campaignConfig>;

export function loadCampaignConfig(
	env: Record<string, string | undefined> = process.env,
): CampaignConfig {
	return loadConfig(campaignConfig, env);
}
