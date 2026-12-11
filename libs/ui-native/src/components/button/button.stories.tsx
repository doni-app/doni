import { Heart, Plus, Trash2 } from "lucide-react-native";
import { View } from "react-native-css/components/View";
import preview from "../../../.storybook/preview";
import { Button } from "./button";

const meta = preview.meta({
	title: "Componentes/Button",
	component: Button,
	args: { children: "Secundário" },
});

export const Contorno = meta.story({});

export const Principal = meta.story({
	args: { variant: "primary", children: "Doar agora" },
});

export const Doar = meta.story({
	args: { variant: "donate", icon: Heart, children: "Doar" },
});

export const Fantasma = meta.story({
	args: { variant: "ghost", children: "Ver recibo" },
});

export const Perigo = meta.story({
	args: { variant: "danger", icon: Trash2, children: "Cancelar doação" },
});

export const Tamanhos = meta.story({
	render: () => (
		<View className="flex-row items-center gap-3">
			<Button variant="primary" size="sm" icon={Plus}>
				Adicionar
			</Button>
			<Button size="sm">Pequeno</Button>
			<Button size="xs">Mini</Button>
			<Button variant="primary" size="xs">
				Doar
			</Button>
		</View>
	),
});

export const Indisponivel = meta.story({
	name: "Indisponível",
	args: {
		variant: "primary",
		size: "sm",
		disabled: true,
		children: "Indisponível",
	},
});

export const LarguraTotal = meta.story({
	name: "Largura total",
	args: { variant: "primary", fullWidth: true, children: "Confirmar horário" },
	parameters: { layout: "padded" },
});
