# ShowSupabaseApplication

查询Supabase应用详情，含运行状态、关联PG、SSL/EIP/Storage配置等。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-application/{{application_id}}/supabase`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    -
  --application_id
    required    string    path    Supabase应用ID。
```

## 请求示例

```bash
hcloud RDS ShowSupabaseApplication --cli-profile=profileName --project_id=value --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cert_id
    string    -
  enable_ssl
    boolean    -
  id
    string    -
  managed_instance
    string    -
  managed_instance.instance_id
    string    -
  managed_instance.status
    string    -
  name
    string    -
  security_group_id
    string    -
  status
    string    运行状态。
  storage_component
    string    -
  storage_component.ak
    string    -
  storage_component.bucket_name
    string    -
  storage_component.enabled
    boolean    -
  storage_component.type
    string    -
  updated_time
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cert_id": "string",
  "enable_ssl": true,
  "id": "string",
  "managed_instance": {
    "instance_id": "string",
    "status": "string"
  },
  "name": "string",
  "security_group_id": "string",
  "status": "string",
  "storage_component": {
    "ak": "string",
    "bucket_name": "string",
    "enabled": true,
    "type": "string"
  },
  "updated_time": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
