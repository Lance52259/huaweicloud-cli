# ShowHistoryTrafficEvents

查询历史交通事件列表

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/history-traffic-events`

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
  --event_class
    optional    string    query    **参数说明**：事件的分类，event_type存在时，event_class必选。
    
    **取值范围**：
    
    - AbnormalTraffic：异常路况
    
    - AbnormalVehicle：异常车况
    
    - AdverseWeather：恶劣天气
    
    - TrafficSign：标志标牌
  --event_id
    optional    string    query    **参数说明**：事件id
  --event_source
    optional    string    query    **参数说明**：事件来源，默认值v2xServer。
    
    **取值范围**：
    
    - v2xServer：来源为通过Console下发的事件
    
    - detection：来源为边缘edge上报的RSI
    
    - rsu：来源为通过MQTT接入的RSU上报的RSI
  --event_type
    optional    string    query    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。
  --from_date
    optional    integer    query    **参数说明**：查询此时间后达到平台的消息，十位Unix时间戳，秒级，例如：1575446506。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
  --offset
    optional    integer    query    **参数说明**：分页查询时的页码。
  --to_date
    optional    integer    query    **参数说明**：查询此时间前达到平台的消息，十位Unix时间戳，秒级，例如：1576396905。
```

## 请求示例

1. 执行 `hcloud DRIS ShowHistoryTrafficEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS ShowHistoryTrafficEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "event_class": "value",
    "event_id": "value",
    "event_source": "value",
    "event_type": "value",
    "from_date": 1,
    "limit": 1,
    "offset": 1,
    "to_date": 1
  }
}
```

