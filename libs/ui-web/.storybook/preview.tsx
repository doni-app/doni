import addonA11y from "@storybook/addon-a11y";
import addonDocs from "@storybook/addon-docs";
import { definePreview } from "@storybook/react-vite";
import "../src/fonts";
import "./preview.css";

export default definePreview({
	addons: [addonDocs(), addonA11y()],
	parameters: {
		layout: "centered",
		// Violação de acessibilidade reprova o teste.
		a11y: { test: "error" },
	},
	// Barra de cima do Storybook: troca o tema e liga o modo simples.
	globalTypes: {
		theme: {
			description: "Tema",
			toolbar: {
				title: "Tema",
				icon: "mirror",
				items: [
					{ value: "light", title: "Claro" },
					{ value: "dark", title: "Escuro" },
				],
				dynamicTitle: true,
			},
		},
		simple: {
			description: "Modo simples",
			toolbar: {
				title: "Modo simples",
				icon: "accessibility",
				items: [
					{ value: "off", title: "Modo normal" },
					{ value: "on", title: "Modo simples" },
				],
				dynamicTitle: true,
			},
		},
	},
	initialGlobals: { theme: "light", simple: "off" },
	decorators: [
		(Story, { globals }) => {
			const root = document.documentElement;
			root.classList.toggle("dark", globals.theme === "dark");
			root.classList.toggle("simple", globals.simple === "on");
			return <Story />;
		},
	],
});
