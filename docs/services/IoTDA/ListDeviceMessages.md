# ListDeviceMessages

应用服务器可调用此接口查询平台下发给设备的消息，平台为每个设备默认最多保存20条消息，超过20条后， 后续的消息会替换下发最早的消息。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/devices/{{device_id}}/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
```

## 请求示例

1. 执行 `hcloud IoTDA ListDeviceMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListDeviceMessages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA ListDeviceMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_id
    string    设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
  messages.[N].message_id
    string    设备消息ID，用于唯一标识一条消息，在下发设备消息时由物联网平台分配获得。
  messages.[N].name
    string    消息名称,在下发消息时由用户指定。
  messages.[N].message
    object    消息内容。
  messages.[N].encoding
    string    消息内容编码格式，取值范围none|base64,默认值none, base64格式仅支持透传。
  messages.[N].payload_format
    string    有效负载格式，在消息内容编码格式为none时有效，取值范围standard|raw，默认值standard（平台封装的标准格式），取值为raw时直接将消息内容作为有效负载下发。
  messages.[N].topic
    string    消息topic
  messages.[N].properties.correlation_data
    string    **参数说明**：MQTT 5.0版本请求和响应模式中的相关数据，可选。用户可以通过该参数配置MQTT协议请求和响应模式中的相关数据。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  messages.[N].properties.response_topic
    string    **参数说明**：MQTT 5.0版本请求和响应模式中的响应主题，可选。用户可以通过该参数配置MQTT协议请求和响应模式中的响应主题。
    **取值范围**：长度不超过128, 只允许字母、数字、以及_-?=$#+/等字符的组合。
  messages.[N].properties.user_properties.[N].prop_key
    string    **参数说明**：用户自定义属性键。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  messages.[N].properties.user_properties.[N].prop_value
    string    **参数说明**：用户自定义属性值。
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_? '#().,&%@!-等字符的组合。
  messages.[N].status
    string    消息状态，包含PENDING，DELIVERED，FAILED和TIMEOUT，PENDING指设备不在线，消息被缓存起来，等设备上线之后下发； DELIVERED指消息发送成功；FAILED消息发送失败；TIMEOUT指消息在平台默认时间内（1天）还没有下发送给设备，则平台会将消息设置为超时，状态为TIMEOUT。
  messages.[N].error_info.error_code
    string    **参数说明**：异常信息错误码，包含IOTDA.014016和IOTDA.014112。IOTDA.014016表示设备不在线；IOTDA.014112表示设备没有订阅topic。
  messages.[N].error_info.error_msg
    string    **参数说明**：异常信息说明，包含设备不在线和设备没有订阅topic说明。
  messages.[N].created_time
    string    消息的创建时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  messages.[N].finished_time
    string    消息结束时间, "yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串，包含消息转换到DELIVERED和TIMEOUT两个状态的时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "messages": [
    {
      "created_time": "20151212T121212Z",
      "finished_time": "20151212T121212Z",
      "message": "string",
      "message_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
      "name": "message_name",
      "status": "PENDING",
      "topic": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
