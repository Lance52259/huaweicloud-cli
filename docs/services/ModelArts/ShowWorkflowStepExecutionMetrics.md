# ShowWorkflowStepExecutionMetrics

获取Workflow工作流节点的度量信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/workflows/{{workflow_id}}/executions/{{execution_id}}/step-executions/{{step_execution_id}}/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_id
    required    string    path    工作流执行ID。
  --step_execution_id
    required    string    path    工作流的一次执行中一个节点的执行ID。
  --workflow_id
    required    string    path    工作流的ID。
```

## 请求示例

```bash
hcloud ModelArts ShowWorkflowStepExecutionMetrics --cli-profile=profileName --project_id=value --execution_id=value --step_execution_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].created_at
    string    创建时间。
  [N].key
    string    度量项。
  [N].title
    string    度量标题。
  [N].type
    string    度量的类型。
  [N].data.{*}
    object    度量数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": "2022-11-03T17:30:49.735253+08:00",
    "data": {
      "x_axistrhrth": [
        {
          "title": "step",
          "value": [
            1,
            2,
            3,
            4,
            5
          ]
        },
        {
          "title": "timestamp",
          "value": [
            1667467812015,
            1667467817223,
            1667467822783,
            1667467828078,
            1667467833344
          ]
        }
      ],
      "y_axishdsfgsdvg": [
        {
          "title": "value",
          "value": [
            0.5,
            0.6,
            0.7,
            0.8,
            0.9
          ]
        }
      ],
      "z_wefwe": []
    },
    "key": "accuracy",
    "title": "accuracy",
    "type": "line chart"
  },
  {
    "created_at": "2022-11-03T17:30:49.009943+08:00",
    "data": {
      "x_axis": [
        {
          "title": "step",
          "value": [
            1,
            2,
            3,
            4,
            5
          ]
        },
        {
          "title": "timestamp",
          "value": [
            1667467811884,
            1667467817178,
            1667467822255,
            1667467827822,
            1667467833115
          ]
        }
      ],
      "y_axis": [
        {
          "title": "value",
          "value": [
            0.5,
            0.6,
            0.7,
            0.8,
            0.9
          ]
        }
      ]
    },
    "key": "loss",
    "title": "loss",
    "type": "line chart"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
