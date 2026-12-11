import { View } from "react-native-css/components/View";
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
		<View className="gap-3">
			<Heading level={1}>Olá, Marina</Heading>
			<Heading level={2}>O que falta hoje</Heading>
			<Heading level={3}>Fralda geriátrica G</Heading>
		</View>
	),
});
