import { create } from "zustand";
import {
  AI,
  Desktop,
  Environments,
  History,
  HTTP,
  ImportExport,
  Requests,
  Runner,
  Workspace,
  type AssertionResult,
  type Config,
  type Environment,
  type HistoryItem,
  type Request,
  type Response,
  type RunReport,
  type TreeNode,
} from "./mygo";
import { errorText } from "./errors";

export interface AIState {
  task: string;
  title: string;
  output: string;
  busy: boolean;
  error: string;
  open: boolean;
}

interface State {
  workspace: string;
  collections: string[];
  collection: string;
  tree: TreeNode[];
  envs: Environment[];
  env: string;
  config: Config | null;
  request: Request | null;
  path: string;
  dirty: boolean;
  response: Response | null;
  assertions: AssertionResult[];
  missing: string[];
  sending: boolean;
  history: HistoryItem[];
  report: RunReport | null;
  running: boolean;
  ai: AIState;
  palette: boolean;
  settings: boolean;
  transfer: boolean;
  runnerOpen: boolean;
  toast: string;

  init: () => Promise<void>;
  refreshCollections: () => Promise<void>;
  selectCollection: (name: string) => Promise<void>;
  refreshTree: () => Promise<void>;
  selectRequest: (path: string) => Promise<void>;
  setRequest: (patch: Partial<Request>) => void;
  saveRequest: () => Promise<void>;
  newRequest: (folder?: string) => Promise<void>;
  send: () => Promise<void>;
  refreshHistory: () => Promise<void>;
  selectEnv: (name: string) => Promise<void>;
  runCollection: (folder?: string) => Promise<void>;
  closeReport: () => void;
  openAI: (task: string, title: string) => void;
  setAIOutput: (text: string) => void;
  setAIError: (text: string) => void;
  setAIBusy: (busy: boolean) => void;
  closeAI: () => void;
  setPalette: (open: boolean) => void;
  setSettings: (open: boolean) => void;
  setTransfer: (open: boolean) => void;
  setRunnerOpen: (open: boolean) => void;
  notify: (text: string) => void;
}

const emptyAI: AIState = { task: "", title: "", output: "", busy: false, error: "", open: false };

export const useStore = create<State>((set, get) => ({
  workspace: "",
  collections: [],
  collection: "",
  tree: [],
  envs: [],
  env: "",
  config: null,
  request: null,
  path: "",
  dirty: false,
  response: null,
  assertions: [],
  missing: [],
  sending: false,
  history: [],
  report: null,
  running: false,
  ai: emptyAI,
  palette: false,
  settings: false,
  transfer: false,
  runnerOpen: false,
  toast: "",

  init: async () => {
    let root = await Workspace.root();
    if (!root) {
      root = await Workspace.lastWorkspace();
      if (root) await Workspace.open(root);
    }
    if (!root) {
      root = await Workspace.openDefault();
    }
    await Workspace.remember();
    const config = await Workspace.config();
    const envs = await Environments.list();
    const env = await Environments.current();
    set({ workspace: root, config, envs, env });
    await get().refreshCollections();
    await get().refreshHistory();
  },

  refreshCollections: async () => {
    const collections = await Workspace.collections();
    const { collection } = get();
    set({ collections });
    if (collections.length === 0) {
      set({ collection: "", tree: [] });
      return;
    }
    const next = collections.includes(collection) ? collection : (collections[0] ?? "");
    set({ collection: next });
    await get().refreshTree();
  },

  selectCollection: async (name) => {
    set({ collection: name });
    await get().refreshTree();
  },

  refreshTree: async () => {
    const { collection } = get();
    if (!collection) {
      set({ tree: [] });
      return;
    }
    const tree = await Workspace.tree(collection);
    set({ tree });
  },

  selectRequest: async (path) => {
    const { collection } = get();
    if (!collection) return;
    const request = await Requests.load(collection, path);
    set({ request, path, dirty: false, response: null, assertions: [], missing: [] });
  },

  setRequest: (patch) => {
    const request = get().request;
    if (!request) return;
    set({ request: { ...request, ...patch }, dirty: true });
  },

  saveRequest: async () => {
    const { collection, path, request } = get();
    if (!request || !collection) return;
    if (!path) {
      get().notify("这个请求还没有保存过");
      return;
    }
    await Requests.save(collection, path, request);
    set({ dirty: false });
    get().notify("已保存");
    await get().refreshTree();
  },

  newRequest: async (folder = "") => {
    const { collection } = get();
    if (!collection) {
      get().notify("先创建一个集合");
      return;
    }
    const name = `请求 ${new Date().toLocaleTimeString("zh-CN", { hour12: false })}`;
    const request = await Requests.new(collection, folder, name);
    const path = folder ? `${folder}/${name}.json` : `${name}.json`;
    set({ request, path, dirty: true, response: null, assertions: [], missing: [] });
    await get().refreshTree();
  },

  send: async () => {
    const { request } = get();
    if (!request || get().sending) return;
    set({ sending: true });
    try {
      const result = await HTTP.send(request);
      set({
        response: result.response,
        assertions: result.assertions ?? [],
        missing: result.missing ?? [],
      });
      if ((result.missing ?? []).length) {
        get().notify(`没有定义的变量：${(result.missing ?? []).join(", ")}`);
      }
      await get().refreshHistory();
    } catch (err) {
      get().notify(errorText(err));
    } finally {
      set({ sending: false });
    }
  },

  refreshHistory: async () => {
    const history = await History.list();
    set({ history });
  },

  selectEnv: async (name) => {
    await Environments.use(name);
    set({ env: name });
  },

  runCollection: async (folder = "") => {
    const { collection } = get();
    if (!collection || get().running) return;
    set({ running: true, runnerOpen: true });
    try {
      const report = await Runner.run(collection, folder);
      set({ report });
    } catch (err) {
      get().notify(errorText(err));
    } finally {
      set({ running: false });
    }
  },

  closeReport: () => set({ report: null, runnerOpen: false }),

  openAI: (task, title) => set({ ai: { ...emptyAI, task, title, open: true } }),
  setAIOutput: (text) => set((s) => ({ ai: { ...s.ai, output: s.ai.output + text } })),
  setAIError: (text) => set((s) => ({ ai: { ...s.ai, error: text } })),
  setAIBusy: (busy) => set((s) => ({ ai: { ...s.ai, busy } })),
  closeAI: () => set({ ai: emptyAI }),

  setPalette: (open) => set({ palette: open }),
  setSettings: (open) => set({ settings: open }),
  setTransfer: (open) => set({ transfer: open }),
  setRunnerOpen: (open) => set({ runnerOpen: open }),
  notify: (text) => {
    set({ toast: text });
    setTimeout(() => {
      if (get().toast === text) set({ toast: "" });
    }, 2600);
  },
}));

export { AI, Desktop, Environments, History, HTTP, ImportExport, Requests, Runner, Workspace };
export type { AssertionResult, Environment, HistoryItem, Request, Response, RunReport, TreeNode, Config };
