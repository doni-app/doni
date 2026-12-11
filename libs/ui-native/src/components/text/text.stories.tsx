import { View } from "react-native-css/components/View";
import preview from "../../../.storybook/preview";
import { Text } from "./text";

const meta = preview.meta({
	title: "Componentes/Text",
	component: Text,
	args: { children: "A entidade busca na sua casa entre 14h e 17h." },
});

export const Corpo = meta.story({});

export const Escala = meta.story({
	render: () => (
		<View className="gap-2">
			<Text variant="d1">1.284</Text>
			<Text variant="d2">R$ 50</Text>
			<Text variant="d3">38 kg</Text>
			<Text variant="b1">A entidade busca na sua casa entre 14h e 17h.</Text>
			<Text variant="b2">CEFAC Marcelândia · 1,2 km</Text>
			<Text variant="b3">Atualizado hoje às 09:12</Text>
			<Text variant="eb">Precisa com urgência</Text>
			<Text variant="mono">DON-7K2Q-41 · R$ 50,00</Text>
		</View>
	),
});
