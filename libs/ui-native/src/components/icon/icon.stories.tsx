import { Clock, Heart, House, Package, Truck } from "lucide-react-native";
import { View } from "react-native-css/components/View";
import preview from "../../../.storybook/preview";
import { Icon } from "./icon";

const meta = preview.meta({
	title: "Componentes/Icon",
	component: Icon,
	args: { icon: Heart, className: "text-tx" },
});

export const Padrao = meta.story({ name: "Padrão" });

export const Tamanhos = meta.story({
	render: () => (
		<View className="flex-row items-end gap-4">
			<Icon icon={Package} size={16} className="text-tx" />
			<Icon icon={Package} size={20} className="text-tx" />
			<Icon icon={Package} size={24} className="text-tx" />
			<Icon icon={Package} size={28} className="text-tx" />
			<Icon icon={Package} size={32} className="text-tx" />
		</View>
	),
});

export const Cores = meta.story({
	render: () => (
		<View className="flex-row gap-4">
			<Icon icon={House} className="text-pet" />
			<Icon icon={Truck} className="text-info" />
			<Icon icon={Clock} className="text-warn" />
		</View>
	),
});

export const ComNome = meta.story({
	name: "Com nome (sem texto ao lado)",
	args: { label: "Favorita" },
});
