# ShowSupabaseApplicationApiKeyValue

受控查看指定ApiKey的明文值。敏感操作，需明确授权。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-application/{{application_id}}/supabase/api-key/{{key_id}}/value`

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
    required    string    path    ApiKey ID。
```

## 请求示例

```bash
hcloud RDS ShowSupabaseApplicationApiKeyValue --cli-profile=profileName --project_id=value --application_id=value --key_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_key
    string    ApiKey明文。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_key": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
