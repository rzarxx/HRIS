import { Loader2 } from "lucide-react";
import type { ButtonHTMLAttributes } from "react";

type Variant = "primary" | "secondary" | "danger" | "ghost" | "success";
type Size = "sm" | "md";

const variants: Record<Variant, string> = {
  primary:
    "bg-gradient-to-b from-emerald-500 to-primary-600 text-white shadow-[0_1px_2px_rgb(21_128_61/0.3),0_6px_14px_-6px_rgb(21_128_61/0.55)] hover:from-emerald-600 hover:to-primary-700 active:scale-[0.98] disabled:from-primary-600/60 disabled:to-primary-600/60 disabled:shadow-none",
  secondary:
    "border border-slate-200 bg-white text-slate-700 shadow-[0_1px_2px_rgb(15_23_42/0.06)] hover:border-slate-300 hover:bg-slate-50 active:scale-[0.98] active:bg-slate-100 disabled:opacity-60",
  success: "border border-primary-600 bg-primary-50 text-primary-700",
  danger: "bg-gradient-to-b from-red-500 to-red-600 text-white shadow-[0_6px_14px_-6px_rgb(220_38_38/0.55)] hover:to-red-700 active:scale-[0.98] disabled:opacity-60",
  ghost: "text-slate-600 hover:bg-slate-100 active:bg-slate-200",
};
const sizes: Record<Size, string> = {
  sm: "h-8 px-3 text-xs gap-1.5",
  md: "h-10 px-4 text-sm gap-2",
};

export function Button({
  variant = "primary",
  size = "md",
  loading,
  className = "",
  children,
  disabled,
  type = "button",
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant; size?: Size; loading?: boolean }) {
  return (
    <button
      type={type}
      disabled={disabled || loading}
      className={`inline-flex items-center justify-center rounded-lg font-medium whitespace-nowrap transition-all duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-600 disabled:cursor-not-allowed ${variants[variant]} ${sizes[size]} ${className}`}
      {...props}
    >
      {loading && <Loader2 className="size-4 animate-spin" aria-hidden />}
      {children}
    </button>
  );
}

export function IconButton({
  label,
  className = "",
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { label: string }) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      className={`inline-flex size-8 items-center justify-center rounded-md text-slate-500 transition-colors hover:bg-slate-100 hover:text-slate-800 active:bg-slate-200 focus-visible:outline-2 focus-visible:outline-primary-600 disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent disabled:hover:text-slate-500 ${className}`}
      {...props}
    />
  );
}
