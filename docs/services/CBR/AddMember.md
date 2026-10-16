# AddMember

添加备份可共享的成员，只有云服务器备份可以添加备份共享成员，且仅支持在同一区域的不同用户间共享。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/backups/{{backup_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    备份副本id
  --domains.[N]
    optional    array<string>    body    列表，待添加备份共享成员的domain_id。
    > 该特性目前属于公测阶段，部分region可能无法使用.
  --members.[N]
    optional    array<string>    body    列表，待添加备份共享成员的project_id。
```

## 请求示例

1. 执行 `hcloud CBR AddMember --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR AddMember --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domains": [
      {}
    ],
    "members": [
      {}
    ]
  },
  "path": {
    "backup_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CBR AddMember --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].status
    string    共享状态
  members.[N].created_at
    string    共享时间，例如:"2020-02-05T10:38:34.209782"
  members.[N].updated_at
    string    更新时间，例如:"2020-02-05T10:38:34.209782"
  members.[N].backup_id
    string    备份副本id
  members.[N].image_id
    string    接受的共享备份副本注册的镜像id
  members.[N].dest_project_id
    string    接受备份共享的项目id
  members.[N].vault_id
    string    目标端接受共享备份的存储库id
  members.[N].id
    string    共享记录id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "backup_id": "0b07081e-3ec7-4e77-8571-54e2947da422",
      "created_at": "2020-02-05T10:38:34.209782",
      "dest_project_id": "075e6035d300d48c2fd0c00b78b71ebf",
      "id": "3c5a3015-c3a0-4dc6-a1e2-917b90f62319",
      "image_id": null,
      "status": "pending",
      "updated_at": null,
      "vault_id": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
