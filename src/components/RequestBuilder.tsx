import { useState } from "react";
import { useStore, HTTP } from "../store";
import type { Assertion, KeyValue, Request } from "../mygo";

const METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"];
const BODY_TYPES = [
  ["none", "无"],
  ["json", "JSON"],
  ["form", "form-data"],
  ["urlencoded", "x-www-form-urlencoded"],
  ["raw", "raw"],
  ["binary", "binary"],
  ["graphql", "GraphQL"],
] as const;

type Tab = "params" | "headers" | "body" | "auth" | "assertions" | "options" | "scripts";

export default function RequestBuilder() {
  const request = useStore((s) => s.request);
  const setRequest = useStore((s) => s.setRequest);
  const send = useStore((s) => s.send);
  const sending = useStore((s) => s.sending);
  const saveRequest = useStore((s) => s.saveRequest);
  const dirty = useStore((s) => s.dirty);
  const response = useStore((s) => s.response);
  const openAI = useStore((s) => s.openAI);
  const aiEnabled = useStore((s) => s.config?.ai.enabled ?? false);
  const notify = useStore((s) => s.notify);
  const [tab, setTab] = useState<Tab>("params");

  if (!request) {
    return (
      <section className="flex-1 flex items-center justify-center min-w-0">
        <div className="text-center">
          <p className="text-lg text-muted">调得通，才算写完。</p>
          <p className="text-xs text-muted mt-2">在左侧选一个请求，或者 ⌘N 新建一个</p>
        </div>
      </section>
    );
  }

  const body = request.body ?? { type: "none" };
  const auth = request.auth ?? { type: "none" };

  const setBody = (patch: Partial<Request["body"]>) =>
    setRequest({ body: { ...body, ...patch } as Request["body"] });
  const setAuth = (patch: Partial<Request["auth"]>) =>
    setRequest({ auth: { ...auth, ...patch } as Request["auth"] });

  return (
    <section className="flex-1 flex flex-col min-w-0 border-r border-line">
      <div className="p-3 flex flex-col gap-2 border-b border-line bg-panel">
        <div className="row">
          <select
            className="w-24"
            value={request.method}
            onChange={(e) => setRequest({ method: e.target.value })}
          >
            {METHODS.map((m) => (
              <option key={m} value={m}>
                {m}
              </option>
            ))}
          </select>
          <input
            className="grow font-mono"
            placeholder="https://api.example.com/users"
            value={request.url}
            onChange={(e) => setRequest({ url: e.target.value })}
          />
          <button className="btn" onClick={() => void saveRequest()} title="保存 ⌘S">
            保存
          </button>
          <button className="btn btn-primary" onClick={() => void send()} title="发送 ⌘↵">
            {sending ? "发送中…" : "发送"}
          </button>
        </div>

        <div className="row flex-wrap">
          <button
            className="btn btn-ghost text-xs"
            disabled={!aiEnabled}
            title={aiEnabled ? "" : "AI 已在设置里关闭"}
            onClick={() => openAI("docs", "生成接口文档")}
          >
            生成文档
          </button>
          <button
            className="btn btn-ghost text-xs"
            disabled={!aiEnabled}
            title={aiEnabled ? "" : "AI 已在设置里关闭"}
            onClick={() => openAI("assertions", "生成断言建议")}
          >
            生成断言
          </button>
          <button
            className="btn btn-ghost text-xs"
            disabled={!aiEnabled || !response || (response.status < 400 && !response.error)}
            title={aiEnabled ? "" : "AI 已在设置里关闭"}
            onClick={() => openAI("explain", "解释这个错误")}
          >
            解释错误
          </button>
          <button
            className="btn btn-ghost text-xs"
            disabled={!aiEnabled}
            title={aiEnabled ? "" : "AI 已在设置里关闭"}
            onClick={() => openAI("mockdata", "生成测试数据")}
          >
            测试数据
          </button>
          <button
            className="btn btn-ghost text-xs"
            disabled={!aiEnabled}
            title={aiEnabled ? "" : "AI 已在设置里关闭"}
            onClick={() => openAI("edit", "对话式修改")}
          >
            对话修改
          </button>
          {!aiEnabled ? <span className="text-[11px] text-muted">AI 已关闭</span> : null}
          {dirty ? <span className="text-[11px] text-mint">未保存</span> : null}
        </div>
      </div>

      <div className="flex items-center px-3 border-b border-line bg-panel">
        {(
          [
            ["params", "参数"],
            ["headers", "头"],
            ["body", "体"],
            ["auth", "认证"],
            ["assertions", "断言"],
            ["options", "选项"],
            ["scripts", "脚本"],
          ] as [Tab, string][]
        ).map(([id, label]) => (
          <button key={id} className={`tab ${tab === id ? "tab-active" : ""}`} onClick={() => setTab(id)}>
            {label}
            {id === "params" && request.params?.length ? ` (${request.params.length})` : ""}
            {id === "headers" && request.headers?.length ? ` (${request.headers.length})` : ""}
            {id === "assertions" && request.assertions?.length ? ` (${request.assertions.length})` : ""}
          </button>
        ))}
      </div>

      <div className="flex-1 overflow-auto p-3">
        {tab === "params" ? (
          <Table
            rows={request.params ?? []}
            onChange={(params) => setRequest({ params })}
            keyName="参数"
            valueName="值"
          />
        ) : null}

        {tab === "headers" ? (
          <Table
            rows={request.headers ?? []}
            onChange={(headers) => setRequest({ headers })}
            keyName="头"
            valueName="值"
          />
        ) : null}

        {tab === "body" ? (
          <div className="flex flex-col gap-2 h-full">
            <div className="row">
              <select
                className="w-48"
                value={body.type}
                onChange={(e) => setBody({ type: e.target.value })}
              >
                {BODY_TYPES.map(([v, label]) => (
                  <option key={v} value={v}>
                    {label}
                  </option>
                ))}
              </select>
              {body.type === "binary" ? (
                <input
                  className="grow"
                  placeholder="文件路径"
                  value={body.binaryPath ?? ""}
                  onChange={(e) => setBody({ binaryPath: e.target.value })}
                />
              ) : null}
            </div>
            {body.type === "form" || body.type === "urlencoded" ? (
              <Table
                rows={body.form ?? []}
                onChange={(form) => setBody({ form })}
                keyName="字段"
                valueName="值"
              />
            ) : null}
            {body.type === "graphql" ? (
              <>
                <textarea
                  className="grow"
                  placeholder="query { ... }"
                  value={body.graphql ?? ""}
                  onChange={(e) => setBody({ graphql: e.target.value })}
                />
                <textarea
                  className="h-24"
                  placeholder="variables"
                  value={body.variables ?? ""}
                  onChange={(e) => setBody({ variables: e.target.value })}
                />
              </>
            ) : null}
            {body.type === "json" || body.type === "raw" ? (
              <textarea
                className="grow"
                spellCheck={false}
                placeholder={body.type === "json" ? '{\n  "hello": "world"\n}' : "raw body"}
                value={body.content ?? ""}
                onChange={(e) => setBody({ content: e.target.value })}
              />
            ) : null}
          </div>
        ) : null}

        {tab === "auth" ? (
          <div className="flex flex-col gap-2 max-w-md">
            <select value={auth.type} onChange={(e) => setAuth({ type: e.target.value })}>
              <option value="none">无</option>
              <option value="basic">Basic</option>
              <option value="bearer">Bearer</option>
              <option value="apikey">API Key</option>
            </select>
            {auth.type === "basic" ? (
              <>
                <input
                  placeholder="用户名"
                  value={auth.username ?? ""}
                  onChange={(e) => setAuth({ username: e.target.value })}
                />
                <input
                  placeholder="密码"
                  type="password"
                  value={auth.password ?? ""}
                  onChange={(e) => setAuth({ password: e.target.value })}
                />
              </>
            ) : null}
            {auth.type === "bearer" ? (
              <input
                placeholder="token"
                value={auth.token ?? ""}
                onChange={(e) => setAuth({ token: e.target.value })}
              />
            ) : null}
            {auth.type === "apikey" ? (
              <>
                <input
                  placeholder="键名"
                  value={auth.key ?? ""}
                  onChange={(e) => setAuth({ key: e.target.value })}
                />
                <input
                  placeholder="值"
                  value={auth.value ?? ""}
                  onChange={(e) => setAuth({ value: e.target.value })}
                />
                <select value={auth.in ?? "header"} onChange={(e) => setAuth({ in: e.target.value })}>
                  <option value="header">放在头</option>
                  <option value="query">放在参数</option>
                </select>
              </>
            ) : null}
          </div>
        ) : null}

        {tab === "assertions" ? (
          <Assertions
            assertions={request.assertions ?? []}
            onChange={(assertions) => setRequest({ assertions })}
          />
        ) : null}

        {tab === "options" ? (
          <div className="flex flex-col gap-3 max-w-md text-xs">
            <label className="row">
              <input
                type="checkbox"
                className="w-4"
                checked={request.followRedirects ?? true}
                onChange={(e) => setRequest({ followRedirects: e.target.checked })}
              />
              跟随重定向
            </label>
            <label className="row">
              <input
                type="checkbox"
                className="w-4"
                checked={request.ignoreSSL}
                onChange={(e) => setRequest({ ignoreSSL: e.target.checked })}
              />
              忽略 SSL 校验
            </label>
            <label className="row">
              超时（毫秒）
              <input
                type="number"
                value={request.timeoutMs ?? 0}
                onChange={(e) => setRequest({ timeoutMs: Number(e.target.value) })}
              />
            </label>
            <button
              className="btn"
              onClick={async () => {
                const missing = await HTTP.missing(request);
                notify(missing.length ? `未定义的变量：${missing.join(", ")}` : "变量都齐了");
              }}
            >
              检查变量
            </button>
          </div>
        ) : null}

        {tab === "scripts" ? (
          <div className="flex flex-col gap-2 h-full">
            <div className="label">前置脚本（沙箱执行，可设置运行时变量）</div>
            <textarea
              className="h-24"
              spellCheck={false}
              placeholder="// 例：把 id 写进运行时变量"
              value={request.preScript ?? ""}
              onChange={(e) => setRequest({ preScript: e.target.value })}
            />
            <div className="label">后置脚本</div>
            <textarea
              className="grow"
              spellCheck={false}
              placeholder="// 例：检查响应"
              value={request.postScript ?? ""}
              onChange={(e) => setRequest({ postScript: e.target.value })}
            />
          </div>
        ) : null}
      </div>
    </section>
  );
}

