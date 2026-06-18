import { useState } from 'react';
import { useCreateTag, useDeleteTag, useTags, useUpdateTag } from '../hooks/useTags';

export function TagsPage() {
  const { data: tags = [], isLoading } = useTags();
  const createTag = useCreateTag();
  const updateTag = useUpdateTag();
  const deleteTag = useDeleteTag();

  const [name, setName] = useState('');
  const [color, setColor] = useState('#6366f1');
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editName, setEditName] = useState('');
  const [editColor, setEditColor] = useState('');

  const handleCreate = (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;
    createTag.mutate({ name: name.trim(), color }, {
      onSuccess: () => { setName(''); setColor('#6366f1'); },
    });
  };

  const startEdit = (id: string, tagName: string, tagColor: string) => {
    setEditingId(id);
    setEditName(tagName);
    setEditColor(tagColor);
  };

  const saveEdit = (id: string) => {
    updateTag.mutate({ id, data: { name: editName, color: editColor } }, {
      onSuccess: () => setEditingId(null),
    });
  };

  return (
    <div>
      <h1 className="text-2xl font-semibold mb-6">Tags</h1>

      <form onSubmit={handleCreate} className="flex flex-wrap gap-3 mb-8 p-4 bg-slate-900 border border-slate-800 rounded-lg">
        <input
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="Tag name"
          className="px-3 py-2 bg-slate-950 border border-slate-700 rounded-lg text-sm"
        />
        <input
          type="color"
          value={color}
          onChange={(e) => setColor(e.target.value)}
          className="w-10 h-10 rounded cursor-pointer"
        />
        <button
          type="submit"
          disabled={createTag.isPending}
          className="px-4 py-2 bg-indigo-600 hover:bg-indigo-500 rounded-lg text-sm"
        >
          Add tag
        </button>
      </form>

      {isLoading ? (
        <div className="space-y-2">
          {[1, 2, 3].map((i) => (
            <div key={i} className="h-12 bg-slate-900 rounded animate-pulse" />
          ))}
        </div>
      ) : tags.length === 0 ? (
        <p className="text-slate-500 text-center py-12">No tags yet</p>
      ) : (
        <div className="space-y-2">
          {tags.map((tag) => (
            <div
              key={tag.id}
              className="flex items-center gap-3 p-3 bg-slate-900 border border-slate-800 rounded-lg"
            >
              {editingId === tag.id ? (
                <>
                  <input
                    value={editName}
                    onChange={(e) => setEditName(e.target.value)}
                    className="flex-1 px-2 py-1 bg-slate-950 border border-slate-700 rounded text-sm"
                  />
                  <input
                    type="color"
                    value={editColor}
                    onChange={(e) => setEditColor(e.target.value)}
                    className="w-8 h-8 rounded cursor-pointer"
                  />
                  <button onClick={() => saveEdit(tag.id)} className="text-sm text-indigo-400">Save</button>
                  <button onClick={() => setEditingId(null)} className="text-sm text-slate-500">Cancel</button>
                </>
              ) : (
                <>
                  <span
                    className="w-4 h-4 rounded-full shrink-0"
                    style={{ backgroundColor: tag.color }}
                  />
                  <span className="flex-1 font-medium">{tag.name}</span>
                  <span className="text-sm text-slate-500">{tag.count ?? 0} tasks</span>
                  <button
                    onClick={() => startEdit(tag.id, tag.name, tag.color)}
                    className="text-sm text-slate-400 hover:text-white"
                  >
                    Edit
                  </button>
                  <button
                    onClick={() => {
                      if (confirm(`Delete tag "${tag.name}"?`)) deleteTag.mutate(tag.id);
                    }}
                    className="text-sm text-red-400 hover:text-red-300"
                  >
                    Delete
                  </button>
                </>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
