# CopyCheckpoint

将备份还原点复制到其他存储库。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/checkpoints/replicate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --replicate.destination_project_id
    required    string    body    复制的目标项目ID
  --replicate.destination_region
    required    string    body    复制的目标区域id
  --replicate.destination_vault_id
    required    string    body    目标区域存储库ID
  --replicate.vault_id
    required    string    body    存储库ID: uuid
  --replicate.auto_trigger
    optional    boolean    body    本次复制是否自动触发，默认为false，代表手动触发
  --replicate.cross_account_urn
    optional    string    body    跨账户复制所需的目标账户的跨账户复制存储库标识
  --replicate.enable_acceleration
    optional    boolean    body    跨区域复制时，是否启用加速从而缩短复制的时间，如果不指定，默认不启用加速，如果启用加速，会额外收取加速的费用。
```

## 请求示例

1. 执行 `hcloud CBR CopyCheckpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR CopyCheckpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "replicate": {
      "auto_trigger": true,
      "cross_account_urn": "value",
      "destination_project_id": "value",
      "destination_region": "value",
      "destination_vault_id": "value",
      "enable_acceleration": true,
      "vault_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBR CopyCheckpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  replication.backups.[N].backup_id
    string    待复制的备份ID
  replication.backups.[N].replication_record_id
    string    复制记录ID
  replication.destination_project_id
    string    复制的目标项目ID
  replication.destination_region
    string    复制的目标区域
  replication.destination_vault_id
    string    目标区域存储库ID
  replication.project_id
    string    执行复制的项目ID
  replication.provider_id
    string    备份提供商ID
  replication.source_region
    string    复制的源区域
  replication.vault_id
    string    存储库ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "replication": {
    "backups": [
      {
        "backup_id": "7558e1a3-7046-4787-95cd-14b0ad0642a8",
        "replication_record_id": "de128dfa-5451-4905-9c11-8fc842b2f41e"
      },
      {
        "backup_id": "6df2b54c-dd62-4059-a07c-1b8f24f2725d",
        "replication_record_id": "892a7d1e-17c8-4751-ad75-cfbed7051857"
      },
      {
        "backup_id": "aa00034d-ef40-443d-ab7a-dc846d988cdf",
        "replication_record_id": "8bf5ce8f-bfa1-4d57-98de-d6159ab9d86d"
      }
    ],
    "destination_project_id": "68589cac08274b82b4e254268a3862d8",
    "destination_region": "region2",
    "destination_vault_id": "0ca3eb86-8800-46da-9c37-9d657a825274",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "source_region": "region1",
    "vault_id": "3b5816b5-f29c-4172-9d9a-76c719a659ce"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
