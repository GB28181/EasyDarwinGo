import { useServerInfo } from "@/lib/api";
import { Line, LineChart, CartesianGrid, Tooltip, XAxis, YAxis, ResponsiveContainer } from "recharts";

function MetricChart({ title, data, unit }: { title: string; data: { time: string; [key: string]: any }[]; unit: string }) {
  const key = Object.keys(data[0] || {}).find(k => k !== "time") || "";
  return (
    <div className="rounded-lg border border-border bg-card p-4">
      <h3 className="mb-2 text-sm font-medium text-muted-foreground">{title}</h3>
      <ResponsiveContainer width="100%" height={200}>
        <LineChart data={data}>
          <CartesianGrid strokeDasharray="3 3" stroke="currentColor" strokeOpacity={0.1} />
          <XAxis dataKey="time" tick={{ fontSize: 10 }} stroke="currentColor" strokeOpacity={0.5} />
          <YAxis tick={{ fontSize: 10 }} stroke="currentColor" strokeOpacity={0.5} domain={[0, 'auto']} />
          <Tooltip />
          <Line type="monotone" dataKey={key} stroke="#0f766e" strokeWidth={2} dot={false} name={unit} />
        </LineChart>
      </ResponsiveContainer>
    </div>
  );
}

export function DashboardPage() {
  const { data: info, isLoading } = useServerInfo();

  if (isLoading || !info) return <p className="text-muted-foreground">加载中...</p>;

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-bold">运行概览</h1>
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
        {[
          { label: "硬件平台", value: info.Hardware },
          { label: "运行时间", value: info.RunningTime },
          { label: "启动时间", value: info.StartUpTime },
          { label: "版本", value: info.Server },
        ].map(({ label, value }) => (
          <div key={label} className="rounded-lg border border-border bg-card p-4">
            <p className="text-xs text-muted-foreground">{label}</p>
            <p className="mt-1 text-sm font-medium">{value}</p>
          </div>
        ))}
      </div>
      <div className="grid gap-4 lg:grid-cols-2">
        <MetricChart title="CPU 使用率" data={info.cpuData} unit="CPU" />
        <MetricChart title="内存使用率" data={info.memData} unit="内存" />
        <MetricChart title="推流数" data={info.pusherData} unit="推流" />
        <MetricChart title="拉流数" data={info.playerData} unit="拉流" />
      </div>
    </div>
  );
}
