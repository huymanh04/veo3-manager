import React, { useState } from 'react';
import { GripVertical } from 'lucide-react';
import {
  DndContext,
  closestCenter,
  PointerSensor,
  useSensor,
  useSensors,
  type DragEndEvent,
} from '@dnd-kit/core';
import {
  SortableContext,
  verticalListSortingStrategy,
  useSortable,
} from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { Checkbox } from '../ui/Checkbox';

interface PromptItem {
  id: string;
  text: string;
  selected: boolean;
}

interface PromptListProps {
  items: PromptItem[];
  onToggle: (id: string) => void;
  onReorder: (from: number, to: number) => void;
  onRemove: (id: string) => void;
  onEdit: (id: string, text: string) => void;
}

const SortableItem: React.FC<{
  item: PromptItem;
  index: number;
  onToggle: (id: string) => void;
  onEdit: (id: string, text: string) => void;
}> = ({ item, index, onToggle, onEdit }) => {
  const { attributes, listeners, setNodeRef, transform, transition } = useSortable({ id: item.id });
  const [editing, setEditing] = useState(false);
  const [hovered, setHovered] = useState(false);

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
    padding: '8px 12px',
    borderBottom: '1px solid var(--border-subtle)',
    display: 'flex',
    alignItems: 'center',
    gap: 8,
    background: item.selected ? 'var(--bg-selected)' : hovered ? 'var(--bg-hover)' : 'transparent',
  };

  return (
    <div
      ref={setNodeRef}
      style={style}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
    >
      <Checkbox checked={item.selected} onChange={() => onToggle(item.id)} />
      <span style={{ fontFamily: 'monospace', fontSize: 11, color: 'var(--text-muted)', minWidth: 20 }}>
        {index + 1}
      </span>
      {editing ? (
        <input
          autoFocus
          defaultValue={item.text}
          onBlur={(e) => { onEdit(item.id, e.target.value); setEditing(false); }}
          onKeyDown={(e) => {
            if (e.key === 'Enter') { onEdit(item.id, (e.target as HTMLInputElement).value); setEditing(false); }
            if (e.key === 'Escape') setEditing(false);
          }}
          style={{
            flex: 1,
            background: 'var(--bg-card)',
            border: '1px solid var(--accent)',
            borderRadius: 4,
            padding: '2px 6px',
            fontSize: 13,
            color: 'var(--text-primary)',
            outline: 'none',
          }}
        />
      ) : (
        <span
          onDoubleClick={() => setEditing(true)}
          style={{ flex: 1, fontSize: 13, color: 'var(--text-primary)', cursor: 'text' }}
        >
          {item.text}
        </span>
      )}
      <div
        {...attributes}
        {...listeners}
        style={{
          cursor: 'grab',
          color: 'var(--text-muted)',
          opacity: hovered ? 1 : 0,
          transition: 'opacity 150ms',
          display: 'flex',
        }}
      >
        <GripVertical size={14} />
      </div>
    </div>
  );
};

export const PromptList: React.FC<PromptListProps> = ({ items, onToggle, onReorder, onRemove, onEdit }) => {
  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 5 } }));

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;
    if (over && active.id !== over.id) {
      const fromIdx = items.findIndex((i) => i.id === active.id);
      const toIdx = items.findIndex((i) => i.id === over.id);
      if (fromIdx !== -1 && toIdx !== -1) onReorder(fromIdx, toIdx);
    }
  };

  return (
    <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
      <SortableContext items={items.map((i) => i.id)} strategy={verticalListSortingStrategy}>
        {items.map((item, idx) => (
          <SortableItem key={item.id} item={item} index={idx} onToggle={onToggle} onEdit={onEdit} />
        ))}
      </SortableContext>
    </DndContext>
  );
};

export default PromptList;
