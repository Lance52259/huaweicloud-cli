# UpdateQueuePlan

该API用于修改指定ID的队列定时扩缩容计划。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/queues/{{queue_name}}/plans/{{plan_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DLI UpdateQueuePlan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateQueuePlan --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "activate": true,
    "plan_name": "value",
    "repeat_day": [
      {}
    ],
    "start_hour": 1,
    "start_minute": 1,
    "target_cu": 1,
    "valid_date_begin": 1,
    "valid_date_end": 1
  },
  "path": {
    "plan_id": "value",
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI UpdateQueuePlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
