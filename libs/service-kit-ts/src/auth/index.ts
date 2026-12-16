/**
 * Validação do JWT do Zitadel dentro do serviço (ADR 0083).
 *
 * O Envoy já valida na borda, mas sem mTLS qualquer pod do cluster
 * consegue chamar o serviço. Por isso o serviço confere de novo, com a
 * chave pública (JWKS) do Zitadel em cache.
 *
 * ```ts
 * const auth = authInterceptor({
 *   issuer: config.AUTH_ISSUER,           // http://auth.doni.localhost no ambiente local
 *   audience: config.AUTH_AUDIENCE,       // id do projeto no Zitadel
 *   publicProcedures: ["/grpc.health.v1.Health/Check"],
 * });
 *
 * // no handler:
 * const user = currentUser(context); // { id: "2930…", claims }
 * ```
 */

import {
	Code,
	ConnectError,
	createContextKey,
	type HandlerContext,
	type Interceptor,
} from "@connectrpc/connect";
import {
	createRemoteJWKSet,
	errors,
	type JWTPayload,
	type JWTVerifyGetKey,
	jwtVerify,
} from "jose";
import { UserId } from "../ids/index.js";

export interface AuthenticatedUser {
	/** O `sub` do token: o id do usuário no Zitadel (ADR 0095). */
	id: UserId;
	claims: JWTPayload;
}

const userKey = createContextKey<AuthenticatedUser | undefined>(undefined, {
	description: "authenticated user",
});

export interface AuthOptions {
	issuer: string;
	audience: string;
	/** Padrão: `${issuer}/oauth/v2/keys`, o JWKS do Zitadel. */
	jwksUrl?: string;
	/** Só para testes: chaves locais em vez do JWKS remoto. */
	keys?: JWTVerifyGetKey;
	/** Procedimentos que aceitam pedido sem token (`/pacote.Servico/Metodo`). */
	publicProcedures?: string[];
}

export function authInterceptor(options: AuthOptions): Interceptor {
	const keys =
		options.keys ??
		createRemoteJWKSet(
			new URL(options.jwksUrl ?? `${options.issuer}/oauth/v2/keys`),
		);
	const publicProcedures = new Set(options.publicProcedures);

	return (next) => async (req) => {
		const procedure = `/${req.service.typeName}/${req.method.name}`;
		const token = bearerToken(req.header.get("authorization"));

		if (!token) {
			if (publicProcedures.has(procedure)) return next(req);
			throw new ConnectError("missing token", Code.Unauthenticated);
		}

		const user = await verify(token, keys, options);
		req.contextValues.set(userKey, user);
		return next(req);
	};
}

async function verify(
	token: string,
	keys: JWTVerifyGetKey,
	options: AuthOptions,
): Promise<AuthenticatedUser> {
	try {
		const { payload } = await jwtVerify(token, keys, {
			issuer: options.issuer,
			audience: options.audience,
			algorithms: ["RS256", "ES256", "EdDSA"],
		});
		if (!payload.sub)
			throw new ConnectError("token without subject", Code.Unauthenticated);
		if (!UserId.isValid(payload.sub))
			throw new ConnectError(
				"token subject is not a user id",
				Code.Unauthenticated,
			);
		return { id: UserId.from(payload.sub), claims: payload };
	} catch (error) {
		if (error instanceof ConnectError) throw error;
		if (
			error instanceof errors.JOSEError &&
			!(error instanceof errors.JWKSTimeout) &&
			!(error instanceof errors.JWKSInvalid)
		) {
			// Token inválido, vencido, de outro emissor: a culpa é de quem chamou.
			throw new ConnectError("invalid token", Code.Unauthenticated);
		}
		// Zitadel fora do ar ou outro erro nosso: não é culpa de quem chamou.
		throw new ConnectError(
			"could not verify token",
			Code.Unavailable,
			undefined,
			undefined,
			error,
		);
	}
}

function bearerToken(header: string | null): string | undefined {
	const match = header?.match(/^Bearer\s+(\S+)$/i);
	return match?.[1];
}

/** O usuário do pedido, ou `undefined` num procedimento público sem token. */
export function maybeCurrentUser(
	context: HandlerContext,
): AuthenticatedUser | undefined {
	return context.values.get(userKey);
}

/** O usuário do pedido. Lança `unauthenticated` se não houver. */
export function currentUser(context: HandlerContext): AuthenticatedUser {
	const user = maybeCurrentUser(context);
	if (!user) throw new ConnectError("missing token", Code.Unauthenticated);
	return user;
}
