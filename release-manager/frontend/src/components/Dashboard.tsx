import { useEffect, useState } from "react";
import { EventsOn } from '../../wailsjs/runtime';

interface StatusIconProps {
  status: string
}

function StatusIcon({status}: StatusIconProps) {
  return (
    <div>
      {status}
    </div>
  )
}

function Dashboard() {
  const [steps, setSteps] = useState([
    { id: 1, name: 'Backup Prod DB', status: 'idle' },
    { id: 2, name: 'Sync WP Plugin Data', status: 'idle' },
    { id: 3, name: 'Trigger React Pipeline', status: 'idle' },
  ]);

  const [logs, setLogs] = useState<string[]>([]);

  useEffect(() => {
    // Listen for "log_update" events from Go
    const off = EventsOn("log_update", (message) => {
      setLogs(prev => [...prev, message]);
    });
    return () => off();
  }, []);

  const startDeployment = async () => {
    // 1. Update UI to "running"
    // 2. Call your Go functions (e.g., RunRemoteSQL, SyncTexts, TriggerPipeline)
    // 3. Update UI on success/fail
  };

  return (
    <div className="p-8 bg-gray-900 text-white h-screen">
      <h1 className="text-2xl font-bold mb-4">🚀 Release Manager</h1>
      
      <div className="grid gap-4">
        {steps.map(step => (
          <div key={step.id} className="p-4 bg-gray-800 rounded border border-gray-700 flex justify-between">
            <span>{step.name}</span>
            <StatusIcon status={step.status} />
          </div>
        ))}
      </div>

      <button onClick={startDeployment} className="mt-6 bg-blue-600 px-6 py-2 rounded hover:bg-blue-500">
        Start Production Release
      </button>
      
      <div className="mt-8 bg-black p-4 font-mono text-sm text-green-400 h-40 overflow-y-auto">
        {">"} Terminal: Ready for deployment...
      </div>

      <div className="console-window">
        {logs.map((log, i) => <div key={i}>{log}</div>)}
      </div>
    </div>
  );
}

export default Dashboard;