function Table({
  rows,
  onChange,
  keyName,
  valueName,
}: {
  rows: KeyValue[];
  onChange: (rows: KeyValue[]) => void;
  keyName: string;
  valueName: string;
}) {
  const update = (index: number, patch: Partial<KeyValue>) => {
    const next = rows.map((r, i) => (i === index ? { ...r, ...patch } : r));
    onChange(next);
  };
  return (
    <div className="flex flex-col gap-1">
      <div className="row text-[11px] text-muted">
        <span className="w-6" />
        <span className="grow">{keyName}</span>
        <span className="grow">{valueName}</span>
        <span className="w-6" />
      </div>
      {rows.map((row, index) => (
        <div className="row" key={index}>
          <input
            type="checkbox"
            className="w-4"
            checked={row.enabled}
            onChange={(e) => update(index, { enabled: e.target.checked })}
          />
          <input
            value={row.key}
            onChange={(e) => update(index, { key: e.target.value })}
          />
          <input
            value={row.value}
            placeholder="{{variable}}"
            onChange={(e) => update(index, { value: e.target.value })}
          />
          <button
            className="btn btn-ghost px-1 text-danger"
            onClick={() => onChange(rows.filter((_, i) => i !== index))}
          >
            ×
          </button>
        </div>
      ))}
      <button
        className="btn self-start mt-2"
        onClick={() => onChange([...rows, { key: "", value: "", enabled: true }])}
      >
        添加一行
      </button>
    </div>
  );
}

