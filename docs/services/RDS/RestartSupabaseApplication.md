# RestartSupabaseApplication

异步重启Supabase应用。返回job_id，需轮询list_job_info。无requestBody。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-application/{{application_id}}/restart`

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
```

## 请求示例

```bash
hcloud RDS RestartSupabaseApplication --cli-profile=profileName --project_id=value --application_id=value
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
