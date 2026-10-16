# ListQueuePlans

查看队列定时扩缩容计划接口，列出指定队列定时规格变更计划。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/queues/{{queue_name}}/plans`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
