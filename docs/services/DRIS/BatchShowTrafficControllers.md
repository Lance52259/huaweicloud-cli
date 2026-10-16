# BatchShowTrafficControllers

查询信号机列表

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/traffic-controllers`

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
  --esn
    optional    string    query    **参数说明**：序列号。
    
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数，默认值为10，取值范围为0-20的整数。
  --offset
    optional    integer    query    **参数说明**：分页查询时的页码， offset大于等于0，默认取值为0
  --status
    optional    string    query    **参数说明**：设备状态。
    
    **取值范围**：
    - ONLINE：在线
    - OFFLINE：离线
    - INITIAL：初始化
  --traffic_controller_id
    optional    string    query    **参数说明**：信号机设备ID，全局唯一。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_-等字符的组合。
```

## 请求示例

1. 执行 `hcloud DRIS BatchShowTrafficControllers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS BatchShowTrafficControllers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "esn": "value",
    "limit": 1,
    "offset": 1,
    "status": "value",
    "traffic_controller_id": "value"
  }
}
```

```bash
hcloud DRIS BatchShowTrafficControllers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：返回信号机设备的总体数量。
  traffic_controller_devices.[N].traffic_controller_id
    string    **参数说明**：信号机设备ID，全局唯一。
  traffic_controller_devices.[N].esn
    string    "**参数说明**：序列号。
    
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  traffic_controller_devices.[N].name
    string    **参数说明**：名称。
  traffic_controller_devices.[N].description
    string    **参数说明**：描述。
    
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  traffic_controller_devices.[N].lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  traffic_controller_devices.[N].lon
    number    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  traffic_controller_devices.[N].ele
    number    **参数说明**：定义海拔高程，可选，单位为分米。
  traffic_controller_devices.[N].pos_description
    string    **参数说明**：位置说明。
    
    **取值范围**：长度不超过128，只允许字母、数字、以及_等字符的组合。
  traffic_controller_devices.[N].installation_mode
    string    **参数说明**：架设方式。
    
    **取值范围**：
    - columnar：柱式
    - road-side-attach：路侧附着式
    - cantilever：悬臂式
    - gantry：门架式
    - lane-above-attach：车行道上方附着式
  traffic_controller_devices.[N].road_name
    string    **参数说明**：所属道路名称，比如高速名称。
    
    **取值范围**：长度不超过64，只允许汉字、字母、数字、以及_-等字符的组合。
  traffic_controller_devices.[N].link_id
    string    **参数说明**：信号机设备所属路段ID。
    
    **取值范围**：长度等于30，只允许大写字母、数字。
  traffic_controller_devices.[N].status
    string    **参数说明**：设备状态。
    
    **取值范围**：
    - ONLINE：在线
    - OFFLINE：离线
    - INITIAL：初始化
  traffic_controller_devices.[N].last_modified_time
    string    **参数说明**：最后修改的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  traffic_controller_devices.[N].created_time
    string    **参数说明**：创建的时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
  traffic_controller_devices.[N].last_online_time
    string    **参数说明**：最后的在线时间。格式：yyyy-MM-dd'T'HH:mm:ss'Z' 例如 2020-09-01T01:37:01Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "traffic_controller_devices": [
    {
      "created_time": "2022-01-06T09:30:24Z",
      "description": "test001",
      "ele": 116.741,
      "esn": "17598448011929637214623971962555",
      "installation_mode": "columnar",
      "last_modified_time": "2022-01-06T09:30:24Z",
      "last_online_time": null,
      "lat": 40.1234567,
      "link_id": "12345676",
      "lon": 116.1234567,
      "name": "TrafficController001",
      "pos_description": "K08",
      "road_name": "road1",
      "status": "INITIAL",
      "traffic_controller_id": "13229397084005974033576909202199"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
