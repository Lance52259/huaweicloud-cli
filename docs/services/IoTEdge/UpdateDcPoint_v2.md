# UpdateDcPoint

修改点位表配置

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources/{{ds_id}}/points/{{point_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ds_id
    required    string    path    采集数据源id，创建数据源配置时设置，节点下唯一。
  --edge_node_id
    required    string    path    边缘节点ID
  --point_id
    required    string    path    采集点位表id，创建点位表时设置，数据源下唯一。
  --device_id
    required    string    body    设备id
  --property
    required    string    body    属性，允许中、数字、英文大小写、下划线、中划线
  --active
    optional    boolean    body    点位启停状态，默认开启
  --collection_config
    optional    object    body    点位采集配置
  --data_type
    optional    string    body    点位数据类型
  --name
    optional    string    body    点位名称，允许中、数字、英文大小写、下划线、中划线、#%()*特殊字符
  --processing_config.clean.deviation
    optional    number    body    偏差，在该偏差范围内表示是正常波动，点位将不进行上报
  --processing_config.clean.silent_window
    optional    integer    body    静默时间窗口，在该时间窗口内，没有触发上报条件，点位将不会上
  --processing_config.scaling.accuracy
    optional    integer    body    缩放后结果的精度，精确到小数点后几位,-1表示全部保留，0表示只保留整数位
  --processing_config.scaling.base
    optional    number    body    基准值
  --processing_config.scaling.ratio
    optional    number    body    缩放的倍率
  --processing_config.stream_formula
    optional    string    body    点位流公式配置字段
  --processing_config.validity.max
    optional    object    body    点位上报值的最大值，大于该值则上报告警
  --processing_config.validity.min
    optional    object    body    点位上报值的最小值，小于该值则上报告警
  --processing_config.validity.outlier_filtering
    optional    boolean    body    异常值过滤
```

## 请求示例

1. 执行 `hcloud IoTEdge UpdateDcPoint/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateDcPoint/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "active": true,
    "collection_config": "value",
    "data_type": "value",
    "device_id": "value",
    "name": "value",
    "processing_config": {
      "clean": {
        "deviation": 1,
        "silent_window": 1
      },
      "scaling": {
        "accuracy": 1,
        "base": 1,
        "ratio": 1
      },
      "stream_formula": "value",
      "validity": {
        "max": "value",
        "min": "value",
        "outlier_filtering": true
      }
    },
    "property": "value"
  },
  "path": {
    "ds_id": "value",
    "edge_node_id": "value",
    "point_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge UpdateDcPoint/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  point_id
    string    点位表id，数据源下唯一
  name
    string    点位名称，允许中、数字、英文大小写、下划线、中划线、#%()*特殊字符
  collection_config
    object    点位采集配置
  device_id
    string    设备id
  property
    string    属性，允许中、数字、英文大小写、下划线、中划线
  data_type
    string    点位数据类型
  ds_id
    string    采集数据源id，节点下唯一
  processing_config.validity.min
    object    点位上报值的最小值，小于该值则上报告警
  processing_config.validity.max
    object    点位上报值的最大值，大于该值则上报告警
  processing_config.validity.outlier_filtering
    boolean    异常值过滤
  processing_config.stream_formula
    string    点位流公式配置字段
  processing_config.scaling.ratio
    number    缩放的倍率
  processing_config.scaling.base
    number    基准值
  processing_config.scaling.accuracy
    integer    缩放后结果的精度，精确到小数点后几位,-1表示全部保留，0表示只保留整数位
  processing_config.clean.silent_window
    integer    静默时间窗口，在该时间窗口内，没有触发上报条件，点位将不会上
  processing_config.clean.deviation
    number    偏差，在该偏差范围内表示是正常波动，点位将不进行上报
  active
    boolean    点位启停状态
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "collection_config": {
    "address": "ns=2;s=Root/Motor/Voltage",
    "cycle": 10000,
    "data_type": "int"
  },
  "create_time": "2020-05-28T11:31:29.740Z",
  "data_type": "int",
  "device_id": "MotorVoltage",
  "ds_id": "opcua_1",
  "name": "马达电压",
  "point_id": "MotorVoltage",
  "processing_config": {
    "clean": {
      "deviation": 0.1,
      "silent_window": 60
    },
    "scaling": {
      "accuracy": 2,
      "base": 100,
      "ratio": 1
    },
    "stream_formula": "bit(0).bool()|string_to_double(-1.0)|string_to_int(0)",
    "validity": {
      "max": 100,
      "min": 60
    }
  },
  "property": "Motor/Voltage",
  "update_time": "2020-05-28T11:31:29.740Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
