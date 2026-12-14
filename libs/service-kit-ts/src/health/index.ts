/**
 * Health check por HTTP, na porta do serviço (ADR 0079).
 *
 * - `GET /livez`: o processo está de pé. Não confere nada de fora; se o
 *   banco cair, reiniciar o pod não resolve.
 * - `GET /readyz`: roda as verificações (banco, Kafka). Se alguma falhar,
 *   responde 503 e o Kubernetes para de mandar tráfego.
 *
 * ```ts
 * const health = new Health();
 * health.addCheck("postgres", postgresCheck(pool));
 * registerHealthRoutes(fastify, health);
 * ```
 */

export type Check = () => Promise<void>;

export type CheckStatus = "ok" | "fail";

export interface Readiness {
	status: CheckStatus;
	checks: Record<string, CheckStatus>;
}

export class HealthCheckTimeoutError extends Error {
	constructor(name: string, ms: number) {
		super(`health check ${name} timed out after ${ms} ms`);
		this.name = "HealthCheckTimeoutError";
	}
}

export interface HealthOptions {
	/** Tempo máximo de cada verificação. Padrão: 2 s. */
	timeoutMs?: number;
	/** Recebe a falha de cada verificação, para o log. */
	onCheckFailed?: (name: string, error: unknown) => void;
}

export class Health {
	private readonly checks = new Map<string, Check>();
	private readonly timeoutMs: number;
	private readonly onCheckFailed?: (name: string, error: unknown) => void;

	constructor(options: HealthOptions = {}) {
		this.timeoutMs = options.timeoutMs ?? 2000;
		this.onCheckFailed = options.onCheckFailed;
	}

	addCheck(name: string, check: Check): this {
		this.checks.set(name, check);
		return this;
	}

	async ready(): Promise<Readiness> {
		const entries = await Promise.all(
			[...this.checks].map(async ([name, check]) => {
				try {
					await withTimeout(check(), this.timeoutMs, name);
					return [name, "ok"] as const;
				} catch (error) {
					this.onCheckFailed?.(name, error);
					return [name, "fail"] as const;
				}
			}),
		);
		const checks = Object.fromEntries(entries);
		const status = entries.every(([, s]) => s === "ok") ? "ok" : "fail";
		return { status, checks };
	}
}

async function withTimeout(work: Promise<void>, ms: number, name: string) {
	let timer: NodeJS.Timeout | undefined;
	const timeout = new Promise<never>((_, reject) => {
		timer = setTimeout(() => reject(new HealthCheckTimeoutError(name, ms)), ms);
	});
	try {
		await Promise.race([work, timeout]);
	} finally {
		clearTimeout(timer);
	}
}

/** Verificação do Postgres: um `select 1` no pool do `pg`. */
export function postgresCheck(pool: {
	query(sql: string): Promise<unknown>;
}): Check {
	return async () => {
		await pool.query("select 1");
	};
}

/** O mínimo do Fastify de que as rotas precisam (o kit não depende dele). */
export interface HealthServer {
	get(
		path: string,
		handler: (
			request: unknown,
			reply: { code(status: number): { send(body: unknown): unknown } },
		) => unknown,
	): unknown;
}

export function registerHealthRoutes(
	server: HealthServer,
	health: Health,
): void {
	server.get("/livez", (_request, reply) =>
		reply.code(200).send({ status: "ok" }),
	);
	server.get("/readyz", async (_request, reply) => {
		const readiness = await health.ready();
		return reply.code(readiness.status === "ok" ? 200 : 503).send(readiness);
	});
}
