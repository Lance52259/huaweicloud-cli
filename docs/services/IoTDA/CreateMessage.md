# CreateMessage

物联网平台可向设备下发消息，应用服务器可调用此接口向指定设备下发消息，以实现对设备的控制。应用将消息下发给平台后，平台返回应用响应结果，平台再将消息发送给设备。平台返回应用响应结果不一定是设备接收结果，建议用户应用通过订阅[[设备消息状态变更通知](https://support.huaweicloud.com/api-iothub/iot_06_v5_01203.html)](tag:hws)[[设备消息状态变更通知](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_01203.html)](tag:hws_hk)，订阅后平台会将设备接收结果推送给订阅的应用。
注意：
- 此接口适用于MQTT设备消息下发，暂不支持其他协议接入的设备消息下发。
- 此接口仅支持单个设备消息下发，如需多个设备消息下发，请参见 [[创建批量任务](https://support.huaweicloud.com/api-iothub/iot_06_v5_0045.html)](tag:hws)[[创建批量任务](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0045.html)](tag:hws_hk)。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/devices/{{device_id}}/messages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0121.html)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0121.html)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。
  --Stage-Auth-Token
    optional    string    header    Stage用户的Token, 仅提供给IoStage服务使用
  --device_id
    required    string    path    **参数说明**：下发消息的设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --message
    required    object    body    **参数说明**：消息内容，支持string和json格式。
  --encoding
    optional    string    body    **参数说明**：消息内容编码格式。默认值none。
    **取值范围**：
    - none 
    - base64
  --message_id
    optional    string    body    **参数说明**：消息id，由用户生成（推荐使用UUID），同一个设备下唯一， 如果用户填写的id在设备下不唯一， 则接口返回错误。
    **取值范围**：长度不超过100，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --name
    optional    string    body    **参数说明**：消息名称。
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --payload_format
    optional    string    body    **参数说明**：有效负载格式，在消息内容编码格式为none时有效。默认值standard（平台封装的标准格式）。
    **取值范围**：
    - standard 
    - raw：直接将消息内容作为有效负载下发。
  --properties.correlation_data
    optional    string    body    **参数说明**：MQTT 5.0版本请求和响应模式中的相关数据，可选。用户可以通过该参数配置MQTT协议请求和响应模式中的相关数据。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --properties.response_topic
    optional    string    body    **参数说明**：MQTT 5.0版本请求和响应模式中的响应主题，可选。用户可以通过该参数配置MQTT协议请求和响应模式中的响应主题。
    **取值范围**：长度不超过128, 只允许字母、数字、以及_-?=$#+/等字符的组合。
  --properties.user_properties.[N].prop_key
    optional    string    body    **参数说明**：用户自定义属性键。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --properties.user_properties.[N].prop_value
    optional    string    body    **参数说明**：用户自定义属性值。
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_? '#().,&%@!-等字符的组合。
  --topic
    optional    string    body    **参数说明**：消息下行到设备的自定义topic后缀, 可选， 仅适用于MQTT协议接入的设备。 用户只能填写在租户产品界面配置的topic, 否则会校验不通过。 平台给消息topic添加的前缀为$oc/devices/{device_id}/user/， 用户可以在前缀的基础上增加自定义部分， 如增加messageDown，则平台拼接前缀后完整的topic为 $oc/devices/{device_id}/user/messageDown，其中device_id以实际设备的网关id替代。 如果用户指定该topic，消息会通过该topic下行到设备，如果用户不指定， 则消息通过系统默认的topic下行到设备,系统默认的topic格式为： $oc/devices/{device_id}/sys/messages/down。此字段与topic_full_name字段只可填写一个。
  --topic_full_name
    optional    string    body    **参数说明**：消息下行到设备的完整topic名称, 可选。用户需要下发用户自定义的topic给设备时，可以使用该参数指定完整的topic名称，物联网平台不校验该topic是否在平台定义，直接透传给设备。设备需要提前订阅该topic。此字段与topic字段只可填写一个。
  --ttl
    optional    integer    body    **参数说明**：下发消息在平台缓存的老化时间，时间单位是分钟，默认值1440；ttl参数数值必须是5的倍数，即以5分钟为粒度；指定为0时表示不缓存消息，最大缓存时间1440分钟，即缓存一天
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateMessage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "encoding": "none",
    "message": "HelloWorld",
    "message_id": "99b32da9-cd17-4cdf-a286-f6e849cbc364",
    "name": "messageName",
    "payload_format": "standard",
    "properties": {
      "correlation_data": "d4922d8a-6c8e-4396-852c-164aefa6638q",
      "response_topic": "/device/message/response",
      "user_properties": [
        {
          "prop_key": "propKey1",
          "prop_value": "propValue1"
        }
      ]
    },
    "topic": "messageDown",
    "topic_full_name": "/device/message/down",
    "ttl": 1440
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  message_id
    string    消息id，由用户生成（推荐使用UUID），同一个设备下唯一， 如果用户不填写，则由物联网平台生成。
  result.status
    string    消息状态, PENDING，DELIVERED，FAILED和TIMEOUT。如果设备不在线，则平台缓存消息，并且返回PENDING，等设备数据上报之后再下发；如果设备在线，则消息直接进行下发，下发成功后接口返回DELIVERED，失败返回FAILED；如果消息在平台默认时间内（1天）还没有下发给设备，则平台会将消息设置为超时，状态为TIMEOUT。另外应用可以订阅消息的执行结果，平台会将消息结果推送给订阅的应用。
  result.created_time
    string    消息的创建时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  result.finished_time
    string    消息结束时间, "yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串，包含消息转换到DELIVERED，FAILED和TIMEOUT状态的时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "message_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "result": {
    "created_time": "20151212T121212Z",
    "finished_time": "20151212T121213Z",
    "status": "PENDING"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
