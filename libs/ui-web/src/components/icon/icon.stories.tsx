import { Clock, Heart, House, Package, Truck } from "lucide-react";
import preview from "../../../.storybook/preview";
import { Icon } from "./icon";

const meta = preview.meta({
	title: "Componentes/Icon",
	component: Icon,
	args: { icon: Heart },
});

export const Padrao = meta.story({ name: "Padrão" });

export const Tamanhos = meta.story({
	render: () => (
		<div className="flex items-end gap-4 text-tx">
			<Icon icon={Package} size={16} />
			<Icon icon={Package} size={20} />
			<Icon icon={Package} size={24} />
			<Icon icon={Package} size={28} />
			<Icon icon={Package} size={32} />
		</div>
	),
});

export const HerdaACor = meta.story({
	name: "Herda a cor do texto",
	render: () => (
		<div className="flex gap-4">
			<span className="text-pet">
				<Icon icon={House} />
			</span>
			<span className="text-info">
				<Icon icon={Truck} />
			</span>
			<span className="text-warn">
				<Icon icon={Clock} />
			</span>
		</div>
	),
});

export const ComNome = meta.story({
	name: "Com nome (sem texto ao lado)",
	args: { icon: Heart, label: "Favorita" },
});
