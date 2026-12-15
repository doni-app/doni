import type { UserId } from "@doni/service-kit-ts/ids";

/** O perfil como as telas leem. */
export interface ProfileView {
	userId: string;
	displayName: string;
}

/** Leitura dos perfis, sem passar pelo agregado (ADR 0047). */
export interface ProfileReader {
	get(userId: UserId): Promise<ProfileView | undefined>;
}
