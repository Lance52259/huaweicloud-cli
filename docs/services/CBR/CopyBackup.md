# CopyBackup

跨区域复制备份。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/backups/{{backup_id}}/replicate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    复制的备份ID
  --replicate.destination_project_id
    required    string    body    复制的目标项目ID
  --replicate.destination_region
    required    string    body    复制的目标区域
  --replicate.destination_vault_id
    required    string    body    复制的目标区域的存储库ID
  --replicate.cross_account_urn
    optional    string    body    跨账户复制所需的目标账户的跨账户复制存储库标识
  --replicate.description
    optional    string    body    复制的描述
  --replicate.enable_acceleration
    optional    boolean    body    跨区域复制时，是否启用加速从而缩短复制的时间，如果不指定，默认不启用加速。
  --replicate.name
    optional    string    body    复制名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR CopyBackup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR CopyBackup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "replicate": {
      "cross_account_urn": "string",
      "description": "string",
      "destination_project_id": "string",
      "destination_region": "string",
      "destination_vault_id": "string",
      "enable_acceleration": true,
      "name": "string"
    }
  },
  "path": {
    "backup_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR CopyBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  replication.backup_id
    string    待复制的备份ID
  replication.destination_project_id
    string    复制的目标项目ID
  replication.destination_region
    string    复制的目标区域
  replication.destination_vault_id
    string    复制的目标区域存储库ID
  replication.project_id
    string    执行复制的项目ID
  replication.provider_id
    string    资源类型id
  replication.replication_record_id
    string    复制记录ID
  replication.source_region
    string    复制的源区域
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "replication": {
    "backup_id": "6df2b54c-dd62-4059-a07c-1b8f24f2725d",
    "destination_project_id": "68589cac08274b82b4e254268a3862d8",
    "destination_region": "region2",
    "destination_vault_id": "0ca3eb86-8800-46da-9c37-9d657a825274",
    "project_id": "4229d7a45436489f8c3dc2b1d35d4987",
    "provider_id": "0daac4c5-6707-4851-97ba-169e36266b66",
    "replication_record_id": "1579a71e-8d8d-41e6-85dc-d77f5ce8d91a",
    "source_region": "region1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
