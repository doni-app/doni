import { BadgeCheck, Check, Clock, Truck, X } from "lucide-react";
import preview from "../../../.storybook/preview";
import { Badge } from "./badge";

const meta = preview.meta({
	title: "Componentes/Badge",
	component: Badge,
	args: { children: "Rascunho" },
});

export const Neutro = meta.story({});

export const Status = meta.story({
	render: () => (
		<div className="flex flex-wrap gap-2">
			<Badge tone="pet" icon={BadgeCheck}>
				Verificada
			</Badge>
			<Badge tone="ok" icon={Check}>
				Entregue
			</Badge>
			<Badge tone="info" icon={Truck}>
				Em rota
			</Badge>
			<Badge tone="warn" icon={Clock}>
				Aguardando
			</Badge>
			<Badge tone="bad" icon={X}>
				Recusada
			</Badge>
			<Badge tone="ipe">Urgente</Badge>
			<Badge>Rascunho</Badge>
		</div>
	),
});
