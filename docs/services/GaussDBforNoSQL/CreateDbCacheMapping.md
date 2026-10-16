# CreateDbCacheMapping

创建内存加速映射。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dbcache/mapping`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --source_instance_id
    required    string    body    内存加速源实例ID。当前支持云数据库RDS for MySQL和GaussDB(for MySQL)实例。
  --target_instance_id
    required    string    body    内存加速目标实例ID。当前仅支持GeminiDB Redis主备类型实例。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL CreateDbCacheMapping --cli-profile=profileName --project_id=value --source_instance_id=value --target_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    创建内存加速任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
