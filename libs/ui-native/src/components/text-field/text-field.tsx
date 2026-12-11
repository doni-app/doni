import { CircleAlert } from "lucide-react-native";
import { useId } from "react";
import type { TextInputProps } from "react-native";
import { Text } from "react-native-css/components/Text";
import { TextInput } from "react-native-css/components/TextInput";
import { View } from "react-native-css/components/View";
import { cn } from "../../lib/cn";
import { Icon } from "../icon/icon";

export type TextFieldProps = Omit<TextInputProps, "className"> & {
	/** Rótulo sempre visível. Placeholder não substitui rótulo. */
	label: string;
	/** Ajuda abaixo do campo. Some quando há erro. */
	description?: string;
	/** Mensagem de erro. Diga o que falta, não só que está errado. */
	error?: string;
	/** Fonte mono, para valores, CNPJ e códigos. */
	mono?: boolean;
	className?: string;
};

/**
 * Campo de texto com rótulo, ajuda e erro. O leitor de tela lê o rótulo
 * e, depois, a ajuda ou o erro.
 */
export function TextField({
	label,
	description,
	error,
	mono,
	className,
	...props
}: TextFieldProps) {
	const labelId = useId();
	const invalid = Boolean(error);
	const hint = invalid ? error : description;
	return (
		<View className={cn("w-full gap-1.5", className)}>
			<Text nativeID={labelId} className="font-body text-label text-tx2">
				{label}
			</Text>
			<TextInput
				aria-labelledby={labelId}
				accessibilityLabel={label}
				accessibilityHint={hint}
				aria-invalid={invalid || undefined}
				className={cn(
					"h-field w-full rounded-field border-[1.5px] border-line2 bg-card px-4 text-b1 text-tx",
					"focus:border-pet",
					invalid && "border-bad",
					mono ? "font-mono" : "font-body",
				)}
				{...props}
			/>
			{description && !invalid ? (
				<Text className="font-body text-b3 text-tx3">{description}</Text>
			) : null}
			{invalid ? (
				<View className="flex-row items-center gap-1.5">
					<Icon icon={CircleAlert} size={16} className="text-bad" />
					<Text className="font-body text-hint text-bad">{error}</Text>
				</View>
			) : null}
		</View>
	);
}
