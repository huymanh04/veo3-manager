import { useState, useCallback, useEffect, useRef, type RefObject } from 'react';

interface UseResizableOptions {
  initialWidth: number;
  minLeft: number;
  minRight: number;
  containerRef: RefObject<HTMLElement | null>;
}

interface UseResizableReturn {
  leftWidth: number;
  dividerProps: {
    onMouseDown: (e: React.MouseEvent) => void;
  };
  isDragging: boolean;
}

export function useResizable({
  initialWidth,
  minLeft,
  minRight,
  containerRef,
}: UseResizableOptions): UseResizableReturn {
  const [leftWidth, setLeftWidth] = useState(initialWidth);
  const [isDragging, setIsDragging] = useState(false);
  const draggingRef = useRef(false);

  const onMouseDown = useCallback(
    (e: React.MouseEvent) => {
      e.preventDefault();
      setIsDragging(true);
      draggingRef.current = true;
    },
    []
  );

  useEffect(() => {
    const onMouseMove = (e: MouseEvent) => {
      if (!draggingRef.current) return;
      const container = containerRef.current;
      if (!container) return;

      const rect = container.getBoundingClientRect();
      const totalWidth = rect.width;
      const offsetX = e.clientX - rect.left;

      const minLeftPct = (minLeft / totalWidth) * 100;
      const maxLeftPct = ((totalWidth - minRight) / totalWidth) * 100;

      const pct = Math.min(Math.max((offsetX / totalWidth) * 100, minLeftPct), maxLeftPct);
      setLeftWidth(pct);
    };

    const onMouseUp = () => {
      if (draggingRef.current) {
        draggingRef.current = false;
        setIsDragging(false);
      }
    };

    document.addEventListener('mousemove', onMouseMove);
    document.addEventListener('mouseup', onMouseUp);
    return () => {
      document.removeEventListener('mousemove', onMouseMove);
      document.removeEventListener('mouseup', onMouseUp);
    };
  }, [containerRef, minLeft, minRight]);

  return {
    leftWidth,
    dividerProps: { onMouseDown },
    isDragging,
  };
}
