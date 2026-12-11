import { mergeProps } from "@base-ui/react/merge-props";
import { useRender } from "@base-ui/react/use-render";
import { cva, type VariantProps } from "class-variance-authority";
import type { LucideIcon } from "lucide-react";
import { cn } from "../../lib/cn";
import { Icon } from "../icon/icon";

export const badgeVariants = cva(
	"inline-flex min-h-6 w-fit shrink-0 items-center gap-1 rounded-pill px-2.25 py-0.5 text-badge whitespace-nowrap",
	{
		variants: {
			tone: {
				neutral: "bg-sunk text-tx2",
				ok: "bg-ok-soft text-ok",
				warn: "bg-warn-soft text-warn",
				bad: "bg-bad-soft text-bad",
				info: "bg-info-soft text-info",
				pet: "bg-pet text-pet-ink",
				ipe: "bg-ipe text-ipe-ink",
			},
		},
		defaultVariants: { tone: "neutral" },
	},
);

export type BadgeProps = useRender.ComponentProps<"span"> &
	VariantProps<typeof badgeVariants> & {
		/** Ícone antes do texto. Status (ok, warn, bad, info) nunca depende só da cor. */
		icon?: LucideIcon;
	};

/** Selo de status: Entregue, Em rota, Aguardando, Recusada, Urgente, Rascunho. */
export function Badge({
	tone,
	icon,
	className,
	children,
	render,
	...props
}: BadgeProps) {
	const t = tone ?? "neutral";
	return useRender({
		defaultTagName: "span",
		render,
		props: mergeProps<"span">(
			{
				className: cn(badgeVariants({ tone: t }), className),
				children: (
					<>
						{icon ? <Icon icon={icon} size={16} /> : null}
						{children}
					</>
				),
			},
			props,
		),
		state: { slot: "badge", tone: t },
	});
}