```bash
hcloud DRIS ShowHistoryTrafficEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：条件查询返回的总条数。
  events.[N].event_id
    string    **参数说明**：事件ID，由平台生成。
  events.[N].event_source_type
    string    **参数说明**：事件来源类型列表,支持事件来源。
    
    **取值范围**：
    
    - unknown：未知数据
    
    - police：警方数据
    
    - government：政府数据
    
    - meteorological：气象数据
    
    - internet：互联网数据
    
    - detection：检测器检测到的数据
    
    - v2xServer：平台上报数据
    
    - rsu：RSU上报数据
    
    - obu：车载终端上报数据
  events.[N].event_source_id
    string    **参数说明**：事件来源ID。
  events.[N].esn
    string    **参数说明**：设备编码。
    **取值范围**：长度不超过64，只允许字母、数字、以及_等字符的组合。
  events.[N].area_code
    integer    **参数说明**：区域码。
  events.[N].event_class
    string    **参数说明**：事件的分类。
    
    **取值范围**：
    
    - AbnormalTraffic：异常路况
    
    - AbnormalVehicle：异常车况
    
    - AdverseWeather：恶劣天气
    
    - TrafficSign：标志标牌
  events.[N].event_type
    integer    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。
  events.[N].cross_id
    string    **参数说明**：路口id，对应到一组雷视拟合设备，检测一个特定的路口或者路段。
  events.[N].event_description
    string    **参数说明**：交通事件描述。
  events.[N].event_level
    integer    **参数说明**：事件级别(1-5) 由低到高的事件严重程度。
  events.[N].event_params.{*}
    string    **参数说明**：事件参数，用户自定义。
  events.[N].event_position.lat
    object    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  events.[N].event_position.lon
    object    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  events.[N].event_position.ele
    object    **参数说明**：定义海拔高程，可选，单位为分米。
  events.[N].event_position_name
    string    **参数说明**：事件位置名称。
  events.[N].reference_paths.[N].active_path.[N].lat
    object    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  events.[N].reference_paths.[N].active_path.[N].lon
    object    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  events.[N].reference_paths.[N].active_path.[N].ele
    object    **参数说明**：定义海拔高程，可选，单位为分米。
  events.[N].reference_paths.[N].path_radius
    integer    **参数说明**：事件的影响区域半径，可选，单位为分米。用半径表示影响区域边界离中心线的垂直距离，反映该区域的宽度以覆盖实际路段。
  events.[N].note
    string    **参数说明**：用户备注信息。
  events.[N].event_status
    string    **参数说明**：事件的状态。
    
    **取值范围**：
    
    - Invalid：过期事件，事件发生的时间段在当前时间之前。
    
    - Active：活动事件，事件正在发生，当前时间处于事件发生时间段内。
    
    - Future：未来事件，在当前时间之后才会发生的事件。
  events.[N].event_confidence
    integer    **参数说明**：事件可信度。
  events.[N].event_ex_info.participants.[N].ptc_type
    string    **参数说明**：交通参与者的具体类型描述。
    
    **取值范围**：
    
    - unknown：未知
    
    - motor：机动车
    
    - non-motor：非机动车
    
    - pedestrian：行人
  events.[N].event_ex_info.participants.[N].plate_no
    string    **参数说明**：车牌号。
  events.[N].event_ex_info.participants.[N].speed
    integer    **参数说明**：对应车辆被检测到超速或者慢行时的速度小。单位为0.02米每秒。值为8191时代表无效数值。
  events.[N].event_ex_info.participants.[N].vehicle_class
    integer    **参数说明**：车辆类型。参考 [车辆基本类型参数说明](https://support.huaweicloud.com/api-v2x/v2x_04_0162.html)。
  events.[N].event_ex_info.participants.[N].gat_vehicle_class
    string    **参数说明**：机动车车辆类型。参考[机动车车辆类型](https://support.huaweicloud.com/api-v2x/v2x_04_0179.html)。
  events.[N].event_ex_info.participants.[N].track_id
    integer    **参数说明**：感知设备识别的id，具体表示为机动车轨迹ID。
  events.[N].event_ex_info.participants.[N].lane_no
    integer    **参数说明**：事件发生的所在车道
  events.[N].event_ex_info.participants.[N].target_rects.[N].camera_code
    string    **参数说明**：摄像头编码。
  events.[N].event_ex_info.participants.[N].target_rects.[N].camera_ip
    string    **参数说明**：摄像头IP地址。
  events.[N].event_ex_info.participants.[N].target_rects.[N].target_pos.left_top_x
    integer    **参数说明**：目标区域框左上X坐标。
  events.[N].event_ex_info.participants.[N].target_rects.[N].target_pos.left_top_y
    integer    **参数说明**：目标区域框左上Y坐标。
  events.[N].event_ex_info.participants.[N].target_rects.[N].target_pos.right_bottom_x
    integer    **参数说明**：目标区域框右下X坐标。
  events.[N].event_ex_info.participants.[N].target_rects.[N].target_pos.right_bottom_y
    integer    **参数说明**：目标区域框右下Y坐标。
  events.[N].event_ex_info.participants.[N].target_rects.[N].time_stamp_diff
    integer    **参数说明**：与SnapTime的时间差值：当前检测框所在相机的时间戳减去雷视拟合轨迹中的SnapTime的差值。
  events.[N].event_ex_info.congestion_info.level
    integer    **参数说明**：拥堵级别。
    
    **取值范围**：
    
    - 1：拥堵级别低，速度[25, 30) 单位：km/h
    
    - 2：拥堵级别中，速度[15，25) 单位：km/h
    
    - 3：拥堵级别高，速度[0, 15) 单位：km/h
  events.[N].event_ex_info.congestion_info.length
    integer    **参数说明**：拥堵长度，单位为米（m）。
  events.[N].event_ex_info.congestion_info.start_point.lat
    object    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  events.[N].event_ex_info.congestion_info.start_point.lon
    object    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  events.[N].event_ex_info.congestion_info.start_point.ele
    object    **参数说明**：定义海拔高程，可选，单位为分米。
  events.[N].event_ex_info.congestion_info.end_point.lat
    object    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  events.[N].event_ex_info.congestion_info.end_point.lon
    object    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  events.[N].event_ex_info.congestion_info.end_point.ele
    object    **参数说明**：定义海拔高程，可选，单位为分米。
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].laneid
    integer    **参数说明**：车道号。
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].level
    integer    **参数说明**：拥堵级别。
    
    **取值范围**：
    
    - 1：拥堵级别低，速度[25, 30) 单位：km/h
    
    - 2：拥堵级别中，速度[15，25) 单位：km/h
    
    - 3：拥堵级别高，速度[0, 15) 单位：km/h
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].length
    integer    **参数说明**：拥堵长度，单位为米（m）。
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].start_point.lat
    object    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].start_point.lon
    object    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].start_point.ele
    object    **参数说明**：定义海拔高程，可选，单位为分米。
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].end_point.lat
    object    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].end_point.lon
    object    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  events.[N].event_ex_info.congestion_info.congestion_lanes_info.[N].end_point.ele
    object    **参数说明**：定义海拔高程，可选，单位为分米。
  events.[N].rsu_id.[N]
    array<string>    **参数说明**：事件关联的rsuID。
  events.[N].start_time
    string    **参数说明**：事件的开始时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  events.[N].end_time
    string    **参数说明**：事件的结束时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
  events.[N].created_time
    string    **参数说明**：事件的创建时间。
    
    格式：yyyy-MM-dd''T''HH:mm:ss''Z''。
    
    例如 2020-09-01T01:37:01Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "events": [
    {
      "area_code": 568,
      "cross_id": 1111,
      "end_time": "2019-08-28T16:32:24Z",
      "esn": "2102312ETX10K7000037",
      "event_class": "AbnormalTraffic",
      "event_confidence": 1,
      "event_description": "交通事故",
      "event_ex_info": {
        "congestion_info": {
          "congestion_lanes_info": [
            {
              "end_point": {
                "ele": 1000,
                "lat": 40.1234567,
                "lon": 116.1234567
              },
              "laneid": 1,
              "length": 200,
              "level": 0,
              "start_point": {
                "ele": 1000,
                "lat": 40.1234567,
                "lon": 116.1234567
              }
            }
          ],
          "end_point": {
            "ele": 1000,
            "lat": 40.1234567,
            "lon": 116.1234567
          },
          "length": 200,
          "level": 0,
          "start_point": {
            "ele": 1000,
            "lat": 40.1234567,
            "lon": 116.1234567
          }
        },
        "participants": [
          {
            "gat_vehicle_class": "k33",
            "lane_no": 1,
            "plate_no": "粤B12345",
            "ptc_type": "unknown",
            "speed": 3000,
            "target_rects": [
              {
                "camera_code": "abcd",
                "camera_ip": "127.0.0.1",
                "target_pos": [
                  {
                    "left_top_x": 10,
                    "left_top_y": 10,
                    "right_bottom_x": 5,
                    "right_bottom_y": 5
                  }
                ],
                "time_stamp_diff": 1664507548437
              }
            ],
            "track_id": 123456789,
            "vehicle_class": 54
          }
        ]
      },
      "event_id": 11111,
      "event_level": 1,
      "event_params": {
        "speed": "60"
      },
      "event_position": {
        "ele": 1000,
        "lat": 40.1234567,
        "lon": 116.1234567
      },
      "event_position_name": "深圳深南大道",
      "event_source_id": 2,
      "event_source_type": "RSU",
      "event_status": "Invalid",
      "event_type": 100,
      "note": "交通事件信息",
      "reference_paths": [
        {
          "active_path": [
            {
              "ele": 1000,
              "lat": 40.1234567,
              "lon": 116.1234567
            }
          ],
          "path_radius": 100
        }
      ],
      "rsu_id": [
        "b58efc27-a6e5-4bca-9d12-c76ecfe3f102"
      ],
      "start_time": "2019-08-28T16:32:24Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
