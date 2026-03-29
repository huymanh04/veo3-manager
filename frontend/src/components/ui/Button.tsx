import React from 'react';
import type { LucideIcon } from 'lucide-react';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'danger' | 'success' | 'purple' | 'outline' | 'ghost';
  size?: 'sm' | 'md';
  icon?: LucideIcon;
}

const variantStyles: Record<string, React.CSSProperties> = {
  primary: { background: 'var(--accent)', color: '#fff', border: 'none' },
  danger: { background: 'var(--red)', color: '#fff', border: 'none' },
  success: { background: 'var(--green)', color: '#fff', border: 'none' },
  purple: { background: 'var(--purple)', color: '#fff', border: 'none' },
  outline: { background: 'transparent', border: '1px solid var(--border)', color: 'var(--text-primary)' },
  ghost: { background: 'transparent', border: 'none', color: 'var(--text-secondary)' },
};

const sizeStyles: Record<string, { padding: string; fontSize: number; borderRadius: number; iconSize: number }> = {
  sm: { padding: '5px 11px', fontSize: 12, borderRadius: 5, iconSize: 13 },
  md: { padding: '7px 16px', fontSize: 13, borderRadius: 6, iconSize: 14 },
};

export const Button: React.FC<ButtonProps> = ({
  variant = 'primary',
  size = 'md',
  icon: Icon,
  children,
  disabled,
  style,
  className,
  ...rest
}) => {
  const v = variantStyles[variant];
  const s = sizeStyles[size];

  return (
    <button
      disabled={disabled}
      className={className}
      style={{
        ...v,
        padding: s.padding,
        fontSize: s.fontSize,
        borderRadius: s.borderRadius,
        display: 'inline-flex',
        alignItems: 'center',
        gap: 5,
        cursor: disabled ? 'not-allowed' : 'pointer',
        opacity: disabled ? 0.4 : 1,
        fontWeight: 500,
        lineHeight: 1,
        transition: 'filter 150ms',
        ...style,
      }}
      onMouseEnter={(e) => {
        if (!disabled) (e.currentTarget as HTMLElement).style.filter = 'brightness(1.15)';
      }}
      onMouseLeave={(e) => {
        (e.currentTarget as HTMLElement).style.filter = 'none';
      }}
      {...rest}
    >
      {Icon && <Icon size={s.iconSize} />}
      {children}
    </button>
  );
};

export default Button;
