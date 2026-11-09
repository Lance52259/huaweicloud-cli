# UploadSchemaMetadata

导入所有逻辑库物理分片分布关系，以此创建相同物理分片分布关系的逻辑库。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/schema-metadata`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DDM UploadSchemaMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM UploadSchemaMetadata --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "compressed_databases_info": "string",
    "dn_instance": [
      {
        "admin_password": "string",
        "admin_user": "string",
        "dn_instance_id": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM UploadSchemaMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
