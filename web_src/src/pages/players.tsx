import { usePlayers } from "@/lib/api";
import { formatBytes } from "@/lib/utils";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";

export function PlayersPage() {
  const { data, isLoading } = usePlayers();

  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-bold">拉流列表</h1>
      {isLoading ? <p>加载中...</p> : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>ID</TableHead>
              <TableHead>路径</TableHead>
              <TableHead>传输</TableHead>
              <TableHead>入口</TableHead>
              <TableHead>出口</TableHead>
              <TableHead>开始时间</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.rows || []).map((p) => (
              <TableRow key={p.id}>
                <TableCell className="font-mono text-xs">{p.id.slice(0, 8)}</TableCell>
                <TableCell className="font-mono text-xs">{p.path}</TableCell>
                <TableCell>{p.transType}</TableCell>
                <TableCell>{formatBytes(p.inBytes)}</TableCell>
                <TableCell>{formatBytes(p.outBytes)}</TableCell>
                <TableCell className="text-xs">{p.startAt}</TableCell>
              </TableRow>
            ))}
            {data?.rows?.length === 0 && (
              <TableRow><TableCell colSpan={6} className="text-center text-muted-foreground">暂无拉流</TableCell></TableRow>
            )}
          </TableBody>
        </Table>
      )}
    </div>
  );
}
