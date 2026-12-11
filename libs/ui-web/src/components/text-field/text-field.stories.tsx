import { expect } from "storybook/test";
import preview from "../../../.storybook/preview";
import { TextField } from "./text-field";

const meta = preview.meta({
	title: "Componentes/TextField",
	component: TextField,
	args: { label: "Celular", defaultValue: "(66) 99999-0000", inputMode: "tel" },
	parameters: { layout: "padded" },
});

export const Padrao = meta.story({ name: "Padrão" });

export const ComAjuda = meta.story({
	name: "Com ajuda",
	args: {
		label: "Valor do Pix",
		defaultValue: "R$ 50,00",
		mono: true,
		description: "O recibo sai com este valor.",
	},
});

export const ComErro = meta.story({
	name: "Com erro",
	args: {
		label: "CNPJ da entidade",
		defaultValue: "12.345.678/0001-0",
		mono: true,
		error: "Falta 1 dígito. O CNPJ tem 14 números.",
	},
	play: async ({ canvas }) => {
		// O leitor de tela precisa achar o campo pelo rótulo e saber que ele está com erro.
		const input = canvas.getByLabelText("CNPJ da entidade");
		await expect(input).toHaveAttribute("aria-invalid", "true");
		await expect(input).toHaveAccessibleDescription(/Falta 1 dígito/);
	},
});
