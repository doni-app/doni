import preview from "../../../.storybook/preview";
import { Heading } from "./heading";

const meta = preview.meta({
	title: "Componentes/Heading",
	component: Heading,
	args: { children: "O que falta hoje" },
});

export const Secao = meta.story({ name: "Seção" });

export const Niveis = meta.story({
	name: "Níveis",
	render: () => (
		<div className="flex flex-col gap-3">
			<Heading level={1}>Olá, Marina</Heading>
			<Heading level={2}>O que falta hoje</Heading>
			<Heading level={3}>Fralda geriátrica G</Heading>
		</div>
	),
});

export const TamanhoDiferenteDoNivel = meta.story({
	name: "Tamanho diferente do nível",
	args: { level: 2, variant: "h3", children: "Um h2 com cara de h3" },
});
