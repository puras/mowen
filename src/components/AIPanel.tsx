import { useEffect, useRef, useState } from "react";
import { Channel } from "mygo-runtime";
import { errorText } from "../errors";
import { useStore, AI, Desktop } from "../store";
import type { Assertion, Request } from "../mygo";

const TASK_TITLES: Record<string, string> = {
  docs: "生成接口文档",
  assertions: "生成断言建议",
  explain: "解释这个错误",
  mockdata: "生成测试数据",
  edit: "对话式修改",
};

export default function AIPanel() {
  const ai = useStore((s) => s.ai);
  const closeAI = useStore((s) => s.closeAI);
  const setAIOutput = useStore((s) => s.setAIOutput);
  const setAIError = useStore((s) => s.setAIError);
  const setAIBusy = useStore((s) => s.setAIBusy);
  const request = useStore((s) => s.request);
  const response = useStore((s) => s.response);
  const setRequest = useStore((s) => s.setRequest);
  const notify = useStore((s) => s.notify);
  const [instruction, setInstruction] = useState("");
  const [suggestions, setSuggestions] = useState<Assertion[]>([]);
  const [picked, setPicked] = useState<Record<number, boolean>>({});
  const started = useRef(false);

  const run = async () => {
    if (!request) return;
    setAIBusy(true);
    setAIError("");
    try {
      const out = new Channel<string>();
      const done = AI.stream(ai.task, request, response ?? emptyResponse(), instruction, out);
      for await (const chunk of out) {
        setAIOutput(chunk);
      }
      await done;
    } catch (err) {
      setAIError(errorText(err));
    } finally {
      setAIBusy(false);
    }
  };

  const runAssertions = async () => {
    if (!request) return;
    setAIBusy(true);
    setAIError("");
    try {
      const list = await AI.suggestAssertions(request, response ?? emptyResponse());
      setSuggestions(list);
      const next: Record<number, boolean> = {};
      list.forEach((_, i) => (next[i] = true));
      setPicked(next);
    } catch (err) {
      setAIError(errorText(err));
    } finally {
      setAIBusy(false);
    }
  };

  useEffect(() => {
    if (!ai.open || started.current) return;
    started.current = true;
    if (ai.task === "assertions") {
      void runAssertions();
    } else if (ai.task !== "edit") {
      void run();
    }
  }, [ai.open, ai.task]);

  useEffect(() => {
    if (!ai.open) started.current = false;
  }, [ai.open]);

  if (!ai.open) return null;

  const apply = async () => {
    if (!request) return;
    if (ai.task === "docs") {
      setRequest({ docs: ai.output });
      notify("文档已写入这个请求");
    } else if (ai.task === "mockdata") {
      setRequest({ body: { ...request.body, content: ai.output.trim() } });
      notify("测试数据已填入请求体");
    } else if (ai.task === "edit") {
      const patch = extractJSON(ai.output);
      if (!patch) {
        setAIError("没有从回答里读到 JSON");
        return;
      }
      setRequest(patch);
      notify("已按回答修改请求");
    }
    closeAI();
  };

  return (
    <div className="fixed inset-0 bg-black/50 z-40 flex items-center justify-center" onClick={closeAI}>
      <div
        className="panel w-[720px] max-h-[80vh] overflow-hidden flex flex-col fade-in"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2 px-3 py-2 border-b border-line">
          <span className="font-semibold grow">{ai.title || TASK_TITLES[ai.task] || "AI"}</span>
          <span className="text-xs text-muted">输出先预览，确认后才写入</span>
          <button className="btn btn-ghost" onClick={closeAI}>
            关闭
          </button>
        </div>

        {ai.task === "edit" ? (
          <div className="px-3 py-2 border-b border-line">
            <div className="row">
              <input
                className="grow"
                placeholder="要改什么？例如：把 method 改成 POST，body 里加上 name 字段"
                value={instruction}
                onChange={(e) => setInstruction(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter" && instruction) void run();
                }}
              />
              <button className="btn btn-primary" disabled={ai.busy || !instruction} onClick={() => void run()}>
                发送
              </button>
            </div>
          </div>
        ) : null}

        {ai.task === "assertions" ? (
          <div className="flex-1 overflow-auto p-3">
            {suggestions.length === 0 ? (
              <div className="text-xs text-muted">{ai.busy ? "模型正在思考…" : "没有建议"}</div>
            ) : (
              suggestions.map((a, i) => (
                <label className="row panel p-2 mb-1" key={i}>
                  <input
                    type="checkbox"
                    className="w-4"
                    checked={picked[i] ?? true}
                    onChange={(e) => setPicked({ ...picked, [i]: e.target.checked })}
                  />
                  <span className="chip">{a.type}</span>
                  <span className="grow truncate text-xs">
                    {a.name ?? `${a.operator ?? "eq"} ${a.path ?? ""} ${a.value ?? ""}`}
                  </span>
                </label>
              ))
            )}
          </div>
        ) : (
          <pre className="flex-1 overflow-auto p-3 text-xs whitespace-pre-wrap font-mono">
            {ai.output || (ai.busy ? "模型正在写…" : "")}
          </pre>
        )}

        {ai.error ? <div className="px-3 py-2 text-xs text-danger border-t border-line">{ai.error}</div> : null}

        <div className="flex items-center gap-2 px-3 py-2 border-t border-line">
          <span className="text-xs text-muted grow">
            {request ? `基于：${request.method} ${request.url}` : "没有选中请求"}
          </span>
          {ai.task === "docs" ? (
            <button
              className="btn"
              onClick={async () => {
                const path = await Desktop.saveFile(`${request?.name ?? "api"}.md`, ai.output);
                if (path) notify(`已保存到 ${path}`);
              }}
            >
              导出 Markdown
            </button>
          ) : null}
          {ai.task === "assertions" ? (
            <button
              className="btn btn-primary"
              disabled={suggestions.length === 0}
              onClick={() => {
                if (!request) return;
                const chosen = suggestions.filter((_, i) => picked[i]);
                setRequest({ assertions: [...(request.assertions ?? []), ...chosen] });
                notify(`已插入 ${chosen.length} 条断言`);
                closeAI();
              }}
            >
              插入断言
            </button>
          ) : ai.task !== "explain" ? (
            <button className="btn btn-primary" disabled={!ai.output} onClick={() => void apply()}>
              应用
            </button>
          ) : null}
          <button className="btn" onClick={closeAI}>
            丢弃
          </button>
        </div>
      </div>
    </div>
  );
}

function emptyResponse() {
  return {
    status: 0,
    statusText: "",
    headers: {},
    body: "",
    size: 0,
    durationMs: 0,
    time: "",
  };
}

function extractJSON(text: string): Partial<Request> | null {
  const start = text.indexOf("{");
  const end = text.lastIndexOf("}");
  if (start < 0 || end <= start) return null;
  try {
    const parsed = JSON.parse(text.slice(start, end + 1)) as Record<string, unknown>;
    const allowed = ["name", "method", "url", "headers", "params", "body", "auth", "assertions"];
    const patch: Record<string, unknown> = {};
    for (const key of allowed) {
      if (key in parsed) patch[key] = parsed[key];
    }
    return patch as Partial<Request>;
  } catch {
    return null;
  }
}
