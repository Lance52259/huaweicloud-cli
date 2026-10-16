# MigrateVaultResource

将资源迁移到另一个存储库，迁移过程中不删除备份。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vaults/{{vault_id}}/migrateresources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault_id
    required    string    path    -
  --destination_vault_id
    required    string    body    目标存储库
  --resource_ids.[N]
    required    array<string>    body    待迁移的资源ID
```

## 请求示例

1. 执行 `hcloud CBR MigrateVaultResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR MigrateVaultResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "destination_vault_id": "value",
    "resource_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR MigrateVaultResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  migrated_resources.[N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "migrated_resources": [
    "fe578a6c-d1a8-4790-bd52-5954af4d446c"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
