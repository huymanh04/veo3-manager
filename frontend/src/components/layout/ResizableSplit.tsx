import { type ReactNode, useRef } from 'react';
import { useResizable } from '../../hooks/useResizable';

interface ResizableSplitProps {
  left: ReactNode;
  right: ReactNode;
  defaultLeftPercent?: number;
  minLeftPx?: number;
  minRightPx?: number;
}

export default function ResizableSplit({
  left,
  right,
  defaultLeftPercent = 40,
  minLeftPx = 280,
  minRightPx = 320,
}: ResizableSplitProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const { leftWidth, dividerProps, isDragging } = useResizable({
    initialWidth: defaultLeftPercent,
    minLeft: minLeftPx,
    minRight: minRightPx,
    containerRef,
  });

  return (
    <div
      ref={containerRef}
      style={{
        display: 'flex',
        flexDirection: 'row',
        flex: 1,
        overflow: 'hidden',
        height: '100%',
      }}
    >
      {/* Left panel */}
      <div
        style={{
          width: `${leftWidth}%`,
          overflowY: 'auto',
          flexShrink: 0,
        }}
      >
        {left}
      </div>

      {/* Divider */}
      <div
        {...dividerProps}
        style={{
          width: 4,
          cursor: 'col-resize',
          background: isDragging ? 'var(--accent)' : 'transparent',
          transition: 'background 150ms',
          flexShrink: 0,
        }}
        onMouseEnter={(e) => {
          if (!isDragging) e.currentTarget.style.background = 'var(--accent)';
        }}
        onMouseLeave={(e) => {
          if (!isDragging) e.currentTarget.style.background = 'transparent';
        }}
      />

      {/* Right panel */}
      <div
        style={{
          flex: 1,
          minWidth: 0,
          overflow: 'hidden',
          display: 'flex',
          flexDirection: 'column',
        }}
      >
        {right}
      </div>
    </div>
  );
}
