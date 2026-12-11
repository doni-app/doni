// Regras da mensagem de commit: Conventional Commits, com escopo = projeto do Nx.
// Exemplos: `feat(web): add donation form`, `chore(deps): update nx`, `chore: configure biome`.

const {
	default: {
		utils: { getProjects },
	},
} = await import("@commitlint/config-nx-scopes");

// Escopos que não são projetos do Nx.
const extraScopes = ["deps", "ci", "docs", "release"];

export default {
	extends: ["@commitlint/config-conventional"],
	rules: {
		"scope-enum": async (ctx?: { cwd?: string }) => [
			2,
			"always",
			[...(await getProjects(ctx)), ...extraScopes],
		],
	},
};
