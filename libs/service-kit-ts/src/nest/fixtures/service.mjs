// Um serviço mínimo para o teste do desligamento: um GetMe que demora 1 s.
// Roda o código compilado, como em produção. Cada linha do stdout que começa
// com "@" é um aviso para o teste.
import { setTimeout as sleep } from "node:timers/promises";
import { IdentityService } from "@doni/contracts/identity/v1";
import { createLocalJWKSet, exportJWK, generateKeyPair, SignJWT } from "jose";
import { startService } from "../../../dist/nest/index.js";

const issuer = "https://auth.doni.test";
const audience = "doni-project";
const { privateKey, publicKey } = await generateKeyPair("RS256");
const keys = createLocalJWKSet({
	keys: [{ ...(await exportJWK(publicKey)), kid: "k1", alg: "RS256" }],
});
const token = await new SignJWT({})
	.setProtectedHeader({ alg: "RS256", kid: "k1" })
	.setIssuer(issuer)
	.setAudience(audience)
	.setSubject("293087340529958913")
	.setExpirationTime("5m")
	.sign(privateKey);

const POOL = Symbol("pool");
let poolOpen = true;

const app = await startService({
	service: "shutdown-test",
	config: { PORT: 0, LOG_LEVEL: "info" },
	host: "127.0.0.1",
	auth: { issuer, audience, keys },
	module: {
		providers: [
			{
				provide: POOL,
				useValue: {
					onApplicationShutdown() {
						poolOpen = false;
					},
				},
			},
		],
	},
	routes: (router) =>
		router.service(IdentityService, {
			async getMe() {
				console.log("@started");
				await sleep(1000);
				// O banco só pode fechar depois do último pedido.
				return {
					profile: { userId: "1", displayName: poolOpen ? "ok" : "sem banco" },
				};
			},
		}),
});
console.log(`@ready ${app.getHttpServer().address().port} ${token}`);
