import { useServerInfo } from "@/lib/api";

export function AboutPage() {
  const { data: info } = useServerInfo();

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-bold">版本信息</h1>
      <div className="rounded-lg border border-border bg-card p-6">
        <dl className="space-y-3">
          {[
            ["软件", info?.Server || "EasyDarwin"],
            ["硬件平台", info?.Hardware || "-"],
            ["运行时间", info?.RunningTime || "-"],
            ["启动时间", info?.StartUpTime || "-"],
          ].map(([label, value]) => (
            <div key={label} className="flex gap-4">
              <dt className="w-24 text-sm text-muted-foreground">{label}</dt>
              <dd className="text-sm font-medium">{value}</dd>
            </div>
          ))}
        </dl>
      </div>
      <div className="rounded-lg border border-border bg-card p-6">
        <h3 className="mb-2 font-semibold">开源信息</h3>
        <p className="text-sm text-muted-foreground">
          EasyDarwin 是一款高性能开源 RTSP 流媒体服务器，支持推流转发、拉流转推、录像回放、关键帧缓存。
        </p>
        <div className="mt-3 flex gap-4 text-sm">
          <a href="/apidoc" target="_blank" className="text-primary hover:underline">接口文档</a>
          <a href="https://github.com/GB28181/EasyDarwinGo" target="_blank" rel="noreferrer" className="text-primary hover:underline">GitHub</a>
        </div>
      </div>
    </div>
  );
}
