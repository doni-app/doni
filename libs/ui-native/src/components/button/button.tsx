import { cva, type VariantProps } from "class-variance-authority";
import type { LucideIcon } from "lucide-react-native";
import type { PressableProps } from "react-native";
import { Pressable } from "react-native-css/components/Pressable";
import { Text } from "react-native-css/components/Text";
import { cn } from "../../lib/cn";
import { Icon } from "../icon/icon";

export const buttonVariants = cva(
	"flex-row items-center justify-center gap-2 rounded-pill border-[1.5px]",
	{
		variants: {
			variant: {
				/** A ação da tela. Uma só por tela. */
				primary: "border-pet bg-pet active:bg-pet2",
				/** Doar, e só doar. */
				donate: "border-ipe bg-ipe",
				/** O resto. */
				outline: "border-line2 bg-card",
				ghost: "border-transparent bg-transparent",
				danger: "border-transparent bg-bad-soft",
			},
			size: {
				md: "h-control px-5.5",
				sm: "h-control-sm px-4",
				xs: "h-control-xs border px-3",
			},
			fullWidth: {
				true: "w-full",
				false: "",
			},
		},
		defaultVariants: { variant: "outline", size: "md", fullWidth: false },
	},
);

type Variant = NonNullable<VariantProps<typeof buttonVariants>["variant"]>;
type Size = NonNullable<VariantProps<typeof buttonVariants>["size"]>;

const INK: Record<Variant, string> = {
	primary: "text-pet-ink",
	donate: "text-ipe-ink",
	outline: "text-tx",
	ghost: "text-pet",
	danger: "text-bad",
};
const LABEL: Record<Size, string> = {
	md: "text-control",
	sm: "text-control-sm",
	xs: "text-control-xs",
};
const ICON_SIZE: Record<Size, 16 | 20 | 24> = { md: 24, sm: 20, xs: 16 };
/** Área de toque extra para o botão chegar a 44 px (40 → 44, 32 → 44). */
const HIT_SLOP: Record<Size, number> = { md: 0, sm: 2, xs: 6 };

export type ButtonProps = Omit<PressableProps, "children"> &
	VariantProps<typeof buttonVariants> & {
		/** O texto do botão. */
		children: string;
		/** Ícone antes do texto. */
		icon?: LucideIcon;
		className?: string;
	};

/**
 * Botão em pílula. Petróleo é a ação da tela (uma só), ipê é doar (e só doar),
 * contorno para o resto.
 */
export function Button({
	variant,
	size,
	fullWidth,
	icon,
	children,
	disabled,
	className,
	...props
}: ButtonProps) {
	const v = variant ?? "outline";
	const s = size ?? "md";
	return (
		<Pressable
			role="button"
			disabled={disabled}
			aria-disabled={disabled ?? undefined}
			hitSlop={HIT_SLOP[s]}
			className={cn(
				buttonVariants({ variant: v, size: s, fullWidth }),
				disabled && "opacity-40",
				className,
			)}
			{...props}
		>
			{icon ? (
				<Icon icon={icon} size={ICON_SIZE[s]} className={INK[v]} />
			) : null}
			<Text className={cn("font-body", LABEL[s], INK[v])}>{children}</Text>
		</Pressable>
	);
}
