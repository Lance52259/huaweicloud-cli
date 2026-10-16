# BatchSearchMetricHits

批量查询指标结果

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/metrics/hits`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --cache
    optional    boolean    query    是否启用缓存，默认true，禁用缓存 false
  --timespan
    optional    string    query    查询指标的时间范围，ISO8601格式，例如：2007-03-01T13:00:00Z/2008-05-11T15:30:00Z或2007-03-01T13:00:00Z/P1Y2M10DT2H30M或P1Y2M10DT2H30M/2008-05-11T15:30:00Z
  --metric_ids.[N]
    required    array<string>    body    待查询的指标Id列表，可参照附录中指标信息说明获取已有指标信息。
  --field_ids.[N]
    optional    array<string>    body    指标卡片ID列表
  --interactive_params.[N].{*}
    optional    string    body    参数map
  --params.[N].{*}
    optional    string    body    参数map
  --workspace_ids.[N]
    optional    array<string>    body    工作空间列表，当指标支持获取多工作空间数据时填写。
```

## 请求示例

1. 执行 `hcloud SecMaster BatchSearchMetricHits/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster BatchSearchMetricHits/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "field_ids": [
      {}
    ],
    "interactive_params": [
      {
        "{*}": "value"
      }
    ],
    "metric_ids": [
      {}
    ],
    "params": [
      {
        "{*}": "value"
      }
    ],
    "workspace_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "cache": true,
    "timespan": "value"
  }
}
```

```bash
hcloud SecMaster BatchSearchMetricHits/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].metric_id
    string    指标ID
  [N].result.labels.[N]
    array<string>    指标查询结果表格标题
  [N].result.datarows.[N].[N]
    array<object>    结果表格
  [N].result.effective_column
    string    生效的列，当有该参数时，使用指定列作为指标数据结果
  [N].metric_format.[N].data
    string    数据格式
  [N].metric_format.[N].display
    string    显示格式
  [N].metric_format.[N].display_param.{*}
    string    显示参数
  [N].metric_format.[N].data_param.{*}
    string    数据参数
  [N].log_msg
    string    结果日志信息
  [N].status
    string    查询结果状态，SUCCESS：查询成功，FAILED：查询失败，FALLBACK：使用默认值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "metric_id": "1f0f5e29-5a92-17a5-2c16-5f37c6dc109c",
    "result": {
      "datarows": [
        [
          {}
        ]
      ],
      "effective_column": "0:1",
      "labels": [
        "label1"
      ]
    },
    "status": "SUCCESS"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
