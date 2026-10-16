# ShowDataProcessingRulesResult

获取指定任务数据加工规则更新结果

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/data-processing-rules/result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --query_id
    required    string    query    更新数据加工规则ID。
```

## 请求示例

```bash
hcloud DRS ShowDataProcessingRulesResult/v5 --cli-profile=profileName --project_id=value --job_id=value --query_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    查询结果id
  status
    string    查询状态
    pending：处理中
    failed：失败
    success：成功
  job_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "009bb221-2794-4767-91e6-6ed7f79792b4",
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
