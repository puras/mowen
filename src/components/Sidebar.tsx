import { useEffect, useState } from "react";
import type { MouseEvent as ReactMouseEvent } from "react";
import { errorText } from "../errors";
import { useStore, Workspace, Environments } from "../store";
import type { TreeNode } from "../mygo";

type Tab = "collections" | "history" | "envs";

export default function Sidebar() {
  const [tab, setTab] = useState<Tab>("collections");
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<TreeNode[] | null>(null);
  const [menu, setMenu] = useState<{ x: number; y: number; node: TreeNode } | null>(null);

  const tree = useStore((s) => s.tree);
  const collection = useStore((s) => s.collection);
  const path = useStore((s) => s.path);
  const selectRequest = useStore((s) => s.selectRequest);
  const refreshTree = useStore((s) => s.refreshTree);
  const newRequest = useStore((s) => s.newRequest);
  const notify = useStore((s) => s.notify);
  const history = useStore((s) => s.history);
  const refreshHistory = useStore((s) => s.refreshHistory);
  const envs = useStore((s) => s.envs);
  const env = useStore((s) => s.env);

  useEffect(() => {
    if (tab === "history") void refreshHistory();
  }, [tab, refreshHistory]);

  useEffect(() => {
    if (!query) {
      setResults(null);
      return;
    }
    let alive = true;
    void (async () => {
      const found = await Workspace.search(collection, query);
      if (alive) setResults(found);
    })();
    return () => {
      alive = false;
    };
  }, [query, collection]);

  return (
    <aside className="w-72 shrink-0 border-r border-line bg-panel flex flex-col min-h-0">
      <div className="flex items-center gap-1 px-2 pt-2">
        {(["collections", "history", "envs"] as Tab[]).map((t) => (
          <button
            key={t}
            className={`tab ${tab === t ? "tab-active" : ""}`}
            onClick={() => setTab(t)}
          >
            {t === "collections" ? "集合" : t === "history" ? "历史" : "环境"}
          </button>
        ))}
      </div>

      {menu ? (
        <ContextMenu
          menu={menu}
          onClose={() => setMenu(null)}
        />
      ) : null}

      {tab === "collections" ? (
        <>
          <div className="flex items-center gap-1 px-2 py-2">
            <input
              className="grow"
              placeholder="搜索请求…"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
            <button
              className="btn btn-ghost"
              title="新建请求"
              onClick={() => void newRequest()}
            >
              +
            </button>
          </div>
          <div className="flex-1 overflow-auto px-1 pb-3">
            {results ? (
              results.length === 0 ? (
                <Empty text="没有匹配的请求" />
              ) : (
                results.map((n) => (
                  <div
                    key={n.path}
                    className={`tree-node ${path === n.path ? "tree-node-active" : ""}`}
                    onClick={() => void selectRequest(n.path)}
                  >
                    <span className={`method m-${n.method ?? "GET"}`}>{n.method}</span>
                    <span className="grow truncate">{n.name}</span>
                  </div>
                ))
              )
            ) : tree.length === 0 ? (
              <Empty text="这个集合还是空的" />
            ) : (
              <Tree
                nodes={tree}
                level={0}
                onContextMenu={(e, node) => {
                  e.preventDefault();
                  setMenu({ x: e.clientX, y: e.clientY, node });
                }}
              />
            )}
          </div>
        </>
      ) : null}

      {tab === "history" ? (
        <div className="flex-1 overflow-auto px-2 pb-3">
          {history.length === 0 ? (
            <Empty text="还没有请求记录" />
          ) : (
            history.map((item, index) => (
              <div
                key={`${item.time}-${index}`}
                className="tree-node"
                onClick={() => {
                  useStore.setState({ request: item.request, path: "", dirty: true });
                  notify("已回填历史请求");
                }}
              >
                <span className={`method m-${item.method}`}>{item.method}</span>
                <span className="grow truncate text-xs">{item.url}</span>
                <span className={item.ok ? "text-mint" : "text-danger"}>{item.status}</span>
              </div>
            ))
          )}
        </div>
      ) : null}

      {tab === "envs" ? <EnvironmentsPanel /> : null}

      {tab === "collections" ? (
        <div className="px-2 py-2 border-t border-line text-[11px] text-muted">
          {env ? `环境：${env}` : "没有选择环境"}
        </div>
      ) : null}
    </aside>
  );
}

function Empty({ text }: { text: string }) {
  return <div className="text-xs text-muted px-2 py-6 text-center">{text}</div>;
}

