import { baseConfig, loadConfig, z } from "@doni/service-kit-ts/config";

/** Variáveis do volunteer, conferidas na partida (ADR 0080). */
export const volunteerConfig = baseConfig.extend({
	DATABASE_URL: z.url(),
	/** O Zitadel: emissor dos tokens e de onde vem o JWKS (ADR 0083). */
	AUTH_ISSUER: z.url(),
	/** O id do projeto no Zitadel. */
	AUTH_AUDIENCE: z.string().min(1),
});

export type VolunteerConfig = z.output<typeof volunteerConfig>;

export function loadVolunteerConfig(
	env: Record<string, string | undefined> = process.env,
): VolunteerConfig {
	return loadConfig(volunteerConfig, env);
}
