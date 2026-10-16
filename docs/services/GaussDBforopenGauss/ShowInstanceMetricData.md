# ShowInstanceMetricData

查询实例指标数据。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/metric-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --end_time
    required    string    query    **参数解释**:
    结束时间，时间戳格式，例如：1756975283303。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --metric
    required    string    query    **参数解释**:
    指标ID，可通过“查询指标分组的指标名称”接口获取，例如查询CPU使用率，传值 rds001_cpu_util。
    **约束限制**:
    不涉及。
  --node_id
    required    string    query    **参数解释**:
    节点ID。
    **约束限制**:
    不涉及。
  --start_time
    required    string    query    **参数解释**:
    开始时间，时间戳格式，例如：1756971683303。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --component_id
    optional    string    query    **参数解释**:
    组件ID，例如dn_6001。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ShowInstanceMetricData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowInstanceMetricData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "component_id": "value",
    "end_time": "value",
    "metric": "value",
    "node_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ShowInstanceMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释**:
    实例ID。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
  metrics.[N].metric
    string    **参数解释**:
    指标ID。
    **取值范围**:
    不涉及。
  metrics.[N].type
    string    **参数解释**
    指标类型
    **取值范围**
    - INSTANCE：实例类型。
    - NODE：节点类型。
    - COMPONENT：组件类型。
  metrics.[N].unit
    string    **参数解释**:
    指标单位。
    **取值范围**:
    不涉及。
  metrics.[N].datapoints.[N].datapoint_name
    string    **参数解释**:
    指标项名，实例指标用实例ID、节点指标用节点名称、组件指标用组件名称。
    **取值范围**:
    不涉及。
  metrics.[N].datapoints.[N].datapoint_values.[N]
    array<string>    **参数解释**:
    指标值集合。
  metrics.[N].timestamps.[N]
    array<string>    **参数解释**:
    时间戳，例如1699495140000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "f7fb5cda6f134275830e4e3af80788aein14",
  "metrics": [
    {
      "datapoints": [
        {
          "datapoint_name": "f7fb5cda6f134275830e4e3af80788aein14",
          "datapoint_values": [
            0,
            1
          ]
        }
      ],
      "metric": "rds036_deadlocks",
      "timestamps": [
        1699495140000,
        1699495200000
      ],
      "type": "INSTANCE",
      "unit": "Count"
    },
    {
      "datapoints": [
        {
          "datapoint_name": "node_01",
          "datapoint_values": [
            24.29,
            37.81
          ]
        },
        {
          "datapoint_name": "node_02",
          "datapoint_values": [
            18.8,
            17.69
          ]
        }
      ],
      "metric": "rds001_cpu_util",
      "timestamps": [
        1699495140000,
        1699495200000
      ],
      "type": "NODE",
      "unit": "%"
    },
    {
      "datapoints": [
        {
          "datapoint_name": "dn_6001",
          "datapoint_values": [
            1.61,
            1.62
          ]
        },
        {
          "datapoint_name": "dn_6002",
          "datapoint_values": [
            1.64,
            1.66
          ]
        }
      ],
      "metric": "rds008_disk_used_size",
      "timestamps": [
        1699495140000,
        1699495200000
      ],
      "type": "COMPONENT",
      "unit": "GB"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
