# SendImmediateEvent

创建即时交通事件，平台分发即时交通事件给目标设备的接口。事件一旦创建便会立即下发且只会下发一次。

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/immediate-event`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    "**参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和横杠（-）的组合，长度36。"
  --immediate_event.event_class
    required    string    body    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。当填写event_type时，event_class为必选。
  --immediate_event.event_position.lat
    required    number    body    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  --immediate_event.event_position.lon
    required    number    body    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  --immediate_event.event_source
    required    string    body    **参数说明**：事件来源类型列表,支持事件来源。
    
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
  --immediate_event.event_type
    required    integer    body    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。
  --immediate_event.time_stamp
    required    string    body    **参数说明**：事件发生时间，毫秒级。
    
    格式：yyyy-MM-dd''T''HH:mm:ss.SSS''Z''
    
    例如 2015-12-12T12:12:12.356Z。
  --immediate_event.event_confidence
    optional    integer    body    **参数说明**：道路交通事件的信息来源提供的事件置信度水平，帮助接收端判断是否相信该事件信息，可选。
  --immediate_event.event_description
    optional    string    body    **参数说明**：事件的文本描述信息,可自行扩展需传递的信息。
  --immediate_event.event_position.ele
    optional    number    body    **参数说明**：定义海拔高程，可选，单位为分米。
  --immediate_event.event_priority
    optional    integer    body    **参数说明**：事件优先级，0-7，数字越大，级别越高。
  --immediate_event.event_radius
    optional    integer    body    **参数说明**：事件的发生区域半径，单位为分米。
  --immediate_event.event_source_id
    optional    string    body    **参数说明**：事件来源的ID，由用户自定义。
  --immediate_event.reference_paths.[N].active_path.[N].ele
    optional    number    body    **参数说明**：定义海拔高程，可选，单位为分米。
  --immediate_event.reference_paths.[N].active_path.[N].lat
    optional    number    body    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  --immediate_event.reference_paths.[N].active_path.[N].lon
    optional    number    body    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  --immediate_event.reference_paths.[N].path_radius
    optional    integer    body    **参数说明**：事件的影响区域半径，可选，单位为分米。用半径表示影响区域边界离中心线的垂直距离，反映该区域的宽度以覆盖实际路段。
  --send_config.channel.by_lte_pc5
    optional    boolean    body    **参数说明**：LTE-PC5传输通道。若通过LTE-PC5传输通道下发事件，该字段为true。
  --send_config.channel.by_lte_uu
    optional    boolean    body    **参数说明**：LTE-Uu的传输通道。若通过LTE-Uu的传输通道下发事件，该字段为true。
  --send_config.target_list.target_obu_ids.[N]
    optional    array<string>    body    **参数说明**：通过LTE-Uu的传输通道（by_lte_uu参数值为true）下发的obu id列表。注意obu id列表不能为空。
  --send_config.target_list.target_rsu_ids.[N]
    optional    array<string>    body    **参数说明**：通过LTE-PC5传输通道（by_lte_pc5参数值为true）下发的rsu id列表。如果rsu id列表为空，则匹配事件范围内的在线rsu进行下发。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRIS SendImmediateEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS SendImmediateEvent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "immediate_event": {
      "event_class": "traffic sign",
      "event_confidence": 100,
      "event_description": "0123456789",
      "event_position": {
        "ele": 1000,
        "lat": 40.1234567,
        "lon": 116.1234567
      },
      "event_priority": 3,
      "event_radius": 1000,
      "event_source": "internet",
      "event_source_id": "0123456789",
      "event_type": 39,
      "reference_paths": [
        {
          "active_path": [
            {
              "ele": 1000,
              "lat": 40.1234567,
              "lon": 116.1234567
            }
          ],
          "path_radius": 1000
        }
      ],
      "time_stamp": "2015-12-12T12:12:12.356Z"
    },
    "send_config": {
      "channel": {
        "by_lte_pc5": true,
        "by_lte_uu": true
      },
      "target_list": {
        "target_obu_ids": [
          {}
        ],
        "target_rsu_ids": [
          {}
        ]
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRIS SendImmediateEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  event_id
    string    **参数说明**：即时事件ID。
  send_config.channel.by_lte_pc5
    boolean    **参数说明**：LTE-PC5传输通道。若通过LTE-PC5传输通道下发事件，该字段为true。
  send_config.channel.by_lte_uu
    boolean    **参数说明**：LTE-Uu的传输通道。若通过LTE-Uu的传输通道下发事件，该字段为true。
  send_config.target_list.target_rsu_ids.[N]
    array<string>    **参数说明**：通过LTE-PC5传输通道（by_lte_pc5参数值为true）下发的rsu id列表。如果rsu id列表为空，则匹配事件范围内的在线rsu进行下发。
  send_config.target_list.target_obu_ids.[N]
    array<string>    **参数说明**：通过LTE-Uu的传输通道（by_lte_uu参数值为true）下发的obu id列表。注意obu id列表不能为空。
  immediate_event.time_stamp
    string    **参数说明**：事件发生时间，毫秒级。
    
    格式：yyyy-MM-dd''T''HH:mm:ss.SSS''Z''
    
    例如 2015-12-12T12:12:12.356Z。
  immediate_event.event_class
    string    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件。当填写event_type时，event_class为必选。
  immediate_event.event_type
    integer    **参数说明**：事件类型，参照附录[《国标交通事件及标志列表》](https://support.huaweicloud.com/api-v2x/v2x_04_0101.html)文件
  immediate_event.event_source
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
  immediate_event.event_source_id
    string    **参数说明**：事件来源的ID，由用户自定义。
  immediate_event.event_confidence
    integer    **参数说明**：道路交通事件的信息来源提供的事件置信度水平，帮助接收端判断是否相信该事件信息，可选。
  immediate_event.event_position.lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  immediate_event.event_position.lon
    number    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  immediate_event.event_position.ele
    number    **参数说明**：定义海拔高程，可选，单位为分米。
  immediate_event.event_radius
    integer    **参数说明**：事件的发生区域半径，单位为分米。
  immediate_event.event_description
    string    **参数说明**：事件的文本描述信息,可自行扩展需传递的信息。
  immediate_event.event_priority
    integer    **参数说明**：事件优先级，0-7，数字越大，级别越高。
  immediate_event.reference_paths.[N].active_path.[N].lat
    number    **参数说明**：定义纬度数值，北纬为正，南纬为负，单位°，精度小数点后7位。
  immediate_event.reference_paths.[N].active_path.[N].lon
    number    **参数说明**：定义经度数值。东经为正，西经为负，单位°，精度小数点后7位。
  immediate_event.reference_paths.[N].active_path.[N].ele
    number    **参数说明**：定义海拔高程，可选，单位为分米。
  immediate_event.reference_paths.[N].path_radius
    integer    **参数说明**：事件的影响区域半径，可选，单位为分米。用半径表示影响区域边界离中心线的垂直距离，反映该区域的宽度以覆盖实际路段。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "immediate_event": {
    "event_class": "traffic sign",
    "event_confidence": 100,
    "event_description": "0123456789",
    "event_position": {
      "ele": 1000,
      "lat": 40.1234567,
      "lon": 116.1234567
    },
    "event_priority": 3,
    "event_radius": 1000,
    "event_source": "internet",
    "event_source_id": "0123456789",
    "event_type": 39,
    "reference_paths": [
      {
        "active_path": [
          {
            "ele": 1000,
            "lat": 40.1234567,
            "lon": 116.1234567
          },
          {
            "ele": 1000,
            "lat": 50.1234567,
            "lon": 136.1234567
          }
        ],
        "path_radius": 1000
      }
    ],
    "time_stamp": "2015-12-12T12:12:12.356Z"
  },
  "send_config": {
    "channel": {
      "by_lte_pc5": false,
      "by_lte_uu": false
    },
    "target_list": {
      "target_obu_ids": [
        "obu0123456789"
      ],
      "target_rsu_ids": [
        "rsu0123456789"
      ]
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
