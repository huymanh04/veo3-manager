import React, { forwardRef, useState } from 'react';

const Input = forwardRef<HTMLInputElement, React.InputHTMLAttributes<HTMLInputElement>>(
  ({ style, ...props }, ref) => {
    const [focused, setFocused] = useState(false);

    return (
      <input
        ref={ref}
        {...props}
        onFocus={(e) => { setFocused(true); props.onFocus?.(e); }}
        onBlur={(e) => { setFocused(false); props.onBlur?.(e); }}
        style={{
          width: '100%',
          background: 'var(--bg-card)',
          border: focused ? '1px solid var(--accent)' : '1px solid var(--border)',
          borderRadius: 6,
          padding: '7px 10px',
          fontSize: 13,
          color: 'var(--text-primary)',
          outline: 'none',
          boxShadow: focused ? '0 0 0 3px var(--accent-dim)' : 'none',
          fontStyle: 'normal',
          transition: 'border 150ms, box-shadow 150ms',
          boxSizing: 'border-box',
          ...style,
        }}
      />
    );
  }
);

Input.displayName = 'Input';
export { Input };
export default Input;
