# ImportCheckpoint

针对存储库同步备份副本

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/checkpoints/sync`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sync.auto_trigger
    required    boolean    body    本次同步是否自动触发
  --sync.vault_id
    required    string    body    混合云vault id
```

## 请求示例

```bash
hcloud CBR ImportCheckpoint --cli-profile=profileName --project_id=value --sync.auto_trigger=true --sync.vault_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sync.operation_log_id
    string    是否自动触发
  sync.vault_id
    string    混合云vault id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sync": {
    "operation_log_id": "60baed87-7e30-4bd8-b71c-89e4a4f7547d",
    "vault_id": "8d3a8b28-a697-41e2-8d5d-903669f8a02d"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
