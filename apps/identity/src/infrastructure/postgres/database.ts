import { drizzle, type NodePgDatabase } from "drizzle-orm/node-postgres";
import { Pool } from "pg";

export type Database = NodePgDatabase;

/** O pool do `pg` (instrumentado pelo OTel) e o Drizzle por cima dele. */
export function connect(url: string): { pool: Pool; db: Database } {
	const pool = new Pool({ connectionString: url });
	return { pool, db: drizzle({ client: pool }) };
}
