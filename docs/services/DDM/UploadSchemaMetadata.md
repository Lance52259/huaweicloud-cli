# UploadSchemaMetadata

导入所有逻辑库物理分片分布关系，以此创建相同物理分片分布关系的逻辑库。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/schema-metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --compressed_databases_info
    required    string    body    逻辑库信息。
  --dn_instance.[N].admin_password
    required    string    body    实例密码。
  --dn_instance.[N].admin_user
    required    string    body    实例账号。
  --dn_instance.[N].dn_instance_id
    required    string    body    实例id。
```

## 请求示例

1. 执行 `hcloud DDM UploadSchemaMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM UploadSchemaMetadata --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "compressed_databases_info": "value",
    "dn_instance": [
      {
        "admin_password": "value",
        "admin_user": "value",
        "dn_instance_id": "value"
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
hcloud DDM UploadSchemaMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例id。
  instance_name
    string    实例名称。
  job_id
    string    工作id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
