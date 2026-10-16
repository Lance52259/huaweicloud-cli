# ShowGcSchedule

获取制品清理的计划信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/system/gc/schedule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
```

## 请求示例

```bash
hcloud SWR ShowGcSchedule --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  schedule.type
    string    计划类型。有效值为'None'（无）和 'Custom'（自定义）。 
    Custom' 表示按照指定的 cron 计划触发，而 'None' 则表示取消定时计划。
  schedule.cron
    string    cron表达式，一种基于时间的任务调度器，type设置为Custom时，需要配置此值。
  schedule.next_scheduled_time
    string    下次执行任务的时间。
  parameters.delete_untagged
    boolean    是否删除无tag的制品；默认为false，不删除无tag的制品。
  parameters.workers
    integer    并行执行制品清理任务的工作者数量，最小值为1，最大值为5。
  parameters.dry_run
    boolean    是否模拟执行任务；默认值为false，非模拟运行。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"parameters\": {\"delete_untagged\":true,\"workers\":3}\",\n  \"schedule\": {\n    \"type\": \"Custom\",\n    \"cron\": \"0 2 * * *\",\n    \"next_scheduled_time\": \"2024-01-27T02:00:00Z\"\n  }\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
