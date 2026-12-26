import { useEffect, useState } from "react";
import { useStore } from "../store";
import icon from "../assets/icon.png";

export default function TopBar() {
  const workspace = useStore((s) => s.workspace);
  const collections = useStore((s) => s.collections);
  const collection = useStore((s) => s.collection);
  const selectCollection = useStore((s) => s.selectCollection);
  const envs = useStore((s) => s.envs);
  const env = useStore((s) => s.env);
  const selectEnv = useStore((s) => s.selectEnv);
  const setPalette = useStore((s) => s.setPalette);
  const setSettings = useStore((s) => s.setSettings);
  const setTransfer = useStore((s) => s.setTransfer);
  const runCollection = useStore((s) => s.runCollection);
  const running = useStore((s) => s.running);
  const request = useStore((s) => s.request);
  const dirty = useStore((s) => s.dirty);
  const [path, setPath] = useState(workspace);

  useEffect(() => setPath(workspace), [workspace]);

  return (
    <header className="h-11 shrink-0 flex items-center gap-3 px-3 border-b border-line bg-panel">
      <div className="flex items-center gap-2 pr-2">
        <img src={icon} alt="MoWen" className="w-6 h-6" />
        <span className="font-semibold tracking-wide">MoWen</span>
        <span className="text-muted">莫问</span>
      </div>

      <button
        className="btn btn-ghost text-xs"
        title={workspace}
        onClick={() => void useStore.getState().init()}
      >
        {workspace ? workspace.split("/").slice(-1)[0] : "工作区"}
      </button>

      <select
        className="w-44"
        value={collection}
        onChange={(e) => void selectCollection(e.target.value)}
      >
        {collections.length === 0 ? <option value="">没有集合</option> : null}
        {collections.map((c) => (
          <option key={c} value={c}>
            {c}
          </option>
        ))}
      </select>

      <select className="w-36" value={env} onChange={(e) => void selectEnv(e.target.value)}>
        <option value="">无环境</option>
        {envs.map((e) => (
          <option key={e.name} value={e.name}>
            {e.name}
          </option>
        ))}
      </select>

      <button className="btn btn-ghost text-xs" onClick={() => setPalette(true)}>
        跳转 <span className="shortcut">⌘K</span>
      </button>

      <div className="grow" />

      {request ? (
        <span className="text-xs text-muted truncate max-w-48">
          {request.name}
          {dirty ? " •" : ""}
        </span>
      ) : null}

      <button className="btn btn-ghost text-xs" onClick={() => setTransfer(true)}>
        导入 / 导出
      </button>

      <button className="btn btn-ghost text-xs" onClick={() => setSettings(true)}>
        设置 <span className="shortcut">⌘,</span>
      </button>

      <button
        className="btn text-xs"
        disabled={running}
        onClick={() => void runCollection()}
        title="运行整个集合 ⌘⇧R"
      >
        {running ? "运行中…" : "运行集合"}
      </button>
    </header>
  );
}
