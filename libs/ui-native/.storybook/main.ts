import { defineMain } from "@storybook/react-native-web-vite/node";

// As histórias rodam no navegador, com react-native-web. No celular de verdade,
// o Storybook entra depois, no app (marco M1).
export default defineMain({
	framework: "@storybook/react-native-web-vite",
	stories: ["../src/**/*.stories.tsx"],
	addons: [
		"@storybook/addon-docs",
		"@storybook/addon-a11y",
		"@storybook/addon-vitest",
	],
	core: { disableTelemetry: true },
});
