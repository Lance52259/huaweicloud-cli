# CheckPreliminaryResults

查询分片变更预校验异步结果

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{db_name}}/migration/precheck/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --db_name
    required    string    path    逻辑库名称
  --instance_id
    required    string    path    DDM实例ID
  --job_id
    required    string    path    工作流名称
```

## 请求示例

```bash
hcloud DDM CheckPreliminaryResults --cli-profile=profileName --project_id=value --db_name=value --instance_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pre_check_results.[N].name
    string    检查项名称。
  pre_check_results.[N].status
    string    检查项结果。
  pre_check_results.[N].note
    string    检查项提示信息。
  pre_check_results.[N].handling_suggestion
    string    处理建议。
  pre_check_results.[N].error_message
    string    错误信息。
  pre_check_results.[N].error_detail_message
    string    详细错误信息。
  job_id
    string    工作流id。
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
