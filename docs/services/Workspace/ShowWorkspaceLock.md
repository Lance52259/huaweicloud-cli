# ShowWorkspaceLock

查询云办公服务是否被锁定。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/lock-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Workspace ShowWorkspaceLock --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_lock
    integer    云办公服务是否被锁定，0代表未锁定，1代表锁定。
  lock_time
    string    云办公服务锁定时间，格式：yyyy-MM-dd HH:mm:ss，时区：UTC。
  lock_reason
    string    云办公服务锁定原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_lock": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
