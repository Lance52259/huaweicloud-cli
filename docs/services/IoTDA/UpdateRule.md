# UpdateRule

应用服务器可调用此接口修改物联网平台中指定规则的配置。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/rules/{{rule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --rule_id
    required    string    path    **参数说明**：规则ID，用于唯一标识一条规则，在创建规则时由物联网平台分配获得。
    **取值范围**：长度不超过32，只允许字母、数字的组合。
  --actions.[N].type
    required    string    body    **参数说明**：规则动作的类型，端侧执行只支持下发设备命令消息类型。
    **取值范围**：
    - DEVICE_CMD：下发设备命令消息类型。
    - SMN_FORWARDING：发送SMN消息类型。
    - DEVICE_ALARM：上报设备告警消息类型。当选择该类型时，condition中必须有DEVICE_DATA条件类型。该类型动作只能唯一。
  --name
    required    string    body    **参数说明**：规则名称。
  --rule_type
    required    string    body    **参数说明**：规则的类型。
    **取值范围**：
    - DEVICE_LINKAGE：云端联动规则。 
    - DEVICE_SIDE：端侧规则。
  --actions.[N].device_alarm.alarm_status
    optional    string    body    **参数说明**：告警状态。
    **取值范围**：
    - fault：上报告警。
    - recovery：恢复告警。
  --actions.[N].device_alarm.description
    optional    string    body    **参数说明**：告警的描述信息。
  --actions.[N].device_alarm.dimension
    optional    string    body    **参数说明**：告警维度，与告警名称和告警级别组合起来共同标识一条告警，默认不携带该字段为用户维度告警，支持设备维度和资源空间维度告警。
    **取值范围**：
    - device：设备维度。
    - app：资源空间维度。
  --actions.[N].device_alarm.name
    optional    string    body    **参数说明**：告警名称。
  --actions.[N].device_alarm.severity
    optional    string    body    **参数说明**：告警级别。
    **取值范围**：warning（警告）、minor（一般）、major（严重）和critical（致命）。
  --actions.[N].device_command.cmd.buffer_timeout
    optional    integer    body    **参数说明**：设备命令的缓存时间，单位为秒，表示物联网平台在把命令下发给设备前缓存命令的有效时间，超过这个时间后命令将不再下发，默认值为172800s（48小时）。
    如果buffer_timeout设置为0，则无论物联网平台上设置的命令下发模式是什么，该命令都会立即下发给设备。
  --actions.[N].device_command.cmd.command_body
    optional    object    body    **参数说明**：设备命令参数，Json格式。
    使用LWM2M协议设备命令示例：{"value":"1"}，里面是一个个键值对，每个键都是产品模型中命令的参数名（paraName）。
    使用MQTT协议设备命令示例：{"header": {"mode": "ACK","from": "/users/testUser","method": "SET_TEMPERATURE_READ_PERIOD","to":"/devices/{device_id}/services/{service_id}"},"body": {"value" : "1"}}。
    - mode：必选，设备收到命令后是否需要回复确认消息，默认为ACK模式。ACK表示需要回复确认消息，NOACK表示不需要回复确认消息，其它值无效。
    - from：可选，命令发送方的地址。App发起请求时格式为/users/{userId} ，应用服务器发起请求时格式为/{serviceName}，物联网平台发起请求时格式为/cloud/{serviceName}。
    - to：可选，命令接收方的地址，格式为/devices/{device_id}/services/{service_id}。
    - method：可选，产品模型中定义的命令名称。
    - body：可选，命令的消息体，里面是一个个键值对，每个键都是产品模型中命令的参数名（paraName）。具体格式需要应用和设备约定。
  --actions.[N].device_command.cmd.command_name
    optional    string    body    **参数说明**：设备命令名称，在设备关联的产品模型中定义。
  --actions.[N].device_command.cmd.mode
    optional    string    body    **参数说明**：设备命令的下发模式，仅当buffer_timeout的值大于0时有效。
    - ACTIVE：主动模式，物联网平台主动将命令下发给设备。
    - PASSIVE：被动模式，物联网平台创建设备命令后，会直接缓存命令。等到设备再次上线或者上报上一条命令的执行结果后才下发命令。
  --actions.[N].device_command.cmd.response_timeout
    optional    integer    body    **参数说明**：命令响应的有效时间，单位为秒，表示设备接收到命令后，在response_timeout时间内响应有效，超过这个时间未收到命令的响应，则认为命令响应超时，默认值为1800s。
  --actions.[N].device_command.cmd.service_id
    optional    string    body    **参数说明**：设备命令所属的设备服务ID，在设备关联的产品模型中定义。
  --actions.[N].device_command.device_id
    optional    string    body    **参数说明**：下发命令的设备ID。
    - 当创建设备数据规则时，若device_id为空，则命令下发给触发条件的设备。 
    - 当创建定时规则时，不允许为空。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --actions.[N].smn_forwarding.message_content
    optional    string    body    **参数说明**：短信或邮件的内容。
  --actions.[N].smn_forwarding.message_template_name
    optional    string    body    **参数说明**：SMN服务对应的模板名称。
  --actions.[N].smn_forwarding.message_title
    optional    string    body    **参数说明**：短信或邮件的主题。最大长度支持UTF-8编码后的521个字节。
  --actions.[N].smn_forwarding.project_id
    optional    string    body    **参数说明**：SMN服务对应的projectId信息。
  --actions.[N].smn_forwarding.region_name
    optional    string    body    **参数说明**：SMN服务对应的region区域。
  --actions.[N].smn_forwarding.theme_name
    optional    string    body    **参数说明**：SMN服务对应的主题名称。
  --actions.[N].smn_forwarding.topic_urn
    optional    string    body    **参数说明**：SMN服务对应的topic的主题URN。
  --app_id
    optional    string    body    **参数说明**：资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的规则归属到哪个资源空间下，否则创建的规则将会归属到[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --condition_group.conditions.[N].daily_timer_condition.days_of_week
    optional    string    body    **参数说明**：星期列表，以逗号分隔。1代表周日，2代表周一，依次类推，默认为每天。
  --condition_group.conditions.[N].daily_timer_condition.time
    optional    string    body    **参数说明**：规则触发的时间，格式：HH:MM。
  --condition_group.conditions.[N].device_linkage_status_condition.device_id
    optional    string    body    **参数说明**：设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。存在该参数时设备状态触发根据指定设备触发，该参数值和product_id不能同时为空。如果该参数和product_id同时存在时，以该参数值对应的设备进行条件过滤。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --condition_group.conditions.[N].device_linkage_status_condition.duration
    optional    integer    body    **持续时长**：设备状态持续时长，取值范围: 0-60(分钟)。
  --condition_group.conditions.[N].device_linkage_status_condition.product_id
    optional    string    body    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。存在该参数且device_id为空时设备状态触发匹配该产品下所有设备触发，该参数值和device_id不能同时为空。
  --condition_group.conditions.[N].device_linkage_status_condition.status_list.[N]
    optional    array<string>    body    **参数说明**：状态列表，设备状态条件携带该参数。
    **取值范围**：
    - ONLINE：设备上线
    - OFFLINE：设备下线
  --condition_group.conditions.[N].device_property_condition.device_id
    optional    string    body    **参数说明**：设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。存在该参数时设备属性触发根据指定设备触发，该参数值和product_id不能同时为空。如果该参数和product_id同时存在时，以该参数值对应的设备进行条件过滤。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --condition_group.conditions.[N].device_property_condition.filters.[N].in_values.[N]
    optional    array<string>    body    **参数说明**：当operator为in时该字段必填，使用该字段传递比较表达式右值，上限为20个。
  --condition_group.conditions.[N].device_property_condition.filters.[N].operator
    optional    string    body    **参数说明**：数据比较的操作符。
    **取值范围**：当前支持的操作符有：>，<，>=，<=，=，in:表示在指定值中匹配和between:表示数值区间。
  --condition_group.conditions.[N].device_property_condition.filters.[N].path
    optional    string    body    **参数说明**：设备属性的路径信息，格式：service_id/DataProperty，例如门磁状态为“DoorWindow/status”。
  --condition_group.conditions.[N].device_property_condition.filters.[N].strategy.event_valid_time
    optional    integer    body    **参数说明**：设备数据的有效时间，单位为秒，设备数据的产生时间以上报数据中的eventTime为基准。
  --condition_group.conditions.[N].device_property_condition.filters.[N].strategy.trigger
    optional    string    body    **参数说明**：规则条件触发的判断策略，默认为pulse。
    **取值范围**：
    - pulse：设备上报的数据满足条件则触发，不判断上一次上报的数据。
    - reverse：设备上一次上报的数据不满足条件，本次上报的数据满足条件则触发。
  --condition_group.conditions.[N].device_property_condition.filters.[N].value
    optional    string    body    **参数说明**：数据比较表达式的右值。与数据比较操作符between联用时，右值表示最小值和最大值，用逗号隔开，如“20,30”表示大于等于20小于30。
  --condition_group.conditions.[N].device_property_condition.product_id
    optional    string    body    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。存在该参数且device_id为空时设备属性触发匹配该产品下所有设备触发，该参数值和device_id不能同时为空。
  --condition_group.conditions.[N].simple_timer_condition.repeat_count
    optional    integer    body    **参数说明**：规则触发的重复次数。
  --condition_group.conditions.[N].simple_timer_condition.repeat_interval
    optional    integer    body    **参数说明**：规则触发的重复时间间隔，单位为秒。
  --condition_group.conditions.[N].simple_timer_condition.start_time
    optional    string    body    **参数说明**：规则触发的开始时间，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'。
  --condition_group.conditions.[N].type
    optional    string    body    **参数说明**：规则条件的类型。
    **取值范围**：
    - DEVICE_DATA：设备属性数据类型条件。
    - SIMPLE_TIMER：简单定时类型条件。
    - DAILY_TIMER：每日定时类型条件。
    - DEVICE_LINKAGE_STATUS：设备状态类型条件。
  --condition_group.logic
    optional    string    body    **参数说明**：规则条件列表中多个条件之间的逻辑关系，默认值：and。
    **取值范围**：
    - and：逻辑且。
    - or：逻辑或。
  --condition_group.time_range.days_of_week
    optional    string    body    **参数说明**：星期列表，以逗号分隔。1代表周日，2代表周一，依次类推，默认为每天。星期列表中的日期为开始时间的日期。
  --condition_group.time_range.end_time
    optional    string    body    **参数说明**：规则条件触发的结束时间，格式：HH:mm。若结束时间与开始时间一致，则时间为全天。
  --condition_group.time_range.start_time
    optional    string    body    **参数说明**：规则条件触发的开始时间，格式：HH:mm。
  --description
    optional    string    body    **参数说明**：规则的描述信息。
  --device_side.device_ids.[N]
    optional    array<string>    body    **参数说明**：端侧执行下发的目标设备ID列表。设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
  --status
    optional    string    body    **参数说明**：规则的状态，默认值：active。
    **取值范围**：
    - active：激活。
    - inactive：未激活。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA UpdateRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actions": [
      {
        "device_alarm": {
          "alarm_status": "fault",
          "description": "****设备属性异常。",
          "dimension": "device",
          "name": "设备属性异常",
          "severity": "warning"
        },
        "device_command": {
          "cmd": {
            "buffer_timeout": 0,
            "command_body": {
              "value": 0
            },
            "command_name": "SET_LIGHT_SWITCH",
            "mode": "string",
            "response_timeout": 1800,
            "service_id": "Switch"
          },
          "device_id": "3a9e52d9-3ebf-4985-89e9-6d2396748a2f"
        },
        "smn_forwarding": {
          "message_content": "message_content",
          "message_template_name": "message_template_name",
          "message_title": "message_title",
          "project_id": "project_id",
          "region_name": "region_name",
          "theme_name": "theme_name",
          "topic_urn": "topic_urn"
        },
        "type": "DEVICE_CMD"
      }
    ],
    "app_id": "string",
    "condition_group": {
      "conditions": [
        {
          "daily_timer_condition": {
            "days_of_week": "2,3,4,5,6",
            "time": "07:00"
          },
          "device_linkage_status_condition": {
            "device_id": "07b69d78-c716-4be6-9545-869920738397",
            "duration": 0,
            "product_id": "074abacf-cdb1-4f52-8c88-5864e50d332c",
            "status_list": [
              {}
            ]
          },
          "device_property_condition": {
            "device_id": "07b69d78-c716-4be6-9545-869920738397",
            "filters": [
              {
                "in_values": [
                  {}
                ],
                "operator": "\u003c",
                "path": "StreetLight/visibility",
                "strategy": {
                  "event_valid_time": 300,
                  "trigger": "reverse"
                },
                "value": "30"
              }
            ],
            "product_id": "074abacf-cdb1-4f52-8c88-5864e50d332c"
          },
          "simple_timer_condition": {
            "repeat_count": 1,
            "repeat_interval": 1,
            "start_time": "20190122T141500Z"
          },
          "type": "DEVICE_DATA"
        }
      ],
      "logic": "or",
      "time_range": {
        "days_of_week": "2,3,4,5,6",
        "end_time": "23:00",
        "start_time": "18:00"
      }
    },
    "description": "string",
    "device_side": {
      "device_ids": [
        {}
      ]
    },
    "name": "openLight",
    "rule_type": "DEVICE_LINKAGE",
    "status": "string"
  },
  "path": {
    "project_id": "value",
    "rule_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA UpdateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_id
    string    规则id。
  name
    string    规则名称。
  description
    string    规则的描述信息。
  condition_group.conditions.[N].type
    string    **参数说明**：规则条件的类型。
    **取值范围**：
    - DEVICE_DATA：设备属性数据类型条件。
    - SIMPLE_TIMER：简单定时类型条件。
    - DAILY_TIMER：每日定时类型条件。
    - DEVICE_LINKAGE_STATUS：设备状态类型条件。
  condition_group.conditions.[N].device_property_condition.device_id
    string    **参数说明**：设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。存在该参数时设备属性触发根据指定设备触发，该参数值和product_id不能同时为空。如果该参数和product_id同时存在时，以该参数值对应的设备进行条件过滤。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  condition_group.conditions.[N].device_property_condition.product_id
    string    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。存在该参数且device_id为空时设备属性触发匹配该产品下所有设备触发，该参数值和device_id不能同时为空。
  condition_group.conditions.[N].device_property_condition.filters.[N].path
    string    **参数说明**：设备属性的路径信息，格式：service_id/DataProperty，例如门磁状态为“DoorWindow/status”。
  condition_group.conditions.[N].device_property_condition.filters.[N].operator
    string    **参数说明**：数据比较的操作符。
    **取值范围**：当前支持的操作符有：>，<，>=，<=，=，in:表示在指定值中匹配和between:表示数值区间。
  condition_group.conditions.[N].device_property_condition.filters.[N].value
    string    **参数说明**：数据比较表达式的右值。与数据比较操作符between联用时，右值表示最小值和最大值，用逗号隔开，如“20,30”表示大于等于20小于30。
  condition_group.conditions.[N].device_property_condition.filters.[N].in_values.[N]
    array<string>    **参数说明**：当operator为in时该字段必填，使用该字段传递比较表达式右值，上限为20个。
  condition_group.conditions.[N].device_property_condition.filters.[N].strategy.trigger
    string    **参数说明**：规则条件触发的判断策略，默认为pulse。
    **取值范围**：
    - pulse：设备上报的数据满足条件则触发，不判断上一次上报的数据。
    - reverse：设备上一次上报的数据不满足条件，本次上报的数据满足条件则触发。
  condition_group.conditions.[N].device_property_condition.filters.[N].strategy.event_valid_time
    integer    **参数说明**：设备数据的有效时间，单位为秒，设备数据的产生时间以上报数据中的eventTime为基准。
  condition_group.conditions.[N].simple_timer_condition.start_time
    string    **参数说明**：规则触发的开始时间，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'。
  condition_group.conditions.[N].simple_timer_condition.repeat_interval
    integer    **参数说明**：规则触发的重复时间间隔，单位为秒。
  condition_group.conditions.[N].simple_timer_condition.repeat_count
    integer    **参数说明**：规则触发的重复次数。
  condition_group.conditions.[N].daily_timer_condition.time
    string    **参数说明**：规则触发的时间，格式：HH:MM。
  condition_group.conditions.[N].daily_timer_condition.days_of_week
    string    **参数说明**：星期列表，以逗号分隔。1代表周日，2代表周一，依次类推，默认为每天。
  condition_group.conditions.[N].device_linkage_status_condition.device_id
    string    **参数说明**：设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。存在该参数时设备状态触发根据指定设备触发，该参数值和product_id不能同时为空。如果该参数和product_id同时存在时，以该参数值对应的设备进行条件过滤。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  condition_group.conditions.[N].device_linkage_status_condition.product_id
    string    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。存在该参数且device_id为空时设备状态触发匹配该产品下所有设备触发，该参数值和device_id不能同时为空。
  condition_group.conditions.[N].device_linkage_status_condition.status_list.[N]
    array<string>    **参数说明**：状态列表，设备状态条件携带该参数。
    **取值范围**：
    - ONLINE：设备上线
    - OFFLINE：设备下线
  condition_group.conditions.[N].device_linkage_status_condition.duration
    integer    **持续时长**：设备状态持续时长，取值范围: 0-60(分钟)。
  condition_group.logic
    string    **参数说明**：规则条件列表中多个条件之间的逻辑关系，默认值：and。
    **取值范围**：
    - and：逻辑且。
    - or：逻辑或。
  condition_group.time_range.start_time
    string    **参数说明**：规则条件触发的开始时间，格式：HH:mm。
  condition_group.time_range.end_time
    string    **参数说明**：规则条件触发的结束时间，格式：HH:mm。若结束时间与开始时间一致，则时间为全天。
  condition_group.time_range.days_of_week
    string    **参数说明**：星期列表，以逗号分隔。1代表周日，2代表周一，依次类推，默认为每天。星期列表中的日期为开始时间的日期。
  actions.[N].type
    string    **参数说明**：规则动作的类型，端侧执行只支持下发设备命令消息类型。
    **取值范围**：
    - DEVICE_CMD：下发设备命令消息类型。
    - SMN_FORWARDING：发送SMN消息类型。
    - DEVICE_ALARM：上报设备告警消息类型。当选择该类型时，condition中必须有DEVICE_DATA条件类型。该类型动作只能唯一。
  actions.[N].device_command.device_id
    string    **参数说明**：下发命令的设备ID。
    - 当创建设备数据规则时，若device_id为空，则命令下发给触发条件的设备。 
    - 当创建定时规则时，不允许为空。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  actions.[N].device_command.cmd.command_name
    string    **参数说明**：设备命令名称，在设备关联的产品模型中定义。
  actions.[N].device_command.cmd.command_body
    object    **参数说明**：设备命令参数，Json格式。
    使用LWM2M协议设备命令示例：{"value":"1"}，里面是一个个键值对，每个键都是产品模型中命令的参数名（paraName）。
    使用MQTT协议设备命令示例：{"header": {"mode": "ACK","from": "/users/testUser","method": "SET_TEMPERATURE_READ_PERIOD","to":"/devices/{device_id}/services/{service_id}"},"body": {"value" : "1"}}。
    - mode：必选，设备收到命令后是否需要回复确认消息，默认为ACK模式。ACK表示需要回复确认消息，NOACK表示不需要回复确认消息，其它值无效。
    - from：可选，命令发送方的地址。App发起请求时格式为/users/{userId} ，应用服务器发起请求时格式为/{serviceName}，物联网平台发起请求时格式为/cloud/{serviceName}。
    - to：可选，命令接收方的地址，格式为/devices/{device_id}/services/{service_id}。
    - method：可选，产品模型中定义的命令名称。
    - body：可选，命令的消息体，里面是一个个键值对，每个键都是产品模型中命令的参数名（paraName）。具体格式需要应用和设备约定。
  actions.[N].device_command.cmd.service_id
    string    **参数说明**：设备命令所属的设备服务ID，在设备关联的产品模型中定义。
  actions.[N].device_command.cmd.buffer_timeout
    integer    **参数说明**：设备命令的缓存时间，单位为秒，表示物联网平台在把命令下发给设备前缓存命令的有效时间，超过这个时间后命令将不再下发，默认值为172800s（48小时）。
    如果buffer_timeout设置为0，则无论物联网平台上设置的命令下发模式是什么，该命令都会立即下发给设备。
  actions.[N].device_command.cmd.response_timeout
    integer    **参数说明**：命令响应的有效时间，单位为秒，表示设备接收到命令后，在response_timeout时间内响应有效，超过这个时间未收到命令的响应，则认为命令响应超时，默认值为1800s。
  actions.[N].device_command.cmd.mode
    string    **参数说明**：设备命令的下发模式，仅当buffer_timeout的值大于0时有效。
    - ACTIVE：主动模式，物联网平台主动将命令下发给设备。
    - PASSIVE：被动模式，物联网平台创建设备命令后，会直接缓存命令。等到设备再次上线或者上报上一条命令的执行结果后才下发命令。
  actions.[N].smn_forwarding.region_name
    string    **参数说明**：SMN服务对应的region区域。
  actions.[N].smn_forwarding.project_id
    string    **参数说明**：SMN服务对应的projectId信息。
  actions.[N].smn_forwarding.theme_name
    string    **参数说明**：SMN服务对应的主题名称。
  actions.[N].smn_forwarding.topic_urn
    string    **参数说明**：SMN服务对应的topic的主题URN。
  actions.[N].smn_forwarding.message_content
    string    **参数说明**：短信或邮件的内容。
  actions.[N].smn_forwarding.message_template_name
    string    **参数说明**：SMN服务对应的模板名称。
  actions.[N].smn_forwarding.message_title
    string    **参数说明**：短信或邮件的主题。最大长度支持UTF-8编码后的521个字节。
  actions.[N].device_alarm.name
    string    **参数说明**：告警名称。
  actions.[N].device_alarm.alarm_status
    string    **参数说明**：告警状态。
    **取值范围**：
    - fault：上报告警。
    - recovery：恢复告警。
  actions.[N].device_alarm.severity
    string    **参数说明**：告警级别。
    **取值范围**：warning（警告）、minor（一般）、major（严重）和critical（致命）。
  actions.[N].device_alarm.dimension
    string    **参数说明**：告警维度，与告警名称和告警级别组合起来共同标识一条告警，默认不携带该字段为用户维度告警，支持设备维度和资源空间维度告警。
    **取值范围**：
    - device：设备维度。
    - app：资源空间维度。
  actions.[N].device_alarm.description
    string    **参数说明**：告警的描述信息。
  rule_type
    string    规则的类型
    - DEVICE_LINKAGE：云端联动规则。
    - DEVICE_SIDE：端侧规则。
  status
    string    规则的状态，默认值：active。
    - active：激活。
    - inactive：未激活。
  app_id
    string    资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的规则归属到哪个资源空间下，否则创建的规则将会归属到[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下。
  edge_node_ids.[N]
    array<string>    归属边缘侧节点设备ID列表。
  last_update_time
    string    规则最后更新时间，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'。
  device_side.device_ids.[N]
    array<string>    **参数说明**：端侧执行下发的目标设备ID列表。设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "device_command": {
        "cmd": {
          "buffer_timeout": 0,
          "command_body": {
            "value": 0
          },
          "command_name": "SET_LIGHT_SWITCH",
          "response_timeout": 1800,
          "service_id": "Switch"
        },
        "device_id": "3a9e52d9-3ebf-4985-89e9-6d2396748a2f"
      },
      "type": "DEVICE_CMD"
    }
  ],
  "app_id": "9562bf8541e44361b6ae3a7e9fbe1144",
  "condition_group": {
    "conditions": [
      {
        "device_property_condition": {
          "device_id": "07b69d78-c716-4be6-9545-869920738397",
          "filters": [
            {
              "operator": "\u003c",
              "path": "StreetLight/visibility",
              "strategy": {
                "event_valid_time": 300,
                "trigger": "reverse"
              },
              "value": "30"
            }
          ]
        },
        "type": "DEVICE_DATA"
      }
    ],
    "logic": "and"
  },
  "last_update_time": "20221017T025425Z",
  "name": "openLight",
  "rule_id": "5eb3628d017d9105d0cf9aec",
  "rule_type": "DEVICE_LINKAGE",
  "status": "active"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
