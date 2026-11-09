# CreateDcPoint

用户通过Console接口在指定边缘节点上创建点位表配置

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources/{{ds_id}}/points`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ds_id
    required    string    path    采集数据源id，创建数据源配置时设置，节点下唯一。
  --edge_node_id
    required    string    path    边缘节点ID
  --collection_config
    required    object    body    点位采集配置
  --device_id
    required    string    body    设备id
  --name
    required    string    body    点位名称，允许中、数字、英文大小写、下划线、中划线、#%()*特殊字符
  --point_id
    required    string    body    点位表id，数据源下唯一
  --property
    required    string    body    属性，允许中、数字、英文大小写、下划线、中划线
  --active
    optional    boolean    body    点位启停状态，默认开启
  --data_type
    optional    string    body    点位数据类型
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

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge CreateDcPoint/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateDcPoint/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "active": true,
    "collection_config": {
      "address": "ns=2;s=Root/Motor/Voltage",
      "cycle": 10000,
      "data_type": "int"
    },
    "data_type": "int",
    "device_id": "MotorVoltage",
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
        "min": 60,
        "outlier_filtering": false
      }
    },
    "property": "Motor/Voltage"
  },
  "path": {
    "ds_id": "value",
    "edge_node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge CreateDcPoint/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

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
