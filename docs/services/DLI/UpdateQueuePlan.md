# UpdateQueuePlan

该API用于修改指定ID的队列定时扩缩容计划。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/queues/{{queue_name}}/plans/{{plan_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plan_id
    required    string    path    待修改的队列扩缩容计划的ID
  --queue_name
    required    string    path    待删除定时扩缩计划的队列名称
  --plan_name
    required    string    body    队列扩缩容计划名称，名称只能包含数字、英文字母和下划线，但不能是纯数字，且不能以下划线开头。
  --repeat_day.[N]
    required    array<string>    body    定时扩缩容计划的重复周期规律，可以选择周一到周日的某一天、某几天、或者不选择。如果不选择，则会在当前时间后的start_hour：start_minute时间点执行扩缩容计划。如："repeat_day": ["MONDAY", "TUESDAY", "WEDNESDAY","SUNDAY"]
  --start_hour
    required    integer    body    队列扩缩容计划起始小时时间
  --start_minute
    required    integer    body    队列扩缩容计划的起始分钟时间
  --target_cu
    required    integer    body    队列扩缩容计划CU的目标值
  --activate
    optional    boolean    body    当前设置的扩缩容计划是否激活，默认为激活
  --valid_date_begin
    optional    integer    body    有效期开始时间（13位时间戳）
  --valid_date_end
    optional    integer    body    有效期结束时间（13位时间戳）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI UpdateQueuePlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateQueuePlan --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "activate": false,
    "plan_name": "如名称设置为“plan_A”，则\"plan_name\": \"plan_A\"",
    "repeat_day": [
      {}
    ],
    "start_hour": "\"start_hour\": 20",
    "start_minute": "\"start_minute\": 30",
    "target_cu": "\"target_cu\": 64",
    "valid_date_begin": "如2020-06-01 02:30:00的时间戳时间值为1590949800000，设置样例：\"valid_date_begin\": 1590949800000",
    "valid_date_end": "如2020-06-10 02:30:00的时间戳值为1591727400000，设置样例：\"valid_date_end\": 1591727400000"
  },
  "path": {
    "plan_id": "value",
    "project_id": "value",
    "queue_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI UpdateQueuePlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求执行是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  plan_id
    integer    扩缩容计划的ID编号
  queue_name
    string    定时扩缩容计划对应的队列名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "",
  "plan_id": 3,
  "queue_name": "queue1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Queue plans create failed. The plan plan_A can not generate a scale plan, please check all time settings for the plan."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
