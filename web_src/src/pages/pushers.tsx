import { useState } from "react";
import { usePushers, useStreamStart, useStreamStop } from "@/lib/api";
import { formatBytes } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Dialog } from "@/components/ui/dialog";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Plus, Search, Square } from "lucide-react";

function PullStreamDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [url, setUrl] = useState("");
  const [customPath, setCustomPath] = useState("");
  const streamStart = useStreamStart();

  const handleSubmit = () => {
    streamStart.mutate({ url, customPath }, { onSuccess: () => { onClose(); setUrl(""); setCustomPath(""); } });
  };

  return (
    <Dialog open={open} onClose={onClose} title="拉流转推">
      <div className="space-y-4">
        <div>
          <label className="mb-1 block text-sm font-medium">RTSP 源地址</label>
          <Input placeholder="rtsp://example.com/live" value={url} onChange={(e) => setUrl(e.target.value)} />
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium">自定义 PATH（可选）</label>
          <Input placeholder="/live" value={customPath} onChange={(e) => setCustomPath(e.target.value)} />
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>取消</Button>
          <Button onClick={handleSubmit} disabled={!url || streamStart.isPending}>
            {streamStart.isPending ? "拉流中..." : "确定"}
          </Button>
        </div>
        {streamStart.isError && <p className="text-sm text-red-600">拉流失败，请检查地址</p>}
      </div>
    </Dialog>
  );
}

export function PushersPage() {
  const [q, setQ] = useState("");
  const [searchQ, setSearchQ] = useState("");
  const [showDialog, setShowDialog] = useState(false);
  const { data, isLoading } = usePushers({ q: searchQ });
  const streamStop = useStreamStop();

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">推流列表</h1>
        <Button size="sm" onClick={() => setShowDialog(true)}>
          <Plus size={14} /> 拉流转推
        </Button>
      </div>
      <div className="flex gap-2">
        <div className="relative flex-1 max-w-sm">
          <Search size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
          <Input className="pl-8" placeholder="搜索..." value={q} onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && setSearchQ(q)} />
        </div>
        <Button variant="outline" onClick={() => setSearchQ(q)}>搜索</Button>
      </div>
      {isLoading ? <p>加载中...</p> : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>ID</TableHead>
              <TableHead>播放地址</TableHead>
              <TableHead>源地址</TableHead>
              <TableHead>传输</TableHead>
              <TableHead>入口</TableHead>
              <TableHead>出口</TableHead>
              <TableHead>在线</TableHead>
              <TableHead>开始时间</TableHead>
              <TableHead>操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.rows || []).map((p) => (
              <TableRow key={p.id}>
                <TableCell className="font-mono text-xs">{p.id.slice(0, 8)}</TableCell>
                <TableCell className="max-w-[200px] truncate font-mono text-xs">{p.url}</TableCell>
                <TableCell className="max-w-[200px] truncate font-mono text-xs">{p.source}</TableCell>
                <TableCell>{p.transType}</TableCell>
                <TableCell>{formatBytes(p.inBytes)}</TableCell>
                <TableCell>{formatBytes(p.outBytes)}</TableCell>
                <TableCell>{p.onlines}</TableCell>
                <TableCell className="text-xs">{p.startAt}</TableCell>
                <TableCell>
                  <Button variant="destructive" size="sm" onClick={() => streamStop.mutate(p.id)}>
                    <Square size={12} /> 停止
                  </Button>
                </TableCell>
              </TableRow>
            ))}
            {data?.rows?.length === 0 && (
              <TableRow><TableCell colSpan={9} className="text-center text-muted-foreground">暂无推流</TableCell></TableRow>
            )}
          </TableBody>
        </Table>
      )}
      <PullStreamDialog open={showDialog} onClose={() => setShowDialog(false)} />
    </div>
  );
}
