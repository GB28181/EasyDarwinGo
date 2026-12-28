import { useState } from "react";
import { useUsers, useUserSave, useUserRemove, useUserResetPwd, useDefaultPwd, useModifyPassword } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Dialog } from "@/components/ui/dialog";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Plus, Key, Trash2, Lock } from "lucide-react";

function UserFormDialog({ open, onClose, editUser }: { open: boolean; onClose: () => void; editUser?: { id: string; name: string } | null }) {
  const [name, setName] = useState(editUser?.name || "");
  const userSave = useUserSave();

  return (
    <Dialog open={open} onClose={onClose} title={editUser ? "编辑用户" : "新增用户"}>
      <div className="space-y-4">
        <div>
          <label className="mb-1 block text-sm font-medium">用户名</label>
          <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="用户名" />
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>取消</Button>
          <Button onClick={() => userSave.mutate({ id: editUser?.id, name }, { onSuccess: onClose })}
            disabled={!name || userSave.isPending}>
            {userSave.isPending ? "保存中..." : "保存"}
          </Button>
        </div>
      </div>
    </Dialog>
  );
}

function ChangePasswordDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const [oldPassword, setOldPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const modify = useModifyPassword();

  const valid = oldPassword && newPassword && newPassword === confirm;

  return (
    <Dialog open={open} onClose={onClose} title="修改密码">
      <div className="space-y-4">
        <div><label className="mb-1 block text-sm font-medium">原密码</label>
          <Input type="password" value={oldPassword} onChange={(e) => setOldPassword(e.target.value)} /></div>
        <div><label className="mb-1 block text-sm font-medium">新密码</label>
          <Input type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} /></div>
        <div><label className="mb-1 block text-sm font-medium">确认密码</label>
          <Input type="password" value={confirm} onChange={(e) => setConfirm(e.target.value)} /></div>
        {newPassword && confirm && newPassword !== confirm && (
          <p className="text-sm text-red-600">两次密码不一致</p>
        )}
        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={onClose}>取消</Button>
          <Button onClick={() => modify.mutate({ oldPassword, newPassword })} disabled={!valid || modify.isPending}>
            {modify.isPending ? "修改中..." : "确认修改"}
          </Button>
        </div>
      </div>
    </Dialog>
  );
}

export function UsersPage() {
  const { data, isLoading } = useUsers();
  const { data: defaultPwd } = useDefaultPwd();
  const userRemove = useUserRemove();
  const userResetPwd = useUserResetPwd();
  const [showForm, setShowForm] = useState(false);
  const [editUser, setEditUser] = useState<{ id: string; name: string } | null>(null);
  const [showPwd, setShowPwd] = useState(false);

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-bold">用户管理</h1>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={() => setShowPwd(true)}>
            <Lock size={14} /> 修改密码
          </Button>
          <Button size="sm" onClick={() => { setEditUser(null); setShowForm(true); }}>
            <Plus size={14} /> 新增用户
          </Button>
        </div>
      </div>
      {isLoading ? <p>加载中...</p> : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>用户名</TableHead>
              <TableHead className="w-[240px]">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {(data?.rows || []).map((u) => (
              <TableRow key={u.id}>
                <TableCell>{u.name}</TableCell>
                <TableCell>
                  <div className="flex gap-2">
                    <Button variant="outline" size="sm" onClick={() => { setEditUser(u); setShowForm(true); }}>编辑</Button>
                    <Button variant="outline" size="sm" onClick={() => {
                      if (confirm(`确认重置 ${u.name} 密码为 ${defaultPwd}?`)) userResetPwd.mutate(u.id);
                    }}><Key size={12} /> 重置</Button>
                    {u.id !== "admin" && (
                      <Button variant="destructive" size="sm" onClick={() => {
                        if (confirm(`确认删除用户 ${u.name}?`)) userRemove.mutate(u.id);
                      }}><Trash2 size={12} /> 删除</Button>
                    )}
                  </div>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      <UserFormDialog open={showForm} onClose={() => setShowForm(false)} editUser={editUser} />
      <ChangePasswordDialog open={showPwd} onClose={() => setShowPwd(false)} />
    </div>
  );
}
