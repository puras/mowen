import { useEffect, useState } from "react";
import { useStore, Workspace } from "../store";
import type { TreeNode } from "../mygo";

interface Item {
  label: string;
  hint: string;
  run: () => void;
}

export default function Palette() {
  const open = useStore((s) => s.palette);
  const setPalette = useStore((s) => s.setPalette);
  const collection = useStore((s) => s.collection);
  const collections = useStore((s) => s.collections);
  const selectCollection = useStore((s) => s.selectCollection);
  const newRequest = useStore((s) => s.newRequest);
  const runCollection = useStore((s) => s.runCollection);
  const selectRequest = useStore((s) => s.selectRequest);
  const [query, setQuery] = useState("");
  const [index, setIndex] = useState(0);
  const [nodes, setNodes] = useState<TreeNode[]>([]);

  useEffect(() => {
    if (!open) {
      setQuery("");
      setIndex(0);
    }
  }, [open]);

  useEffect(() => {
    let alive = true;
    void (async () => {
      const found = query ? await Workspace.search(collection, query) : [];
      if (alive) setNodes(found);
    })();
    return () => {
      alive = false;
    };
  }, [query, collection]);

  const items: Item[] = [
    ...nodes.map((n) => ({
      label: n.name,
      hint: `${n.method ?? ""} ${n.path}`,
      run: () => void selectRequest(n.path),
    })),
    { label: "新建请求", hint: "⌘N", run: () => void newRequest() },
    { label: "运行集合", hint: "⌘⇧R", run: () => void runCollection() },
    ...collections.map((c) => ({
      label: `切换集合：${c}`,
      hint: c === collection ? "当前" : "",
      run: () => void selectCollection(c),
    })),
  ];

  if (!open) return null;

  return (
    <div
      className="fixed inset-0 bg-black/50 z-40 flex items-start justify-center pt-40"
      onClick={() => setPalette(false)}
    >
      <div
        className="panel w-[520px] max-h-[60vh] overflow-hidden flex flex-col shadow-2xl fade-in"
        onClick={(e) => e.stopPropagation()}
      >
        <input
          autoFocus
          className="border-0 border-b border-line rounded-none text-sm"
          placeholder="跳转请求或执行命令…"
          value={query}
          onChange={(e) => {
            setQuery(e.target.value);
            setIndex(0);
          }}
          onKeyDown={(e) => {
            if (e.key === "Escape") setPalette(false);
            if (e.key === "ArrowDown") setIndex((i) => Math.min(i + 1, items.length - 1));
            if (e.key === "ArrowUp") setIndex((i) => Math.max(i - 1, 0));
            if (e.key === "Enter") {
              const item = items[index];
              if (item) {
                item.run();
                setPalette(false);
              }
            }
          }}
        />
        <div className="overflow-auto">
          {items.length === 0 ? (
            <div className="text-xs text-muted p-4">没有结果</div>
          ) : (
            items.map((item, i) => (
              <div
                key={`${item.label}-${i}`}
                className={`px-3 py-2 text-sm flex items-center gap-3 ${
                  i === index ? "bg-raised text-mint" : ""
                }`}
                onMouseEnter={() => setIndex(i)}
                onClick={() => {
                  item.run();
                  setPalette(false);
                }}
              >
                <span className="grow truncate">{item.label}</span>
                <span className="text-xs text-muted">{item.hint}</span>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
