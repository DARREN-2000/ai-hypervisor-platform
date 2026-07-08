import { useState, useEffect, useRef } from "react"
import { motion, AnimatePresence } from "framer-motion"
import {
  Activity, Cpu, HardDrive, Network, Terminal as TerminalIcon,
  Play, Square, RefreshCw, Server, Zap, Database, CheckCircle2,
  AlertCircle
} from "lucide-react"
import { Card } from "@/components/ui/Card"
import { Button } from "@/components/ui/Button"
import { Badge } from "@/components/ui/Badge"
import { cn } from "@/utils/cn"

const MOCK_LOGS = [
  "Initializing GPU cluster allocation...",
  "Allocating 4x NVIDIA A100 GPUs...",
  "Mounting NVMe storage volumes...",
  "Loading container image: onvms/llm-worker:v2.4...",
  "Starting eBPF network isolation...",
  "Establishing secure peer-to-peer mesh...",
  "Booting VM micro-kernel...",
  "System ready. Starting workload...",
  "Epoch 1/100: Loss=2.451, LR=0.001",
  "Epoch 2/100: Loss=2.103, LR=0.001",
  "Epoch 3/100: Loss=1.854, LR=0.0009",
  "Check-pointing model weights to distributed state store...",
  "Epoch 4/100: Loss=1.621, LR=0.0009",
  "Optimizing tensor layout for mixed-precision...",
  "Epoch 5/100: Loss=1.402, LR=0.0008",
]

interface Workload {
  id: string;
  name: string;
  status: "Running" | "Stopped" | "Pending";
  gpus: number;
  uptime: number;
}

