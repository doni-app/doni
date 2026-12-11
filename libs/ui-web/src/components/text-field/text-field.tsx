import { Field } from "@base-ui/react/field";
import { Input } from "@base-ui/react/input";
import { CircleAlert } from "lucide-react";
import { cn } from "../../lib/cn";
import { Icon } from "../icon/icon";

export type TextFieldProps = Omit<Input.Props, "className"> & {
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
 * Campo de texto com rótulo, ajuda e erro. O Base UI liga o rótulo e as mensagens
 * ao campo (for, aria-describedby, aria-invalid), então o leitor de tela lê tudo junto.
 */
export function TextField({
	label,
	description,
	error,
	mono,
	className,
	...props
}: TextFieldProps) {
	const invalid = Boolean(error);
	return (
		<Field.Root
			data-slot="text-field"
			invalid={invalid}
			className={cn("flex w-full flex-col gap-1.5", className)}
		>
			<Field.Label className="text-label text-tx2">{label}</Field.Label>
			<Input
				className={cn(
					"h-field w-full min-w-0 rounded-field border-[1.5px] border-line2 bg-card px-4 text-b1 text-tx outline-none",
					"transition-[border-color,box-shadow] duration-(--duration-fast) ease-standard",
					"placeholder:text-tx3 focus:border-pet focus:ring-4 focus:ring-pet-soft",
					"data-invalid:border-bad data-disabled:opacity-40",
					mono ? "font-mono tabular-nums" : "font-body",
				)}
				{...props}
			/>
			{description && !invalid ? (
				<Field.Description className="text-b3 text-tx3">
					{description}
				</Field.Description>
			) : null}
			<Field.Error
				match={invalid}
				className="flex items-center gap-1.5 text-hint text-bad"
			>
				<Icon icon={CircleAlert} size={16} />
				{error}
			</Field.Error>
		</Field.Root>
	);
}
