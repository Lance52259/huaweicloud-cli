# ListEdgeFlows

查询历史交通统计信息列表

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/edge-flow`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Domain-Id
    required    string    header    **参数说明**：租户ID，内部使用。
  --Instance-Id
    optional    string    header    "**参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和横杠（-）的组合，长度36。"
  --edge_id
    optional    string    query    **参数说明**：Edge ID，用于唯一标识一个Edge。
    
    **取值范围**：数字，a至f的小写字母，横杠（-），长度为36的组合。
  --from_date
    optional    string    query    **参数说明**：查询此时间后达到平台的消息。
    
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z'。
    
    例如 2020-09-01T01:37:01.000Z。
    
    **取值范围**：携带edge_id参数查询时，from_date和to_date的时间范围不能超过24小时；未携带edge_id参数查询时，from_date和to_date的时间范围不能超过1小时。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
  --offset
    optional    integer    query    **参数说明**：分页查询时的页码。
  --to_date
    optional    string    query    **参数说明**：查询此时间前达到平台的消息。
    
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z'。
    
    例如 2020-09-02T01:37:01.000Z。
    
    **取值范围**：携带edge_id参数查询时，from_date和to_date的时间范围不能超过24小时；未携带edge_id参数查询时，from_date和to_date的时间范围不能超过1小时。
```

## 请求示例

1. 执行 `hcloud DRIS ListEdgeFlows --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS ListEdgeFlows --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "edge_id": "value",
    "from_date": "value",
    "limit": 1,
    "offset": 1,
    "to_date": "value"
  }
}
```

```bash
hcloud DRIS ListEdgeFlows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：条件查询返回的总条数。
  statistics.[N].source.source_type
    string    **参数说明**：信息来源的具体类型描述。
  statistics.[N].source.source_id
    string    **参数说明**：信息来源的唯一标识码ID。
  statistics.[N].time
    string    **参数说明**：数据上报的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z'。
    例如：2021-01-08T02:03:41Z。
  statistics.[N].period
    integer    **参数说明**：统计周期，单位秒。
  statistics.[N].direction
    number    **参数说明**：道路路的角度，区分道路方向，向东为0度，逆时针增加。
  statistics.[N].flow
    integer    **参数说明**：统计周期内的车辆数。
  statistics.[N].average_speed
    number    **参数说明**：车辆平均速度，单位km/h。
  statistics.[N].esn
    string    **参数说明**：设备编码。
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  statistics.[N].cross_id
    string    **参数说明**：路口id，对应到一组雷视拟合设备，检测一个特定的路口或者路段。
  statistics.[N].traffic_direction
    integer    **参数说明**：路段的交通流方向，交通流方向按照“西北规则”进行定义，即尽量选择西北的点作为正向起点，先西后北。西北规则具体说明请参见 [“西北规则”说明](此处添加support文档的url)。
    0：正向
    1：逆向
    2：正向转逆向的连接线
    3：逆向转正向的连接线
    9：为方向未确定
  statistics.[N].road_kind
    integer    **参数说明**：道路特征，0为主路，1为汇入匝道，2为汇出匝道，3为辅道
  statistics.[N].vehicle_class_flow.[N].vehicle_class
    integer    **参数说明**：车辆类型。参考[车辆基本类型](https://support.huaweicloud.com/api-v2x/v2x_04_0162.html)。
  statistics.[N].vehicle_class_flow.[N].flow
    integer    **参数说明**：统计周期内的车辆数。
  statistics.[N].vehicle_class_flow.[N].average_speed
    number    **参数说明**：车辆平均速度，单位km/h。
  statistics.[N].occupancy.[N].lane_id
    integer    **参数说明**：车道编号。车道从左到右，从0开始编号
  statistics.[N].occupancy.[N].space_occupancy
    number    **参数说明**：车道的空间占有率。
  statistics.[N].occupancy.[N].time_occupancy
    number    **参数说明**：车道的时间占有率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "statistics": [
    {
      "average_speed": 70.8,
      "cross_id": "cross0123456789",
      "direction": 180.5,
      "esn": "2102312ETX10K7000037",
      "flow": 50,
      "occupancy": [
        {
          "lane_id": 1,
          "space_occupancy": 1,
          "time_occupancy": 1
        }
      ],
      "period": 300,
      "road_kind": 10,
      "source": {
        "source_id": "EDGE0123456789",
        "source_type": "detection"
      },
      "time": "2022-09-01T13:10:21Z",
      "traffic_direction": 0,
      "vehicle_class_flow": [
        {
          "average_speed": 70.8,
          "flow": 50,
          "vehicle_class": 10
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