const ASSERT_TYPES = [
  ["status", "状态码"],
  ["time", "响应时间"],
  ["jsonpath", "JSONPath"],
  ["contains", "包含"],
  ["regex", "正则"],
  ["header", "响应头"],
  ["script", "脚本"],
] as const;

const OPERATORS = [
  ["eq", "等于"],
  ["neq", "不等于"],
  ["contains", "包含"],
  ["not_contains", "不包含"],
  ["matches", "匹配"],
  ["gt", "大于"],
  ["gte", "大于等于"],
  ["lt", "小于"],
  ["lte", "小于等于"],
  ["exists", "存在"],
] as const;

// defaultOperator 是选了这个断言类型时最合适的算子。
function defaultOperator(type: string): string {
  switch (type) {
    case "contains":
      return "contains";
    case "regex":
      return "matches";
    case "jsonpath":
      return "eq";
    default:
      return "eq";
  }
}

function Assertions({
  assertions,
  onChange,
}: {
  assertions: Assertion[];
  onChange: (assertions: Assertion[]) => void;
}) {
  const update = (index: number, patch: Partial<Assertion>) => {
    onChange(assertions.map((a, i) => (i === index ? { ...a, ...patch } : a)));
  };
  return (
    <div className="flex flex-col gap-2">
      {assertions.map((a, index) => (
        <div className="panel p-2 flex flex-col gap-2" key={index}>
          <div className="row">
            <select
              className="w-32"
              value={a.type}
              onChange={(e) => {
                const type = e.target.value;
                update(index, { type, operator: defaultOperator(type) });
              }}
            >
              {ASSERT_TYPES.map(([v, label]) => (
                <option key={v} value={v}>
                  {label}
                </option>
              ))}
            </select>
            <select
              className="w-32"
              value={a.operator ?? defaultOperator(a.type)}
              onChange={(e) => update(index, { operator: e.target.value })}
            >
              {OPERATORS.map(([v, label]) => (
                <option key={v} value={v}>
                  {label}
                </option>
              ))}
            </select>
            {a.type === "jsonpath" || a.type === "header" ? (
              <input
                className="grow"
                placeholder={a.type === "jsonpath" ? "$.data.id" : "Content-Type"}
                value={a.path ?? ""}
                onChange={(e) => update(index, { path: e.target.value })}
              />
            ) : null}
            {a.type !== "script" && a.type !== "exists" ? (
              <input
                className="grow"
                placeholder="期望值"
                value={a.value ?? ""}
                onChange={(e) => update(index, { value: e.target.value })}
              />
            ) : null}
            <button
              className="btn btn-ghost px-1 text-danger"
              onClick={() => onChange(assertions.filter((_, i) => i !== index))}
            >
              ×
            </button>
          </div>
          {a.type === "script" ? (
            <textarea
              className="h-20"
              spellCheck={false}
              placeholder="return status === 200 && json.data.length > 0"
              value={a.script ?? ""}
              onChange={(e) => update(index, { script: e.target.value })}
            />
          ) : null}
        </div>
      ))}
      <button
        className="btn self-start"
        onClick={() =>
          onChange([
            ...assertions,
            { type: "status", operator: "eq", value: "200", enabled: true },
          ])
        }
      >
        添加断言
      </button>
    </div>
  );
}
