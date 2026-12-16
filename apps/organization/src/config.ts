import { baseConfig, loadConfig, z } from "@doni/service-kit-ts/config";

/** Variáveis do organization, conferidas na partida (ADR 0080). */
export const organizationConfig = baseConfig.extend({
	DATABASE_URL: z.url(),
	/** O Zitadel: emissor dos tokens e de onde vem o JWKS (ADR 0083). */
	AUTH_ISSUER: z.url(),
	/** O id do projeto no Zitadel. */
	AUTH_AUDIENCE: z.string().min(1),
});

export type OrganizationConfig = z.output<typeof organizationConfig>;

export function loadOrganizationConfig(
	env: Record<string, string | undefined> = process.env,
): OrganizationConfig {
	return loadConfig(organizationConfig, env);
}
