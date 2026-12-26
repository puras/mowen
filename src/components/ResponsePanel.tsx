import { useMemo, useState } from "react";
import { useStore } from "../store";
import JsonView from "./JsonView";

type Tab = "body" | "headers" | "raw";

export default function ResponsePanel() {
  const response = useStore((s) => s.response);
  const assertions = useStore((s) => s.assertions);
  const request = useStore((s) => s.request);
  const [tab, setTab] = useState<Tab>("body");
  const [search, setSearch] = useState("");

  const parsed = useMemo(() => {
    if (!response) return null;
    try {
      return JSON.parse(response.body);
    } catch {
      return null;
    }
  }, [response]);

  if (!response) {
    return (
      <section className="flex-1 flex items-center justify-center min-w-0 bg-bg">
        <div className="text-center">
          <p className="text-sm text-muted">响应会显示在这里</p>
          <p className="text-xs text-muted mt-1">⌘↵ 发送请求</p>
        </div>
      </section>
    );
  }

  const ok = response.status >= 200 && response.status < 400 && !response.error;
  const headers = Object.entries(response.headers ?? {});

  const download = () => {
    const blob = new Blob([response.body], { type: "text/plain" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${request?.name ?? "response"}.txt`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(response.body);
      useStore.getState().notify("已复制");
    } catch {
      useStore.getState().notify("复制失败");
    }
  };

  const contentType = (response.headers?.["Content-Type"] ?? response.headers?.["content-type"] ?? [""])[0] ?? "";

  return (
    <section className="flex-1 flex flex-col min-w-0 bg-bg">
      <div className="h-9 shrink-0 flex items-center gap-3 px-3 border-b border-line bg-panel text-xs">
        <span className={ok ? "text-mint font-semibold" : "text-danger font-semibold"}>
          {response.error ? "失败" : response.status} {response.statusText}
        </span>
        <span className="text-muted">{response.durationMs} ms</span>
        <span className="text-muted">{response.size} B</span>
        {response.truncated ? <span className="text-danger">已截断</span> : null}
        <div className="grow" />
        <button className="btn btn-ghost" onClick={() => void copy()}>
          复制
        </button>
        <button className="btn btn-ghost" onClick={download}>
          下载
        </button>
      </div>

      <div className="flex items-center px-3 border-b border-line bg-panel">
        {(
          [
            ["body", "响应体"],
            ["headers", "响应头"],
            ["raw", "原始"],
          ] as [Tab, string][]
        ).map(([id, label]) => (
          <button key={id} className={`tab ${tab === id ? "tab-active" : ""}`} onClick={() => setTab(id)}>
            {label}
          </button>
        ))}
        {assertions.length ? (
          <span className="text-xs ml-3">
            {assertions.filter((a) => a.passed).length}/{assertions.length} 断言通过
          </span>
        ) : null}
        <div className="grow" />
        {tab === "body" ? (
          <input
            className="w-40"
            placeholder="搜索…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        ) : null}
      </div>

      {assertions.length ? (
        <div className="shrink-0 border-b border-line px-3 py-1.5 flex flex-wrap gap-2 text-xs">
          {assertions.map((a, i) => (
            <span
              key={i}
              className={a.passed ? "text-mint" : "text-danger"}
              title={`${a.expected ?? ""} / ${a.actual ?? ""}`}
            >
              {a.passed ? "✓" : "✗"} {a.name}
            </span>
          ))}
        </div>
      ) : null}

      {response.scriptError ? (
        <div className="shrink-0 border-b border-line px-3 py-1.5 text-xs text-danger">
          后置脚本报错：{response.scriptError}
        </div>
      ) : null}

      <div className="flex-1 overflow-auto p-3 font-mono text-xs leading-relaxed">
        {response.error ? (
          <div className="text-danger">{response.error}</div>
        ) : tab === "body" ? (
          <>
            {parsed !== null ? (
              <pre className="whitespace-pre-wrap break-all">
                <JsonView value={parsed} />
              </pre>
            ) : response.bodyBase64 ? (
              <div className="flex flex-col gap-2 items-start">
                {contentType.startsWith("image/") ? (
                  <img
                    src={`data:${contentType};base64,${response.bodyBase64}`}
                    alt="响应图片"
                    className="max-w-full rounded"
                  />
                ) : null}
                <span className="text-muted">{response.body}</span>
              </div>
            ) : contentType.includes("html") ? (
              <iframe
                title="preview"
                srcDoc={response.body}
                sandbox=""
                className="w-full h-full bg-white rounded"
              />
            ) : (
              <pre className="whitespace-pre-wrap break-all">{highlight(response.body, search)}</pre>
            )}
          </>
        ) : tab === "headers" ? (
          <table className="w-full">
            <tbody>
              {headers.map(([key, values]) => (
                <tr key={key} className="align-top">
                  <td className="json-key pr-4 whitespace-nowrap">{key}</td>
                  <td>{values.join(", ")}</td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <pre className="whitespace-pre-wrap break-all text-muted">
            {`${request?.method ?? ""} ${response.finalUrl ?? request?.url ?? ""}
${headers.map(([k, v]) => `${k}: ${v.join(", ")}`).join("\n")}

${response.body}`}
          </pre>
        )}
      </div>
    </section>
  );
}

function highlight(text: string, search: string) {
  if (!search) return text;
  const parts = text.split(new RegExp(`(${search.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")})`, "gi"));
  return parts.map((part, index) =>
    part.toLowerCase() === search.toLowerCase() ? (
      <span className="mark" key={index}>
        {part}
      </span>
    ) : (
      <span key={index}>{part}</span>
    ),
  );
}
