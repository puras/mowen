import { useEffect, useState } from "react";
import { useStore, AI, Desktop, Workspace } from "../store";
import type { Config } from "../mygo";

export default function Settings() {
  const open = useStore((s) => s.settings);
  const setSettings = useStore((s) => s.setSettings);
  const config = useStore((s) => s.config);
  const workspace = useStore((s) => s.workspace);
  const collections = useStore((s) => s.collections);
  const refreshCollections = useStore((s) => s.refreshCollections);
  const notify = useStore((s) => s.notify);
  const [cfg, setCfg] = useState<Config | null>(null);
  const [key, setKey] = useState("");
  const [hasKey, setHasKey] = useState(false);
  const [newCollection, setNewCollection] = useState("");

  useEffect(() => {
    if (!open) return;
    setCfg(config);
    void (async () => {
      setHasKey(await AI.hasKey());
    })();
  }, [open, config]);

  if (!open || !cfg) return null;

  const patch = (p: Partial<Config>) => setCfg({ ...cfg, ...p });
  const patchAI = (p: Partial<Config["ai"]>) => setCfg({ ...cfg, ai: { ...cfg.ai, ...p } });

  const save = async () => {
    await Workspace.saveConfig(cfg);
    if (key) {
      await AI.setKey(key);
      setKey("");
      setHasKey(true);
    }
    useStore.setState({ config: cfg });
    notify("设置已保存");
  };

  return (
    <div className="fixed inset-0 bg-black/60 z-40 flex items-center justify-center" onClick={() => setSettings(false)}>
      <div
        className="panel w-[640px] max-h-[80vh] overflow-auto p-4 flex flex-col gap-4 fade-in"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center">
          <h2 className="text-base font-semibold grow">设置</h2>
          <button className="btn btn-ghost" onClick={() => setSettings(false)}>
            关闭
          </button>
        </div>

        <section className="flex flex-col gap-2">
          <h3 className="label">工作区</h3>
          <div className="row">
            <input className="grow font-mono text-xs" readOnly value={workspace} />
            <button
              className="btn"
              onClick={async () => {
                const path = await Desktop.chooseWorkspace();
                if (path) {
                  useStore.setState({ workspace: path });
                  await refreshCollections();
                  notify("工作区已切换");
                }
              }}
            >
              更换
            </button>
          </div>
          <div className="row">
            <input
              placeholder="新集合名称"
              value={newCollection}
              onChange={(e) => setNewCollection(e.target.value)}
            />
            <button
              className="btn"
              onClick={async () => {
                if (!newCollection) return;
                await Workspace.createCollection(newCollection);
                setNewCollection("");
                await refreshCollections();
                notify("集合已创建");
              }}
            >
              新建集合
            </button>
          </div>
          <div className="text-xs text-muted">
            已有集合：{collections.join("、") || "无"}
          </div>
        </section>

        <section className="flex flex-col gap-2">
          <h3 className="label">AI</h3>
          <label className="row text-xs">
            <input
              type="checkbox"
              className="w-4"
              checked={cfg.ai.enabled}
              onChange={(e) => patchAI({ enabled: e.target.checked })}
            />
            启用 AI（关闭后所有 AI 功能不可用）
          </label>
          <div className="row">
            <select
              className="w-40"
              value={cfg.ai.provider}
              onChange={(e) => patchAI({ provider: e.target.value })}
            >
              <option value="openai">OpenAI</option>
              <option value="anthropic">Anthropic</option>
              <option value="ollama">Ollama（本地）</option>
            </select>
            <input
              className="grow"
              placeholder="Base URL"
              value={cfg.ai.baseUrl}
              onChange={(e) => patchAI({ baseUrl: e.target.value })}
            />
          </div>
          <input
            placeholder="模型，例如 gpt-4o-mini / claude-3-5-sonnet"
            value={cfg.ai.model}
            onChange={(e) => patchAI({ model: e.target.value })}
          />
          <div className="row">
            <input
              className="grow"
              type="password"
              placeholder={hasKey ? "密钥已存在（留空表示不改）" : "API Key（存进系统钥匙串）"}
              value={key}
              onChange={(e) => setKey(e.target.value)}
            />
            <button className="btn" onClick={save}>
              保存
            </button>
          </div>
          <label className="row text-xs">
            <input
              type="checkbox"
              className="w-4"
              checked={cfg.ai.redact}
              onChange={(e) => patchAI({ redact: e.target.checked })}
            />
            发送前脱敏敏感字段（Authorization / Cookie / key / token / secret）
          </label>
          <div className="text-xs text-muted">
            密钥只写进系统钥匙串，不写进 git 里的任何文件。
          </div>
        </section>

        <section className="flex flex-col gap-2">
          <h3 className="label">其它</h3>
          <label className="row text-xs">
            <input
              type="checkbox"
              className="w-4"
              checked={cfg.redact}
              onChange={(e) => patch({ redact: e.target.checked })}
            />
            全局脱敏
          </label>
          <div className="row text-xs">
            默认超时（秒，0 表示用 30 秒）
            <input
              className="w-28"
              type="number"
              value={cfg.timeout ?? 0}
              onChange={(e) => patch({ timeout: Number(e.target.value) })}
            />
            代理
            <input
              className="grow"
              placeholder="http://127.0.0.1:7890"
              value={cfg.proxy ?? ""}
              onChange={(e) => patch({ proxy: e.target.value })}
            />
          </div>
          <button className="btn self-start" onClick={save}>
            保存全部
          </button>
        </section>
      </div>
    </div>
  );
}
