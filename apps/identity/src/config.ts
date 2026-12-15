import { baseConfig, loadConfig, z } from "@doni/service-kit-ts/config";

/** Variáveis do identity, conferidas na partida (ADR 0080). */
export const identityConfig = baseConfig.extend({
	DATABASE_URL: z.url(),
	/** O Zitadel: emissor dos tokens e de onde vem o JWKS (ADR 0083). */
	AUTH_ISSUER: z.url(),
	/** O id do projeto no Zitadel. */
	AUTH_AUDIENCE: z.string().min(1),
});

export type IdentityConfig = z.output<typeof identityConfig>;

export function loadIdentityConfig(
	env: Record<string, string | undefined> = process.env,
): IdentityConfig {
	return loadConfig(identityConfig, env);
}
