# BatchListDcPoints

查询点位表配置列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/ots/data-sources/{{ds_id}}/points`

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
  --active
    optional    boolean    query    点位启停状态筛选
  --device_id
    optional    string    query    设备标识，精确查询
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-1000
  --name
    optional    string    query    点位名称，允许中、数字、英文大小写、下划线、中划线、#%()*特殊字符.模糊查询
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --point_id
    optional    string    query    采集点位表id，创建点位表时设置，数据源下唯一。
  --property
    optional    string    query    属性，允许中、数字、英文大小写、下划线、中划线，精确查询
```

## 请求示例

1. 执行 `hcloud IoTEdge BatchListDcPoints/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge BatchListDcPoints/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "ds_id": "value",
    "edge_node_id": "value",
    "project_id": "value"
  },
  "query": {
    "active": true,
    "device_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "point_id": "value",
    "property": "value"
  }
}
```

```bash
hcloud IoTEdge BatchListDcPoints/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数
  page_info.offset
    integer    页码
  page_info.limit
    integer    每页记录数
  points.[N].point_id
    string    点位表id，数据源下唯一
  points.[N].name
    string    点位名称，允许中、数字、英文大小写、下划线、中划线、#%()*特殊字符
  points.[N].collection_config
    object    点位采集配置
  points.[N].device_id
    string    设备id
  points.[N].property
    string    属性，允许中、数字、英文大小写、下划线、中划线
  points.[N].data_type
    string    点位数据类型
  points.[N].ds_id
    string    采集数据源id，节点下唯一
  points.[N].processing_config.validity.min
    object    点位上报值的最小值，小于该值则上报告警
  points.[N].processing_config.validity.max
    object    点位上报值的最大值，大于该值则上报告警
  points.[N].processing_config.validity.outlier_filtering
    boolean    异常值过滤
  points.[N].processing_config.stream_formula
    string    点位流公式配置字段
  points.[N].processing_config.scaling.ratio
    number    缩放的倍率
  points.[N].processing_config.scaling.base
    number    基准值
  points.[N].processing_config.scaling.accuracy
    integer    缩放后结果的精度，精确到小数点后几位,-1表示全部保留，0表示只保留整数位
  points.[N].processing_config.clean.silent_window
    integer    静默时间窗口，在该时间窗口内，没有触发上报条件，点位将不会上
  points.[N].processing_config.clean.deviation
    number    偏差，在该偏差范围内表示是正常波动，点位将不进行上报
  points.[N].active
    boolean    点位启停状态
  points.[N].create_time
    string    创建时间
  points.[N].update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1000000,
  "page_info": {
    "limit": 1000,
    "offset": 1000000
  },
  "points": [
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
