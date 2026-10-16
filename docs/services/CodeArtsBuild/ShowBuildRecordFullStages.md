# ShowBuildRecordFullStages

获取任务各阶段信息

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/record/{{record_id}}/full-stages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --record_id
    required    string    path    记录ID,36位数字、小写字母、'-'组组合。
  --cascade
    optional    boolean    query    是否联级获取steps
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowBuildRecordFullStages --cli-profile=profileName --record_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态
  error
    object    错误
  result.build_stages.{*}.id
    string    步骤编号
  result.build_stages.{*}.status
    string    步骤状态
  result.build_stages.{*}.status_code
    integer    状态码
  result.build_stages.{*}.log_status
    string    日志状态
  result.build_stages.{*}.create_time
    string    创建时间
  result.build_stages.{*}.schedule_time
    string    构建下发时间
  result.build_stages.{*}.queued_time
    string    构建排队耗时
  result.build_stages.{*}.start_time
    string    开始时间
  result.build_stages.{*}.finish_time
    string    结束时间
  result.build_stages.{*}.duration
    integer    构建时长
  result.build_stages.{*}.build_duration
    integer    子任务构建耗时
  result.build_stages.{*}.pending_duration
    integer    等待时间
  result.build_stages.{*}.build_record_id
    string    构建记录ID
  result.build_stages.{*}.execution_id
    string    八爪鱼任务ID
  result.build_stages.{*}.execution_stage_name
    string    步骤名称
  result.build_stages.{*}.display_name
    string    步骤名称
  result.build_stages.{*}.node_id
    integer    节点ID
  result.build_stages.{*}.sequence
    integer    序号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {},
  "result": {
    "build_stages": {
      "{*}": {
        "build_duration": 381,
        "build_record_id": "cb73dd66-c44a-4b41-aaf3-11d8076dd39d",
        "create_time": "2024-08-12T02:31:01+0800",
        "display_name": "执行shell命令",
        "duration": 44381,
        "execution_id": "j_z0R4wuT4",
        "execution_stage_name": "stage3",
        "finish_time": "2024-08-12T02:31:01+0800",
        "id": "62f6fe70-0da2-47e2-ada9-1a4b6b7b1f97",
        "log_status": null,
        "node_id": 81,
        "pending_duration": 44000,
        "queued_time": "2024-08-12T02:31:01+0800",
        "schedule_time": "2024-08-12T02:31:01+0800",
        "sequence": null,
        "start_time": "2024-08-12T02:31:01+0800",
        "status": "SUCCESS",
        "status_code": 5
      }
    }
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
