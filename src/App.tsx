import { useEffect } from "react";
import { useStore } from "./store";
import TopBar from "./components/TopBar";
import Sidebar from "./components/Sidebar";
import RequestBuilder from "./components/RequestBuilder";
import ResponsePanel from "./components/ResponsePanel";
import Palette from "./components/Palette";
import Settings from "./components/Settings";
import RunnerPanel from "./components/RunnerPanel";
import AIPanel from "./components/AIPanel";
import ImportExportPanel from "./components/ImportExportPanel";

export default function App() {
  const init = useStore((s) => s.init);
  const send = useStore((s) => s.send);
  const saveRequest = useStore((s) => s.saveRequest);
  const newRequest = useStore((s) => s.newRequest);
  const runCollection = useStore((s) => s.runCollection);
  const setPalette = useStore((s) => s.setPalette);
  const setSettings = useStore((s) => s.setSettings);
  const toast = useStore((s) => s.toast);

  useEffect(() => {
    void init();
  }, [init]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const meta = e.metaKey || e.ctrlKey;
      if (meta && e.key === "Enter") {
        e.preventDefault();
        void send();
      } else if (meta && e.key.toLowerCase() === "s") {
        e.preventDefault();
        void saveRequest();
      } else if (meta && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setPalette(true);
      } else if (meta && e.key.toLowerCase() === "n") {
        e.preventDefault();
        void newRequest();
      } else if (meta && e.shiftKey && e.key.toLowerCase() === "r") {
        e.preventDefault();
        void runCollection();
      } else if (meta && e.key === ",") {
        e.preventDefault();
        setSettings(true);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [send, saveRequest, newRequest, runCollection, setPalette, setSettings]);

  return (
    <div className="h-full flex flex-col bg-bg text-ink">
      <TopBar />
      <div className="flex-1 flex min-h-0">
        <Sidebar />
        <RequestBuilder />
        <ResponsePanel />
      </div>
      <Palette />
      <Settings />
      <ImportExportPanel />
      <RunnerPanel />
      <AIPanel />
      {toast ? (
        <div className="fixed bottom-5 left-1/2 -translate-x-1/2 panel px-4 py-2 fade-in z-50">
          {toast}
        </div>
      ) : null}
    </div>
  );
}
