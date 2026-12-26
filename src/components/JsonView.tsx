import { useState } from "react";

interface Props {
  value: unknown;
  name?: string;
  depth?: number;
  defaultOpen?: number;
}

export default function JsonView({ value, name, depth = 0, defaultOpen = 2 }: Props) {
  const [open, setOpen] = useState(depth < defaultOpen);

  if (value === null) return <span className="json-null">null</span>;
  if (typeof value === "string") return <span className="json-string">"{value}"</span>;
  if (typeof value === "number") return <span className="json-number">{value}</span>;
  if (typeof value === "boolean") return <span className="json-boolean">{String(value)}</span>;
  if (typeof value === "undefined") return <span className="json-null">undefined</span>;

  if (Array.isArray(value)) {
    if (value.length === 0) return <span className="json-null">[]</span>;
    return (
      <span>
        <button className="btn-ghost" onClick={() => setOpen(!open)}>
          {open ? "▾" : "▸"} [{value.length}]
        </button>
        {open ? (
          <span>
            {"\n"}
            <span style={{ paddingLeft: 14 }}>
              {value.map((item, index) => (
                <div key={index}>
                  <span className="json-number">{index}</span>:{" "}
                  <JsonView value={item} depth={depth + 1} defaultOpen={defaultOpen} />
                </div>
              ))}
            </span>
            {"\n"}
          </span>
        ) : null}
      </span>
    );
  }

  const entries = Object.entries(value as Record<string, unknown>);
  if (entries.length === 0) return <span className="json-null">{"{}"}</span>;
  return (
    <span>
      <button className="btn-ghost" onClick={() => setOpen(!open)}>
        {open ? "▾" : "▸"} {"{"}
        {entries.length}
        {"}"}
      </button>
      {open ? (
        <span>
          {"\n"}
          <span style={{ paddingLeft: 14 }}>
            {entries.map(([key, item]) => (
              <div key={key}>
                <span className="json-key">"{key}"</span>:{" "}
                <JsonView value={item} depth={depth + 1} defaultOpen={defaultOpen} />
              </div>
            ))}
          </span>
          {"\n"}
        </span>
      ) : null}
    </span>
  );
}
