import React, { forwardRef, useState } from 'react';

const Textarea = forwardRef<HTMLTextAreaElement, React.TextareaHTMLAttributes<HTMLTextAreaElement>>(
  ({ style, ...props }, ref) => {
    const [focused, setFocused] = useState(false);

    return (
      <textarea
        ref={ref}
        {...props}
        onFocus={(e) => { setFocused(true); props.onFocus?.(e); }}
        onBlur={(e) => { setFocused(false); props.onBlur?.(e); }}
        style={{
          width: '100%',
          minHeight: 180,
          resize: 'vertical',
          lineHeight: 1.7,
          background: 'var(--bg-card)',
          border: focused ? '1px solid var(--accent)' : '1px solid var(--border)',
          borderRadius: 6,
          padding: '7px 10px',
          fontSize: 13,
          color: 'var(--text-primary)',
          outline: 'none',
          boxShadow: focused ? '0 0 0 3px var(--accent-dim)' : 'none',
          transition: 'border 150ms, box-shadow 150ms',
          boxSizing: 'border-box',
          fontFamily: 'inherit',
          ...style,
        }}
      />
    );
  }
);

Textarea.displayName = 'Textarea';
export { Textarea };
export default Textarea;
