# ListQueuePlans

查看队列定时扩缩容计划接口，列出指定队列定时规格变更计划。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/queues/{{queue_name}}/plans`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    待查询定时扩缩计划的队列名称
```

## 请求示例

```bash
hcloud DLI ListQueuePlans --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求执行是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  plans.[N].activate
    boolean    当前的扩缩容计划是否激活。
  plans.[N].id
    integer    扩缩容计划的ID编号。
  plans.[N].last_execute_time
    integer    当前扩缩容计划最近一次执行的时间。
  plans.[N].plan_name
    string    扩缩容计划的名称。
  plans.[N].repeat_day.[N]
    array<string>    定时扩缩容计划的重复周期规律
  plans.[N].start_hour
    integer    队列扩缩容计划的起始时（24小时制）。
  plans.[N].start_minute
    integer    定时扩缩容计划的起始分。
  plans.[N].target_cu
    integer    队列扩缩容计划的目标CU值。
  plans.[N].valid_date_begin
    integer    有效期开始时间（13位时间戳）
  plans.[N].valid_date_end
    integer    有效期结束时间（13位时间戳）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "",
  "plans": [
    {
      "activate": true,
      "id": 1,
      "last_execute_time": 1593573428857,
      "plan_name": "plan_Aa",
      "repeat_day": [
        "MONDAY",
        "TUESDAY",
        "WEDNESDAY",
        "SUNDAY"
      ],
      "start_hour": 11,
      "start_minute": 15,
      "target_cu": 32
    },
    {
      "activate": true,
      "id": 6,
      "last_execute_time": 1593584829260,
      "plan_name": "plan_Ab",
      "repeat_day": [
        "MONDAY",
        "TUESDAY",
        "WEDNESDAY",
        "SUNDAY",
        "THURSDAY",
        "FRIDAY",
        "SATURDAY"
      ],
      "start_hour": 14,
      "start_minute": 25,
      "target_cu": 16
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0008",
  "error_msg": "There is no queue named queue1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
