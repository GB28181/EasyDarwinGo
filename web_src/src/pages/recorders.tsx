import { useRecords, useStartRecord, usePushers } from "@/lib/api";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Dialog } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Plus } from "lucide-react";

function StartRecordDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [id, setId] = useState("");
  const [path, setPath] = useState("");
  const startRecord = useStartRecord();
  const { data: pushers } = usePushers();

  return (
    <Dialog open={open} onClose={onClose} title="启动录像">
      <div className="space-y-4">
        <div>
          <label className="mb-1 block text-sm font-medium">任务 ID</label>
          <Input placeholder="task01" value={id} onChange={(e) => setId(e.target.value)} />
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium">推流 PATH</label>
          <Input placeholder="/live" value={path} onChange={(e) => setPath(e.target.value)}
            list="pusher-paths" />
          <datalist id="pusher-paths">
            {(pushers?.rows || []).map(p => <option key={p.id} value={p.path} />)}
          </datalist>
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>取消</Button>
          <Button onClick={() => startRecord.mutate({ id, path }, { onSuccess: onClose })}
            disabled={!id || !path || startRecord.isPending}>
            {startRecord.isPending ? "启动中..." : "启动"}
          </Button>
        </div>
      </div>
    </Dialog>
  );
}

export function RecordersPage() {
  const { data, isLoading } = useRecords();
  const [showDialog, setShowDialog] = useState(false);

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">录像管理</h1>
        <Button size="sm" onClick={() => setShowDialog(true)}><Plus size={14} /> 启动录像</Button>
      </div>
      {isLoading ? <p>加载中...</p> : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>任务 ID</TableHead>
              <TableHead>推流 PATH</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.data || []).map((r) => (
              <TableRow key={r.ID}>
                <TableCell className="font-mono">{r.ID}</TableCell>
                <TableCell className="font-mono">{r.PlayPath}</TableCell>
              </TableRow>
            ))}
            {data?.data?.length === 0 && (
              <TableRow><TableCell colSpan={2} className="text-center text-muted-foreground">暂无录像任务</TableCell></TableRow>
            )}
          </TableBody>
        </Table>
      )}
      <StartRecordDialog open={showDialog} onClose={() => setShowDialog(false)} />
    </div>
  );
}