function Tree({
  nodes,
  level,
  onContextMenu,
}: {
  nodes: TreeNode[];
  level: number;
  onContextMenu?: (e: ReactMouseEvent, node: TreeNode) => void;
}) {
  const [open, setOpen] = useState<Record<string, boolean>>({});
  const path = useStore((s) => s.path);
  const collection = useStore((s) => s.collection);
  const selectRequest = useStore((s) => s.selectRequest);
  const refreshTree = useStore((s) => s.refreshTree);
  const notify = useStore((s) => s.notify);
  const newRequest = useStore((s) => s.newRequest);
  const [renaming, setRenaming] = useState<string | null>(null);
  const [dragOver, setDragOver] = useState<string | null>(null);

  return (
    <>
      {nodes.map((node) => {
        const isFolder = node.type === "folder";
        const isOpen = open[node.path] ?? true;
        const isRenaming = renaming === node.path;
        return (
          <div key={node.path}>
            <div
              className={`tree-node ${path === node.path ? "tree-node-active" : ""}`}
              style={{ paddingLeft: 6 + level * 12 }}
              draggable={!isFolder}
              onDragStart={(e) => {
                e.dataTransfer.setData("text/mowen-path", node.path);
              }}
              onDragOver={(e) => {
                if (!isFolder) return;
                e.preventDefault();
                setDragOver(node.path);
              }}
              onDragLeave={() => setDragOver(null)}
              onDrop={async (e) => {
                if (!isFolder) return;
                e.preventDefault();
                setDragOver(null);
                const from = e.dataTransfer.getData("text/mowen-path");
                if (!from) return;
                try {
                  await Workspace.moveEntry(collection, from, node.path);
                  await refreshTree();
                } catch (err) {
                  notify(errorText(err));
                }
              }}
              onClick={() => {
                if (isFolder) {
                  setOpen((o) => ({ ...o, [node.path]: !isOpen }));
                } else {
                  void selectRequest(node.path);
                }
              }}
              onDoubleClick={() => setRenaming(node.path)}
              onContextMenu={(e) => onContextMenu?.(e, node)}
            >
              {isFolder ? (
                <span className="text-muted text-[10px]">{isOpen ? "▾" : "▸"}</span>
              ) : (
                <span className={`method m-${node.method ?? "GET"}`}>{node.method}</span>
              )}
              {isRenaming ? (
                <input
                  autoFocus
                  defaultValue={node.name}
                  className="grow"
                  onClick={(e) => e.stopPropagation()}
                  onBlur={async (e) => {
                    setRenaming(null);
                    const name = e.target.value.trim();
                    if (!name || name === node.name) return;
                    try {
                      await Workspace.renameEntry(collection, node.path, name);
                      await refreshTree();
                    } catch (err) {
                      notify(errorText(err));
                    }
                  }}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") (e.target as HTMLInputElement).blur();
                    if (e.key === "Escape") setRenaming(null);
                  }}
                />
              ) : (
                <span className="grow truncate">{node.name}</span>
              )}
              {isFolder ? (
                <button
                  className="btn btn-ghost text-[10px] px-1"
                  title="在此新建请求"
                  onClick={(e) => {
                    e.stopPropagation();
                    void newRequest(node.path);
                  }}
                >
                  +
                </button>
              ) : null}
            </div>
            {isFolder && isOpen && node.children ? (
              <Tree nodes={node.children} level={level + 1} onContextMenu={onContextMenu} />
            ) : null}
          </div>
        );
      })}
    </>
  );
}

function ContextMenu({
  menu,
  onClose,
}: {
  menu: { x: number; y: number; node: TreeNode };
  onClose: () => void;
}) {
  const collection = useStore((s) => s.collection);
  const refreshTree = useStore((s) => s.refreshTree);
  const newRequest = useStore((s) => s.newRequest);
  const notify = useStore((s) => s.notify);
  const [renaming, setRenaming] = useState(false);
  const [name, setName] = useState(menu.node.name);

  useEffect(() => {
    const close = () => onClose();
    window.addEventListener("click", close);
    window.addEventListener("keydown", close);
    return () => {
      window.removeEventListener("click", close);
      window.removeEventListener("keydown", close);
    };
  }, [onClose]);

  const isFolder = menu.node.type === "folder";
  const parts = menu.node.path.split("/");
  const parent = parts.length > 1 ? parts.slice(0, -1).join("/") : "";

  const act = async (fn: () => Promise<void>) => {
    onClose();
    try {
      await fn();
      await refreshTree();
    } catch (err) {
      notify(errorText(err));
    }
  };

  return (
    <div
      className="fixed z-50 w-44 rounded border border-line bg-raised py-1 text-xs shadow-xl"
      style={{ left: Math.min(menu.x, window.innerWidth - 190), top: menu.y }}
      onClick={(e) => e.stopPropagation()}
    >
      {isFolder ? (
        <>
          <button
            className="menu-item"
            onClick={() => void act(async () => void (await newRequest(menu.node.path)))}
          >
            新建请求
          </button>
          <button
            className="menu-item"
            onClick={() =>
              void act(async () => {
                const created = await Workspace.createFolder(
                  collection,
                  menu.node.path,
                  "新建文件夹",
                );
                notify(`已新建 ${created}`);
              })
            }
          >
            新建文件夹
          </button>
        </>
      ) : null}
      <button
        className="menu-item"
        onClick={() =>
          void act(async () => {
            const copied = await Workspace.copyEntry(collection, menu.node.path, parent);
            notify(`已复制到 ${copied}`);
          })
        }
      >
        复制
      </button>
      <button className="menu-item" onClick={() => setRenaming(true)}>
        重命名
      </button>
      <button
        className="menu-item text-danger"
        onClick={() =>
          void act(async () => {
            await Workspace.deleteEntry(collection, menu.node.path);
            notify("已删除");
          })
        }
      >
        删除
      </button>
      {renaming ? (
        <input
          autoFocus
          className="mx-2 my-1 w-40"
          value={name}
          onChange={(e) => setName(e.target.value)}
          onKeyDown={async (e) => {
            if (e.key !== "Enter") return;
            e.stopPropagation();
            const value = name.trim();
            onClose();
            if (!value || value === menu.node.name) return;
            try {
              await Workspace.renameEntry(collection, menu.node.path, value);
              await refreshTree();
            } catch (err) {
              notify(errorText(err));
            }
          }}
        />
      ) : null}
    </div>
  );
}

