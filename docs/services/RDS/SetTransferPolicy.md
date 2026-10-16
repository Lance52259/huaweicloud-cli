# SetTransferPolicy

设置自动转储策略

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/transfer/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id
  --policy.[N].backup_type
    optional    string    body    转储备份类型， db:自动备份 log:增量备份, snapshot:手动备份
    snapshot:手动备份
    db:自动备份
    log:日志备份
  --policy.[N].destination
    optional    string    body    转储目标桶
  --policy.[N].period
    optional    string    body    自动转储周期
  --policy.[N].prefix
    optional    string    body    转储目标前缀
```

## 请求示例

1. 执行 `hcloud RDS SetTransferPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SetTransferPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy": [
      {
        "backup_type": "value",
        "destination": "value",
        "period": "value",
        "prefix": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SetTransferPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
