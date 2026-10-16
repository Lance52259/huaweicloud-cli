# ListMonitorIndicatorData

查询历史监控数据。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/dms/metric-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dim0
    required    string    query    **参数解释**：
    第一层级。根据indicator_name传入不同参数，详见请求示例。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --from
    required    string    query    **参数解释**：
    开始时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --indicator_name
    required    string    query    **参数解释**：
    指标名称。查询性能监控指标接口返回值中的indicator_name。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --to
    required    string    query    **参数解释**：
    结束时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --dim1
    optional    string    query    **参数解释**：
    第二层级。根据indicator_name传入不同参数，详见请求示例。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --function
    optional    string    query    **参数解释**：
    取值方法。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --period
    optional    string    query    **参数解释**：
    取值周期。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListMonitorIndicatorData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListMonitorIndicatorData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim0": "value",
    "dim1": "value",
    "from": "value",
    "function": "value",
    "indicator_name": "value",
    "period": "value",
    "to": "value"
  }
}
```

```bash
hcloud DWS ListMonitorIndicatorData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].query_time
    integer    **参数解释**：
    查询时间。
    **取值范围**：
    不涉及。
  [N].indicator_name
    string    **参数解释**：
    监控指标名称。
    **取值范围**：
    不涉及。
  [N].object_id
    string    **参数解释**：
    监控对象ID。
    **取值范围**：
    不涉及。
  [N].unit
    string    **参数解释**：
    单位。
    **取值范围**：
    不涉及。
  [N].sub_object_id
    string    **参数解释**：
    次级监控ID。
    **取值范围**：
    不涉及。
  [N].data_points.[N].result
    string    **参数解释**：
    查询结果。
    **取值范围**：
    不涉及。
  [N].data_points.[N].timestamp
    integer    **参数解释**：
    时间戳。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "data_points": [
      {
        "result": "10.20",
        "timestamp": 1671058114000
      },
      {
        "result": "10.20",
        "timestamp": 1671058144000
      }
    ],
    "indicator_name": "cluster cpu_usage",
    "object_id": "de658e95-5284-4adf-b6aa-7729b563dcb7",
    "query_time": 1671160536504,
    "unit": "percentage"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
