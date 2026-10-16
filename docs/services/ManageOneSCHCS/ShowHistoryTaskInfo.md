# ShowHistoryTaskInfo

查询申请实例任务实施进度。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vapp/v3.0/history-tasks/{{history_task_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --history_task_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowHistoryTaskInfo --cli-profile=profileName --history_task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "entity_detail": {
    "id": "实例Id",
    "name": "实例名称",
    "outputs 模板的输出信息": {
      "output1": "XXX",
      "output2": "XXX"
    },
    "resources": [
      {
        "id": "UUID-001",
        "name": "ECS-001",
        "regionId": "cn-01",
        "type": "ECS"
      },
      {
        "id": "UUID-001",
        "name": "vapp-001",
        "regionId": "cn-01",
        "type": "dedicated_service //如果上报stack，则有该数据"
      }
    ]
  },
  "error_code": "XXXX",
  "fail_reason": {
    "en-us": "错误原因的英文描述",
    "zh-cn": "错误原因的中文描述"
  },
  "status": "failed",
  "sub_tasks": [
    {
      "begin_time": "2020-12-19T09:38:28.492Z",
      "end_time": "2020-12-19T09:38:50.042Z",
      "entity_detail": {
        "id": "实例Id",
        "name": "实例名称",
        "outputs 模板的输出信息": {
          "output1": "XXX",
          "output2": "XXX"
        },
        "resources": [
          {
            "id": "UUID-001",
            "name": "ECS-001",
            "regionId": "cn-01",
            "type": "ECS"
          }
        ]
      },
      "error_code": null,
      "fail_reason 如果失败，则返回失败原因": {
        "en-us": "错误原因的英文描述",
        "zh-cn": "错误原因的中文描述"
      },
      "status": "SUCCESS|FAILED|partialSuccessed",
      "task_id": "uuid",
      "task_type": "CREATE_STACK"
    }
  ],
  "task_id": "8e543144-5545-4582-903f-197614278209",
  "task_type": "CREATE_STACK"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