export default function Playground() {
  const [metrics, setMetrics] = useState({ cpu: 45, gpu: 82, ram: 60, network: 34 })
  const [logs, setLogs] = useState<string[]>(["System initialized. Waiting for workload..."])
  const [isDeploying, setIsDeploying] = useState(false)
  const logsEndRef = useRef<HTMLDivElement>(null)

  const [workloads, setWorkloads] = useState<Workload[]>([
    { id: "wk-001", name: "Llama-3-70B Fine-tuning", status: "Running", gpus: 8, uptime: 3420 },
    { id: "wk-002", name: "Stable Diffusion Inference", status: "Running", gpus: 2, uptime: 12400 },
  ])

  // Randomly update metrics
  useEffect(() => {
    const interval = setInterval(() => {
      setMetrics(prev => ({
        cpu: Math.max(10, Math.min(100, prev.cpu + (Math.random() * 10 - 5))),
        gpu: Math.max(10, Math.min(100, prev.gpu + (Math.random() * 10 - 5))),
        ram: Math.max(10, Math.min(100, prev.ram + (Math.random() * 4 - 2))),
        network: Math.max(5, Math.min(100, prev.network + (Math.random() * 20 - 10)))
      }))

      setWorkloads(prev => prev.map(w => w.status === "Running" ? { ...w, uptime: w.uptime + 2 } : w))
    }, 2000)
    return () => clearInterval(interval)
  }, [])

  // Auto-scroll logs
  useEffect(() => {
    logsEndRef.current?.scrollIntoView({ behavior: "smooth" })
  }, [logs])

  const formatUptime = (seconds: number) => {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = Math.floor(seconds % 60);
    return `${h}h ${m}m ${s}s`;
  }

  const handleDeploy = () => {
    if (isDeploying) return;
    setIsDeploying(true);

    const newWorkload: Workload = {
      id: `wk-00${workloads.length + 1}`,
      name: "New Custom AI Workload",
      status: "Pending",
      gpus: 4,
      uptime: 0
    };

    setWorkloads([newWorkload, ...workloads]);
    setLogs(["Requesting new workload deployment..."]);

    let logIndex = 0;
    const logInterval = setInterval(() => {
      if (logIndex < MOCK_LOGS.length) {
        setLogs(prev => [...prev, MOCK_LOGS[logIndex]]);

        if (logIndex === 7) { // "System ready. Starting workload..."
          setWorkloads(prev => prev.map(w => w.id === newWorkload.id ? { ...w, status: "Running" } : w));
        }

        logIndex++;
      } else {
        clearInterval(logInterval);
        setIsDeploying(false);
      }
    }, 800);
  }

  const toggleWorkload = (id: string) => {
    setWorkloads(prev => prev.map(w => {
      if (w.id === id) {
        const newStatus = w.status === "Running" ? "Stopped" : "Running";
        if (newStatus === "Stopped") {
          setLogs(prevLogs => [...prevLogs, `[${id}] Workload stopped by user.`]);
        } else {
          setLogs(prevLogs => [...prevLogs, `[${id}] Workload resumed.`]);
        }
        return { ...w, status: newStatus };
      }
      return w;
    }));
  }

  return (
    <div className="min-h-screen pt-24 pb-12">
      <div className="container mx-auto px-6 max-w-[1400px]">

        {/* Header */}
        <div className="flex flex-col md:flex-row md:items-end justify-between gap-6 mb-8">
          <div>
            <h1 className="text-3xl md:text-4xl font-bold tracking-tighter mb-2 bg-clip-text text-transparent bg-gradient-to-r from-white to-white/60">
              Interactive Dashboard
            </h1>
            <p className="text-text-muted">
              Live simulation of the onVMs AI Hypervisor Control Plane.
            </p>
          </div>
          <div className="flex items-center gap-3">
            <div className="flex items-center gap-2 px-3 py-1.5 rounded-full border border-green-500/20 bg-green-500/10 text-green-400 text-sm font-medium">
              <span className="relative flex h-2 w-2">
                <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-green-400 opacity-75"></span>
                <span className="relative inline-flex rounded-full h-2 w-2 bg-green-500"></span>
              </span>
              Cluster Online
            </div>
            <Button onClick={handleDeploy} disabled={isDeploying} className="gap-2">
              <Zap size={16} />
              Deploy Workload
            </Button>
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">

          {/* Left Column: Metrics & Hardware */}
          <div className="flex flex-col gap-6">
            <Card className="p-6 bg-black/40 border-white/10 backdrop-blur-xl">
              <h3 className="text-lg font-semibold mb-4 flex items-center gap-2">
                <Activity size={18} className="text-blue-400" />
                Cluster Telemetry
              </h3>

              <div className="space-y-5">
                <MetricBar label="GPU Utilization" value={metrics.gpu} color="bg-blue-500" icon={<Cpu size={14}/>} />
                <MetricBar label="CPU Usage" value={metrics.cpu} color="bg-purple-500" icon={<Server size={14}/>} />
                <MetricBar label="Memory Allocated" value={metrics.ram} color="bg-emerald-500" icon={<HardDrive size={14}/>} />
                <MetricBar label="Network I/O" value={metrics.network} color="bg-amber-500" icon={<Network size={14}/>} />
              </div>
            </Card>

            <Card className="p-6 bg-black/40 border-white/10 backdrop-blur-xl flex-1">
              <h3 className="text-lg font-semibold mb-4 flex items-center gap-2">
                <Database size={18} className="text-purple-400" />
                Nodes Overview
              </h3>
              <div className="space-y-3">
                {[1, 2, 3].map((node) => (
                  <div key={node} className="flex items-center justify-between p-3 rounded-lg border border-white/5 bg-white/5">
                    <div className="flex items-center gap-3">
                      <div className="w-8 h-8 rounded-md bg-white/10 flex items-center justify-center">
                        <Server size={16} className="text-zinc-400" />
                      </div>
                      <div>
                        <div className="text-sm font-medium">onvms-node-{node}</div>
                        <div className="text-xs text-zinc-500">8x H100 • 2TB RAM</div>
                      </div>
                    </div>
                    <Badge variant={node === 3 ? "outline" : "default"} className={cn(
                      "text-xs",
                      node === 3 ? "text-amber-400 border-amber-400/30" : "bg-green-500/20 text-green-400"
                    )}>
                      {node === 3 ? "Updating" : "Healthy"}
                    </Badge>
                  </div>
                ))}
              </div>
            </Card>
          </div>

          {/* Middle & Right Column: Workloads & Terminal */}
          <div className="lg:col-span-2 flex flex-col gap-6">

            {/* Workloads List */}
            <Card className="p-0 bg-black/40 border-white/10 backdrop-blur-xl overflow-hidden">
              <div className="p-6 border-b border-white/5">
                <h3 className="text-lg font-semibold flex items-center gap-2">
                  <TerminalIcon size={18} className="text-amber-400" />
                  Active Workloads
                </h3>
              </div>
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead className="bg-white/5 text-zinc-400 border-b border-white/5">
                    <tr>
                      <th className="px-6 py-3 font-medium">Workload</th>
                      <th className="px-6 py-3 font-medium">Status</th>
                      <th className="px-6 py-3 font-medium">Resources</th>
                      <th className="px-6 py-3 font-medium">Uptime</th>
                      <th className="px-6 py-3 font-medium text-right">Actions</th>
                    </tr>
                  </thead>
                  <tbody>
                    <AnimatePresence>
                      {workloads.map((wk) => (
                        <motion.tr
                          key={wk.id}
                          initial={{ opacity: 0, y: -10 }}
                          animate={{ opacity: 1, y: 0 }}
                          exit={{ opacity: 0 }}
                          className="border-b border-white/5 hover:bg-white/5 transition-colors"
                        >
                          <td className="px-6 py-4">
                            <div className="font-medium text-white">{wk.name}</div>
                            <div className="text-xs text-zinc-500 font-mono mt-1">{wk.id}</div>
                          </td>
                          <td className="px-6 py-4">
                            <div className="flex items-center gap-2">
                              {wk.status === "Running" && <CheckCircle2 size={14} className="text-green-400" />}
                              {wk.status === "Pending" && <RefreshCw size={14} className="text-amber-400 animate-spin" />}
                              {wk.status === "Stopped" && <AlertCircle size={14} className="text-zinc-500" />}
                              <span className={cn(
                                wk.status === "Running" ? "text-green-400" :
                                wk.status === "Pending" ? "text-amber-400" : "text-zinc-500"
                              )}>
                                {wk.status}
                              </span>
                            </div>
                          </td>
                          <td className="px-6 py-4">
                            <Badge variant="outline" className="text-xs bg-blue-500/10 text-blue-300 border-blue-500/20">
                              {wk.gpus}x GPU
                            </Badge>
                          </td>
                          <td className="px-6 py-4 font-mono text-zinc-400">
                            {wk.status === "Running" ? formatUptime(wk.uptime) : "-"}
                          </td>
                          <td className="px-6 py-4 text-right">
                            <Button
                              variant="ghost"
                              size="sm"
                              className="h-8 w-8 p-0"
                              onClick={() => toggleWorkload(wk.id)}
                            >
                              {wk.status === "Running" ? <Square size={14} className="text-zinc-400" /> : <Play size={14} className="text-white" />}
                            </Button>
                          </td>
                        </motion.tr>
                      ))}
                    </AnimatePresence>
                  </tbody>
                </table>
              </div>
            </Card>

            {/* Live Terminal */}
            <Card className="p-0 bg-[#0A0A0B] border-white/10 backdrop-blur-xl flex-1 flex flex-col min-h-[300px] overflow-hidden group">
              <div className="px-4 py-2 bg-white/5 border-b border-white/10 flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <TerminalIcon size={14} className="text-zinc-400" />
                  <span className="text-xs font-medium text-zinc-400 font-mono">onvms-controller-tty1</span>
                </div>
                <div className="flex gap-1.5">
                  <div className="w-2.5 h-2.5 rounded-full bg-red-500/50"></div>
                  <div className="w-2.5 h-2.5 rounded-full bg-amber-500/50"></div>
                  <div className="w-2.5 h-2.5 rounded-full bg-green-500/50"></div>
                </div>
              </div>
              <div className="p-4 font-mono text-xs md:text-sm text-green-400/90 flex-1 overflow-y-auto max-h-[400px] custom-scrollbar">
                {logs.map((log, i) => (
                  <motion.div
                    initial={{ opacity: 0, x: -10 }}
                    animate={{ opacity: 1, x: 0 }}
                    key={i}
                    className="mb-1 flex gap-3"
                  >
                    <span className="text-zinc-600 select-none">
                      {new Date().toISOString().split('T')[1].slice(0, -1)}
                    </span>
                    <span className={log.includes("Error") ? "text-red-400" : log.includes("Warning") ? "text-amber-400" : ""}>
                      {log}
                    </span>
                  </motion.div>
                ))}
                <div ref={logsEndRef} />
              </div>
            </Card>

          </div>
        </div>
      </div>
    </div>
  )
}

function MetricBar({ label, value, color, icon }: { label: string, value: number, color: string, icon: React.ReactNode }) {
  return (
    <div>
      <div className="flex justify-between text-sm mb-2">
        <span className="text-zinc-400 flex items-center gap-1.5">{icon} {label}</span>
        <span className="font-mono text-white">{Math.round(value)}%</span>
      </div>
      <div className="h-2 w-full bg-white/5 rounded-full overflow-hidden">
        <motion.div
          className={cn("h-full rounded-full", color)}
          initial={{ width: 0 }}
          animate={{ width: `${value}%` }}
          transition={{ type: "spring", stiffness: 50, damping: 15 }}
        />
      </div>
    </div>
  )
}
