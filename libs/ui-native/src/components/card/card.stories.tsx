import { View } from "react-native-css/components/View";
import preview from "../../../.storybook/preview";
import { Badge } from "../badge/badge";
import { Heading } from "../heading/heading";
import { Text } from "../text/text";
import { Card } from "./card";

const meta = preview.meta({
	title: "Componentes/Card",
	component: Card,
	parameters: { layout: "padded" },
	render: (args) => (
		<Card {...args} className="max-w-sm">
			<Text variant="eb">Campanha · até 20 dez</Text>
			<Heading level={3}>Adote um idoso</Heading>
			<Text variant="b2">Kit de Natal para 46 idosos</Text>
		</Card>
	),
});

export const Padrao = meta.story({ name: "Padrão" });

export const Rebaixado = meta.story({ args: { tone: "sunk" } });

export const Petroleo = meta.story({ name: "Petróleo", args: { tone: "pet" } });

export const Ipe = meta.story({ name: "Ipê", args: { tone: "ipe" } });

export const Compacto = meta.story({
	args: { padding: "sm" },
	render: (args) => (
		<Card {...args} className="max-w-sm">
			<View className="flex-row items-center justify-between gap-3">
				<View>
					<Heading level={3}>Fralda geriátrica G</Heading>
					<Text variant="b2">CEFAC · faltam 12 de 40</Text>
				</View>
				<Badge tone="ipe">Urgente</Badge>
			</View>
		</Card>
	),
});
