# ResetSupabaseApplicationApiKey

异步重置ApiKey。agent异步动作成功后，旧Key置deleted、新Key置normal，同事务原子切换。
新Key不沿用旧Key ID。返回job_id，需轮询list_job_info。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-application/{{application_id}}/supabase/api-key/{{key_id}}/reset`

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
    required    string    path    -
  --key_id
    required    string    path    -
```

## 请求示例

```bash
hcloud RDS ResetSupabaseApplicationApiKey --cli-profile=profileName --project_id=value --application_id=value --key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
