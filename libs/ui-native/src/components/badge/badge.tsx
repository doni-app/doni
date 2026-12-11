import { cva, type VariantProps } from "class-variance-authority";
import type { LucideIcon } from "lucide-react-native";
import type { ViewProps } from "react-native";
import { Text } from "react-native-css/components/Text";
import { View } from "react-native-css/components/View";
import { cn } from "../../lib/cn";
import { Icon } from "../icon/icon";

export const badgeVariants = cva(
	"min-h-6 flex-row items-center gap-1 self-start rounded-pill px-2.25 py-0.5",
	{
		variants: {
			tone: {
				neutral: "bg-sunk",
				ok: "bg-ok-soft",
				warn: "bg-warn-soft",
				bad: "bg-bad-soft",
				info: "bg-info-soft",
				pet: "bg-pet",
				ipe: "bg-ipe",
			},
		},
		defaultVariants: { tone: "neutral" },
	},
);

type Tone = NonNullable<VariantProps<typeof badgeVariants>["tone"]>;

const INK: Record<Tone, string> = {
	neutral: "text-tx2",
	ok: "text-ok",
	warn: "text-warn",
	bad: "text-bad",
	info: "text-info",
	pet: "text-pet-ink",
	ipe: "text-ipe-ink",
};

export type BadgeProps = ViewProps &
	VariantProps<typeof badgeVariants> & {
		children: string;
		/** Ícone antes do texto. Status (ok, warn, bad, info) nunca depende só da cor. */
		icon?: LucideIcon;
		className?: string;
	};

/** Selo de status: Entregue, Em rota, Aguardando, Recusada, Urgente, Rascunho. */
export function Badge({
	tone,
	icon,
	children,
	className,
	...props
}: BadgeProps) {
	const t = tone ?? "neutral";
	return (
		<View className={cn(badgeVariants({ tone: t }), className)} {...props}>
			{icon ? <Icon icon={icon} size={16} className={INK[t]} /> : null}
			<Text className={cn("font-body text-badge", INK[t])}>{children}</Text>
		</View>
	);
}
