import { useTags } from '../hooks/useTags';
import type { Tag } from '../types';

interface TagPickerProps {
  selected: string[];
  onChange: (ids: string[]) => void;
}

export function TagPicker({ selected, onChange }: TagPickerProps) {
  const { data: tags = [] } = useTags();

  const toggle = (id: string) => {
    if (selected.includes(id)) {
      onChange(selected.filter((s) => s !== id));
    } else {
      onChange([...selected, id]);
    }
  };

  if (tags.length === 0) {
    return <p className="text-xs text-slate-500">No tags yet. Create tags on the Tags page.</p>;
  }

  return (
    <div className="flex flex-wrap gap-2">
      {tags.map((tag) => (
        <TagChip
          key={tag.id}
          tag={tag}
          active={selected.includes(tag.id)}
          onClick={() => toggle(tag.id)}
        />
      ))}
    </div>
  );
}

export function TagChip({
  tag,
  active,
  onClick,
}: {
  tag: Tag;
  active?: boolean;
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={`inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium border transition-colors ${
        active
          ? 'border-transparent text-white'
          : 'border-slate-600 text-slate-400 hover:border-slate-500'
      }`}
      style={active ? { backgroundColor: tag.color } : { borderColor: tag.color + '66' }}
    >
      {tag.name}
    </button>
  );
}

export function TagList({ tags }: { tags: Tag[] }) {
  if (!tags.length) return null;
  return (
    <div className="flex flex-wrap gap-1">
      {tags.map((tag) => (
        <span
          key={tag.id}
          className="inline-flex px-2 py-0.5 rounded-full text-xs text-white"
          style={{ backgroundColor: tag.color }}
        >
          {tag.name}
        </span>
      ))}
    </div>
  );
}
