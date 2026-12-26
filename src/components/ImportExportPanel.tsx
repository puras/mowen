import { useState } from "react";
import { errorText } from "../errors";
import { useStore, ImportExport, Requests, Desktop } from "../store";

type Tab = "curl" | "har" | "openapi" | "export";

const TABS: [Tab, string][] = [
  ["curl", "cURL"],
  ["har", "HAR"],
  ["openapi", "OpenAPI"],
  ["export", "导出"],
];

export default function ImportExportPanel() {
  const open = useStore((s) => s.transfer);
  const setTransfer = useStore((s) => s.setTransfer);
  const collection = useStore((s) => s.collection);
  const refreshTree = useStore((s) => s.refreshTree);
  const selectRequest = useStore((s) => s.selectRequest);
  const notify = useStore((s) => s.notify);
  const [tab, setTab] = useState<Tab>("curl");
  const [text, setText] = useState("");

  if (!open) return null;

  const saveAll = async (reqs: import("../mygo").Request[], folder = "") => {
    if (!collection) {
      notify("先选一个集合");
      return;
    }
    let last = "";
    let index = 0;
    for (const req of reqs) {
      const name = req.name?.trim() || `导入的请求 ${index + 1}`;
      const safe = name.replace(/[\\/:*?"<>|]/g, "-");
      const path = folder ? `${folder}/${safe}.json` : `${safe}.json`;
      await Requests.save(collection, path, { ...req, name });
      last = path;
      index += 1;
    }
    await refreshTree();
    if (last) await selectRequest(last);
    notify(`已导入 ${reqs.length} 个请求`);
  };

  const importCurl = async () => {
    try {
      const req = await ImportExport.importCurl(text.trim());
      await saveAll([req]);
      setText("");
    } catch (err) {
      notify(errorText(err));
    }
  };

  const importFile = async (kind: "har" | "openapi") => {
    try {
      const file = await Desktop.openFile();
      if (!file.content) return;
      const reqs =
        kind === "har"
          ? await ImportExport.importHAR(file.content)
          : await ImportExport.importOpenAPI(file.content);
      if (reqs.length === 0) {
        notify("文件里没有请求");
        return;
      }
      await saveAll(reqs);
    } catch (err) {
      notify(errorText(err));
    }
  };

  const exportAs = async (kind: "collection" | "openapi" | "markdown") => {
    try {
      const content =
        kind === "collection"
          ? await ImportExport.exportCollection(collection)
          : kind === "openapi"
            ? await ImportExport.exportOpenAPI(collection)
            : await ImportExport.exportMarkdown(collection);
      const name =
        kind === "collection"
          ? `${collection}.json`
          : kind === "openapi"
            ? `${collection}.openapi.json`
            : `${collection}.md`;
      const path = await Desktop.saveFile(name, content);
      if (path) notify(`已导出到 ${path}`);
    } catch (err) {
      notify(errorText(err));
    }
  };

  return (
    <div className="fixed inset-0 bg-black/50 z-40 flex items-center justify-center" onClick={() => setTransfer(false)}>
      <div
        className="panel w-[720px] max-h-[80vh] overflow-hidden flex flex-col fade-in"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2 px-3 py-2 border-b border-line">
          <span className="font-semibold grow">导入 / 导出</span>
          <button className="btn btn-ghost" onClick={() => setTransfer(false)}>
            关闭
          </button>
        </div>

        <div className="flex gap-3 px-3 py-2 border-b border-line">
          {TABS.map(([id, label]) => (
            <button key={id} className={`tab ${tab === id ? "tab-active" : ""}`} onClick={() => setTab(id)}>
              {label}
            </button>
          ))}
        </div>

        <div className="flex-1 overflow-auto p-3 flex flex-col gap-3">
          {tab === "curl" ? (
            <>
              <textarea
                className="h-32 font-mono text-xs"
                spellCheck={false}
                placeholder="curl 'https://api.example.com/users' -H 'Accept: application/json'"
                value={text}
                onChange={(e) => setText(e.target.value)}
              />
              <button className="btn btn-primary self-start" disabled={!text.trim()} onClick={() => void importCurl()}>
                导入 cURL
              </button>
            </>
          ) : null}

          {tab === "har" ? (
            <>
              <div className="text-xs text-muted">
                从浏览器开发者工具导出 HAR 文件，导入后每个请求会成为集合里的一个请求。
              </div>
              <button className="btn btn-primary self-start" onClick={() => void importFile("har")}>
                选择 HAR 文件
              </button>
            </>
          ) : null}

          {tab === "openapi" ? (
            <>
              <div className="text-xs text-muted">导入 OpenAPI 3 文档（JSON 或 YAML），按接口生成请求。</div>
              <button className="btn btn-primary self-start" onClick={() => void importFile("openapi")}>
                选择 OpenAPI 文件
              </button>
            </>
          ) : null}

          {tab === "export" ? (
            <>
              <div className="text-xs text-muted">
                导出的是当前集合：{collection || "（未选择）"}。导出的内容不带密码、token 和 API Key。
              </div>
              <div className="row flex-wrap">
                <button className="btn" disabled={!collection} onClick={() => void exportAs("collection")}>
                  导出集合 JSON
                </button>
                <button className="btn" disabled={!collection} onClick={() => void exportAs("openapi")}>
                  导出 OpenAPI
                </button>
                <button className="btn" disabled={!collection} onClick={() => void exportAs("markdown")}>
                  导出 Markdown
                </button>
              </div>
            </>
          ) : null}
        </div>
      </div>
    </div>
  );
}
