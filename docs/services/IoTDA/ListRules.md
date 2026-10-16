# ListRules

应用服务器可调用此接口查询物联网平台中设置的规则列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --app_id
    optional    string    query    **参数说明**：资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，可以携带该参数查询指定资源空间下的规则列表，不携带该参数则会查询该用户下所有规则列表。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
    **取值范围**：0-500的整数，默认为0。
  --rule_type
    optional    string    query    **参数说明**：规则类型。此参数为非必选参数，指定对应的规则类型结果进行返回，不携带该参数则会返回所有类型规则。
    **取值范围**：
    - DEVICE_LINKAGE：云端联动规则。 
    - DEVICE_SIDE：端侧规则。
```

## 请求示例

1. 执行 `hcloud IoTDA ListRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "rule_type": "value"
  }
}
```

```bash
hcloud IoTDA ListRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
  count
    integer    满足查询条件的记录总数。
  rules.[N].rule_id
    string    规则id。
  rules.[N].name
    string    规则名称。
  rules.[N].description
    string    规则的描述信息。
  rules.[N].condition_group.conditions.[N].type
    string    **参数说明**：规则条件的类型。
    **取值范围**：
    - DEVICE_DATA：设备属性数据类型条件。
    - SIMPLE_TIMER：简单定时类型条件。
    - DAILY_TIMER：每日定时类型条件。
    - DEVICE_LINKAGE_STATUS：设备状态类型条件。
  rules.[N].condition_group.conditions.[N].device_property_condition.device_id
    string    **参数说明**：设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。存在该参数时设备属性触发根据指定设备触发，该参数值和product_id不能同时为空。如果该参数和product_id同时存在时，以该参数值对应的设备进行条件过滤。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  rules.[N].condition_group.conditions.[N].device_property_condition.product_id
    string    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。存在该参数且device_id为空时设备属性触发匹配该产品下所有设备触发，该参数值和device_id不能同时为空。
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].path
    string    **参数说明**：设备属性的路径信息，格式：service_id/DataProperty，例如门磁状态为“DoorWindow/status”。
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].operator
    string    **参数说明**：数据比较的操作符。
    **取值范围**：当前支持的操作符有：>，<，>=，<=，=，in:表示在指定值中匹配和between:表示数值区间。
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].value
    string    **参数说明**：数据比较表达式的右值。与数据比较操作符between联用时，右值表示最小值和最大值，用逗号隔开，如“20,30”表示大于等于20小于30。
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].in_values.[N]
    array<string>    **参数说明**：当operator为in时该字段必填，使用该字段传递比较表达式右值，上限为20个。
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].strategy.trigger
    string    **参数说明**：规则条件触发的判断策略，默认为pulse。
    **取值范围**：
    - pulse：设备上报的数据满足条件则触发，不判断上一次上报的数据。
    - reverse：设备上一次上报的数据不满足条件，本次上报的数据满足条件则触发。
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].strategy.event_valid_time
    integer    **参数说明**：设备数据的有效时间，单位为秒，设备数据的产生时间以上报数据中的eventTime为基准。
  rules.[N].condition_group.conditions.[N].simple_timer_condition.start_time
    string    **参数说明**：规则触发的开始时间，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'。
  rules.[N].condition_group.conditions.[N].simple_timer_condition.repeat_interval
    integer    **参数说明**：规则触发的重复时间间隔，单位为秒。
  rules.[N].condition_group.conditions.[N].simple_timer_condition.repeat_count
    integer    **参数说明**：规则触发的重复次数。
  rules.[N].condition_group.conditions.[N].daily_timer_condition.time
    string    **参数说明**：规则触发的时间，格式：HH:MM。
  rules.[N].condition_group.conditions.[N].daily_timer_condition.days_of_week
    string    **参数说明**：星期列表，以逗号分隔。1代表周日，2代表周一，依次类推，默认为每天。
  rules.[N].condition_group.conditions.[N].device_linkage_status_condition.device_id
    string    **参数说明**：设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。存在该参数时设备状态触发根据指定设备触发，该参数值和product_id不能同时为空。如果该参数和product_id同时存在时，以该参数值对应的设备进行条件过滤。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  rules.[N].condition_group.conditions.[N].device_linkage_status_condition.product_id
    string    **参数说明**：设备关联的产品ID，用于唯一标识一个产品模型，创建产品后获得。方法请参见 [[创建产品](https://support.huaweicloud.com/api-iothub/iot_06_v5_0050.html)](tag:hws)[[创建产品](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0050.html)](tag:hws_hk)。存在该参数且device_id为空时设备状态触发匹配该产品下所有设备触发，该参数值和device_id不能同时为空。
  rules.[N].condition_group.conditions.[N].device_linkage_status_condition.status_list.[N]
    array<string>    **参数说明**：状态列表，设备状态条件携带该参数。
    **取值范围**：
    - ONLINE：设备上线
    - OFFLINE：设备下线
  rules.[N].condition_group.conditions.[N].device_linkage_status_condition.duration
    integer    **持续时长**：设备状态持续时长，取值范围: 0-60(分钟)。
  rules.[N].condition_group.logic
    string    **参数说明**：规则条件列表中多个条件之间的逻辑关系，默认值：and。
    **取值范围**：
    - and：逻辑且。
    - or：逻辑或。
  rules.[N].condition_group.time_range.start_time
    string    **参数说明**：规则条件触发的开始时间，格式：HH:mm。
  rules.[N].condition_group.time_range.end_time
    string    **参数说明**：规则条件触发的结束时间，格式：HH:mm。若结束时间与开始时间一致，则时间为全天。
  rules.[N].condition_group.time_range.days_of_week
    string    **参数说明**：星期列表，以逗号分隔。1代表周日，2代表周一，依次类推，默认为每天。星期列表中的日期为开始时间的日期。
  rules.[N].actions.[N].type
    string    **参数说明**：规则动作的类型，端侧执行只支持下发设备命令消息类型。
    **取值范围**：
    - DEVICE_CMD：下发设备命令消息类型。
    - SMN_FORWARDING：发送SMN消息类型。
    - DEVICE_ALARM：上报设备告警消息类型。当选择该类型时，condition中必须有DEVICE_DATA条件类型。该类型动作只能唯一。
  rules.[N].actions.[N].device_command.device_id
    string    **参数说明**：下发命令的设备ID。
    - 当创建设备数据规则时，若device_id为空，则命令下发给触发条件的设备。 
    - 当创建定时规则时，不允许为空。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  rules.[N].actions.[N].device_command.cmd.command_name
    string    **参数说明**：设备命令名称，在设备关联的产品模型中定义。
  rules.[N].actions.[N].device_command.cmd.command_body
    object    **参数说明**：设备命令参数，Json格式。
    使用LWM2M协议设备命令示例：{"value":"1"}，里面是一个个键值对，每个键都是产品模型中命令的参数名（paraName）。
    使用MQTT协议设备命令示例：{"header": {"mode": "ACK","from": "/users/testUser","method": "SET_TEMPERATURE_READ_PERIOD","to":"/devices/{device_id}/services/{service_id}"},"body": {"value" : "1"}}。
    - mode：必选，设备收到命令后是否需要回复确认消息，默认为ACK模式。ACK表示需要回复确认消息，NOACK表示不需要回复确认消息，其它值无效。
    - from：可选，命令发送方的地址。App发起请求时格式为/users/{userId} ，应用服务器发起请求时格式为/{serviceName}，物联网平台发起请求时格式为/cloud/{serviceName}。
    - to：可选，命令接收方的地址，格式为/devices/{device_id}/services/{service_id}。
    - method：可选，产品模型中定义的命令名称。
    - body：可选，命令的消息体，里面是一个个键值对，每个键都是产品模型中命令的参数名（paraName）。具体格式需要应用和设备约定。
  rules.[N].actions.[N].device_command.cmd.service_id
    string    **参数说明**：设备命令所属的设备服务ID，在设备关联的产品模型中定义。
  rules.[N].actions.[N].device_command.cmd.buffer_timeout
    integer    **参数说明**：设备命令的缓存时间，单位为秒，表示物联网平台在把命令下发给设备前缓存命令的有效时间，超过这个时间后命令将不再下发，默认值为172800s（48小时）。
    如果buffer_timeout设置为0，则无论物联网平台上设置的命令下发模式是什么，该命令都会立即下发给设备。
  rules.[N].actions.[N].device_command.cmd.response_timeout
    integer    **参数说明**：命令响应的有效时间，单位为秒，表示设备接收到命令后，在response_timeout时间内响应有效，超过这个时间未收到命令的响应，则认为命令响应超时，默认值为1800s。
  rules.[N].actions.[N].device_command.cmd.mode
    string    **参数说明**：设备命令的下发模式，仅当buffer_timeout的值大于0时有效。
    - ACTIVE：主动模式，物联网平台主动将命令下发给设备。
    - PASSIVE：被动模式，物联网平台创建设备命令后，会直接缓存命令。等到设备再次上线或者上报上一条命令的执行结果后才下发命令。
  rules.[N].actions.[N].smn_forwarding.region_name
    string    **参数说明**：SMN服务对应的region区域。
  rules.[N].actions.[N].smn_forwarding.project_id
    string    **参数说明**：SMN服务对应的projectId信息。
  rules.[N].actions.[N].smn_forwarding.theme_name
    string    **参数说明**：SMN服务对应的主题名称。
  rules.[N].actions.[N].smn_forwarding.topic_urn
    string    **参数说明**：SMN服务对应的topic的主题URN。
  rules.[N].actions.[N].smn_forwarding.message_content
    string    **参数说明**：短信或邮件的内容。
  rules.[N].actions.[N].smn_forwarding.message_template_name
    string    **参数说明**：SMN服务对应的模板名称。
  rules.[N].actions.[N].smn_forwarding.message_title
    string    **参数说明**：短信或邮件的主题。最大长度支持UTF-8编码后的521个字节。
  rules.[N].actions.[N].device_alarm.name
    string    **参数说明**：告警名称。
  rules.[N].actions.[N].device_alarm.alarm_status
    string    **参数说明**：告警状态。
    **取值范围**：
    - fault：上报告警。
    - recovery：恢复告警。
  rules.[N].actions.[N].device_alarm.severity
    string    **参数说明**：告警级别。
    **取值范围**：warning（警告）、minor（一般）、major（严重）和critical（致命）。
  rules.[N].actions.[N].device_alarm.dimension
    string    **参数说明**：告警维度，与告警名称和告警级别组合起来共同标识一条告警，默认不携带该字段为用户维度告警，支持设备维度和资源空间维度告警。
    **取值范围**：
    - device：设备维度。
    - app：资源空间维度。
  rules.[N].actions.[N].device_alarm.description
    string    **参数说明**：告警的描述信息。
  rules.[N].rule_type
    string    规则的类型
    - DEVICE_LINKAGE：云端联动规则。
    - DEVICE_SIDE：端侧规则。
  rules.[N].status
    string    规则的状态，默认值：active。
    - active：激活。
    - inactive：未激活。
  rules.[N].app_id
    string    资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的规则归属到哪个资源空间下，否则创建的规则将会归属到[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下。
  rules.[N].edge_node_ids.[N]
    array<string>    归属边缘侧节点设备ID列表。
  rules.[N].last_update_time
    string    规则最后更新时间，使用UTC时区，格式：yyyyMMdd'T'HHmmss'Z'。
  rules.[N].device_side.device_ids.[N]
    array<string>    **参数说明**：端侧执行下发的目标设备ID列表。设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "marker": "6336a282cda07a01f7ac5d11",
  "rules": [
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
      "last_update_time": "20221017T023727Z",
      "name": "openLight",
      "rule_id": "5eb3628d017d9105d0cf9aec",
      "rule_type": "DEVICE_LINKAGE",
      "status": "active"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
