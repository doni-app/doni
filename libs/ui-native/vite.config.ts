/// <reference types="vitest/config" />
import path from "node:path";
import { storybookTest } from "@storybook/addon-vitest/vitest-plugin";
import tailwindcss from "@tailwindcss/vite";
import { playwright } from "@vitest/browser-playwright";
import { defineConfig } from "vite";

// O Storybook (framework react-native-web-vite) já põe o React e troca react-native por
// react-native-web. Aqui só entra o Tailwind. O bloco `test` é do Vitest: cada história
// vira um teste no Chromium, com a checagem de acessibilidade.
export default defineConfig({
	plugins: [tailwindcss()],
	test: {
		projects: [
			{
				extends: true,
				plugins: [
					storybookTest({
						configDir: path.join(import.meta.dirname, ".storybook"),
					}),
				],
				test: {
					name: "storybook",
					browser: {
						enabled: true,
						headless: true,
						provider: playwright(),
						instances: [{ browser: "chromium" }],
					},
				},
			},
		],
	},
});