function EnvironmentsPanel() {
  const envs = useStore((s) => s.envs);
  const env = useStore((s) => s.env);
  const selectEnv = useStore((s) => s.selectEnv);
  const notify = useStore((s) => s.notify);
  const [vars, setVars] = useState<Record<string, string>>({});
  const [secret, setSecret] = useState("");
  const [secretName, setSecretName] = useState("");

  useEffect(() => {
    if (!env) {
      setVars({});
      return;
    }
    void (async () => {
      const loaded = await Environments.load(env);
      setVars(loaded.variables ?? {});
    })();
  }, [env]);

  const rows = Object.entries(vars);

  return (
    <div className="flex-1 overflow-auto px-2 pb-3 text-xs">
      <div className="row mb-2">
        <select
          value={env}
          onChange={(e) => {
            void selectEnv(e.target.value);
          }}
        >
          <option value="">无环境</option>
          {envs.map((e) => (
            <option key={e.name} value={e.name}>
              {e.name}
            </option>
          ))}
        </select>
      </div>

      <div className="label mb-1">变量</div>
      {rows.map(([k, v]) => (
        <div className="row mb-1" key={k}>
          <input
            className="w-28"
            value={k}
            onChange={(e) => {
              const next = { ...vars };
              delete next[k];
              next[e.target.value] = v;
              setVars(next);
            }}
          />
          <input
            value={v}
            onChange={(e) => setVars({ ...vars, [k]: e.target.value })}
          />
          <button
            className="btn btn-ghost px-1 text-danger"
            onClick={() => {
              const next = { ...vars };
              delete next[k];
              setVars(next);
            }}
          >
            ×
          </button>
        </div>
      ))}
      <div className="row mb-3">
        <input
          placeholder="新变量名"
          onKeyDown={(e) => {
            if (e.key === "Enter" && e.currentTarget.value) {
              setVars({ ...vars, [e.currentTarget.value]: "" });
              e.currentTarget.value = "";
            }
          }}
        />
      </div>
      <button
        className="btn mb-4"
        onClick={async () => {
          if (!env) return;
          await Environments.save({ name: env, variables: vars });
          notify("环境已保存");
        }}
      >
        保存变量
      </button>

      <div className="label mb-1">密钥（不进 git）</div>
      <div className="row mb-1">
        <input placeholder="名称" value={secretName} onChange={(e) => setSecretName(e.target.value)} />
        <input placeholder="值" value={secret} onChange={(e) => setSecret(e.target.value)} />
        <button
          className="btn px-2"
          onClick={async () => {
            if (!env || !secretName) return;
            await Environments.setSecret(env, secretName, secret);
            setSecret("");
            setSecretName("");
            notify("密钥已保存（不进 git）");
          }}
        >
          存
        </button>
      </div>
      <SecretList env={env} />
    </div>
  );
}

function SecretList({ env }: { env: string }) {
  const [names, setNames] = useState<string[]>([]);
  useEffect(() => {
    if (!env) {
      setNames([]);
      return;
    }
    void (async () => setNames(await Environments.secretNames(env)))();
  }, [env]);
  if (!names.length) return <div className="text-muted">没有密钥</div>;
  return (
    <div className="mt-1">
      {names.map((n) => (
        <div className="row" key={n}>
          <span className="grow truncate">{n}</span>
          <span className="text-muted">••••••</span>
          <button
            className="btn btn-ghost px-1 text-danger"
            onClick={async () => {
              await Environments.deleteSecret(env, n);
              setNames(await Environments.secretNames(env));
            }}
          >
            ×
          </button>
        </div>
      ))}
    </div>
  );
}
