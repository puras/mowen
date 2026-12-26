import { useEffect, useState } from "react";
import { useStore, Runner, Desktop } from "../store";

export default function RunnerPanel() {
  const open = useStore((s) => s.runnerOpen);
  const report = useStore((s) => s.report);
  const running = useStore((s) => s.running);
  const closeReport = useStore((s) => s.closeReport);
  const setRunnerOpen = useStore((s) => s.setRunnerOpen);
  const notify = useStore((s) => s.notify);
  const [tab, setTab] = useState<"markdown" | "json">("markdown");
  const [markdown, setMarkdown] = useState("");
  const [json, setJson] = useState("");

  useEffect(() => {
    if (!report) {
      setMarkdown("");
      setJson("");
      return;
    }
    let alive = true;
    void (async () => {
      const [md, js] = await Promise.all([
        Runner.reportMarkdown(report),
        Runner.reportJSON(report),
      ]);
      if (!alive) return;
      setMarkdown(md);
      setJson(js);
    })();
    return () => {
      alive = false;
    };
  }, [report]);

  if (!open) return null;

  return (
    <div className="fixed inset-0 bg-black/50 z-40 flex items-center justify-center" onClick={() => setRunnerOpen(false)}>
      <div
        className="panel w-[760px] max-h-[80vh] overflow-hidden flex flex-col fade-in"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-3 px-3 py-2 border-b border-line">
          <span className="font-semibold grow">
            运行报告
            {report ? (
              <span className="text-xs text-muted ml-2">
                {report.passed}/{report.total} 通过 · {report.durationMs} ms
              </span>
            ) : null}
          </span>
          {report ? (
            <>
              <button className="btn btn-ghost" onClick={() => void navigator.clipboard.writeText(markdown)}>
                复制
              </button>
              <button
                className="btn"
                onClick={async () => {
                  const path = await Desktop.saveFile("run-report.md", markdown);
                  if (path) notify(`已保存到 ${path}`);
                }}
              >
                导出 Markdown
              </button>
            </>
          ) : null}
          <button className="btn btn-ghost" onClick={closeReport}>
            关闭
          </button>
        </div>

        {report ? (
          <>
            <div className="flex gap-3 px-3 py-2 border-b border-line text-xs">
              {report.results.map((r) => (
                <span key={r.path} className={r.ok ? "text-mint" : "text-danger"}>
                  {r.ok ? "✓" : "✗"} {r.name}
                </span>
              ))}
            </div>
            <div className="flex gap-4 px-3 pt-2 border-b border-line">
              {(["markdown", "json"] as const).map((t) => (
                <button key={t} className={`tab ${tab === t ? "tab-active" : ""}`} onClick={() => setTab(t)}>
                  {t === "markdown" ? "Markdown" : "JSON"}
                </button>
              ))}
            </div>
            <pre className="flex-1 overflow-auto p-3 text-xs whitespace-pre-wrap font-mono">
              {tab === "markdown" ? markdown : json}
            </pre>
          </>
        ) : (
          <div className="p-6 text-sm text-muted">{running ? "运行中…" : "还没有运行记录"}</div>
        )}
      </div>
    </div>
  );
}
