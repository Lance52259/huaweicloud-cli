# DeleteSupabaseApplication

删除Supabase应用。仅删除应用本身，保留底层PG实例及关联关系。
注：HTTP无请求体，delete_instance字段不对外暴露，恒为仅删应用。
PG级联删除为反向触发（PG删→自动删关联Supabase）。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/ai-application/{{application_id}}/supabase`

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
hcloud RDS DeleteSupabaseApplication --cli-profile=profileName --project_id=value --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
