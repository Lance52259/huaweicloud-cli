# ListRules

This API is used by an application to query the rule list on the platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --app_id
    optional    string    query    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can specify this parameter to query rules in the specified resource space. If this parameter is not carried, rules in all resource spaces are queried.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --rule_type
    optional    string    query    **Parameter description**: rule type. This parameter is optional. Rules of the specified type will be returned. If this parameter is not specified, all types of rules will be returned.
    **Options**:
    - **DEVICE_LINKAGE**: cloud linkage rule.
    - **DEVICE_SIDE**: Device-side rule.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  marker
    string    ID of the last record in this query, which can be used in the next query.
  count
    integer    Total number of records that meet the query conditions.
  rules.[N].rule_id
    string    Rule ID.
  rules.[N].name
    string    Rule name.
  rules.[N].description
    string    Rule description.
  rules.[N].condition_group.conditions.[N].type
    string    **Parameter description**: type of the rule condition.
    **Options**:
    - **DEVICE_DATA**: device property data condition.
    - **SIMPLE_TIMER**: simple timing condition.
    - **DAILY_TIMER**: daily scheduled condition.
    - **DEVICE_LINKAGE_STATUS**: device status condition.
  rules.[N].condition_group.conditions.[N].device_property_condition.device_id
    string    **Parameter description**: device ID. The ID is unique and is allocated by the platform during device registration. If this parameter is specified, device property triggering is based on the specified device. This parameter and **product_id** cannot be both empty. If this parameter and **product_id** are both specified, the value of this parameter is used for filtering.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  rules.[N].condition_group.conditions.[N].device_property_condition.product_id
    string    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws)[[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk). If this parameter is specified and **device_id** is empty, all devices of the product are matched for device property triggering. This parameter and **device_id** cannot be both empty.
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].path
    string    **Parameter description**: path of the device properties. The value is in the format of *[service_id]*/*DataProperty*. For example, the path of the door sensor status is **DoorWindow/status**.
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].operator
    string    **Parameter description**: data comparison operator.
    **Options**: **>**, **<**, **>=**, **<=**, **=**, **in** (match in specified values) and **between** (value range).
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].value
    string    **Parameter description**: rvalue of the data comparison expression. When this parameter is used together with the data comparison operator **between**, the rvalue indicates the minimum value and maximum value, which are separated by commas (,). For example, **20,30** indicates that the value is greater than or equal to 20 and less than 30.
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].in_values.[N]
    array<string>    **Parameter description**: When **operator** is set to **in**, this parameter is used to transfer the rvalue of the comparison expression. Up to 20 values are allowed.
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].strategy.trigger
    string    **Parameter description**: rule triggering judgment policy. The default value is **pulse**.
    **Options**:
    - **pulse**: If the reported data meets conditions, the rule is triggered and the previous data is not judged.
    - **reverse**: When the data reported this time meets the conditions, the rule is triggered even if the data reported last time does not meet the conditions.
  rules.[N].condition_group.conditions.[N].device_property_condition.filters.[N].strategy.event_valid_time
    integer    **Parameter description**: validity period of the device data, in seconds. The time when the device data is generated is the same as the value of **eventTime** in the reported data.
  rules.[N].condition_group.conditions.[N].simple_timer_condition.start_time
    string    **Parameter description**: start time for rule triggering. The UTC time is used. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  rules.[N].condition_group.conditions.[N].simple_timer_condition.repeat_interval
    integer    **Parameter description**: interval for triggering the rule, in seconds.
  rules.[N].condition_group.conditions.[N].simple_timer_condition.repeat_count
    integer    **Parameter description**: number of times that a rule is triggered.
  rules.[N].condition_group.conditions.[N].daily_timer_condition.time
    string    **Parameter description**: time when a rule is triggered. The value is in the format of HH:MM.
  rules.[N].condition_group.conditions.[N].daily_timer_condition.days_of_week
    string    **Parameter description**: list of days in a week. Days are separated by commas (,). The value **1** indicates Sunday, the value **2** indicates Monday, and the rest can be deduced by analogy. By default, every day is included.
  rules.[N].condition_group.conditions.[N].device_linkage_status_condition.device_id
    string    **Parameter description**: device ID. The ID is unique and is allocated by the platform during device registration. If this parameter is specified, device status triggering is based on the specified device. This parameter and **product_id** cannot be both empty. If this parameter and **product_id** are both specified, the value of this parameter is used for filtering.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  rules.[N].condition_group.conditions.[N].device_linkage_status_condition.product_id
    string    **Parameter description**: unique ID of the product associated with the device. The value is allocated by the platform after the product is created. For details, see [[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws)[[Creating a Product](https://support.huaweicloud.com/intl/en-us/api-iothub/iot_06_v5_0050.html)](tag:hws_hk). If this parameter is specified and **device_id** is empty, all devices of the product are matched for device status triggering. This parameter and **device_id** cannot be both empty.
  rules.[N].condition_group.conditions.[N].device_linkage_status_condition.status_list.[N]
    array<string>    **Parameter description**: status list. This parameter must be carried for a device status condition.
    **Options**:
    - **ONLINE**: The device is online.
    - **OFFLINE**: The device is offline.
  rules.[N].condition_group.conditions.[N].device_linkage_status_condition.duration
    integer    **Duration**: device status duration. Value range: 0–60 (minutes).
  rules.[N].condition_group.logic
    string    **Parameter description**: logical relationship between multiple conditions of the rule. The default value is **and**.
    **Options**:
    - **and**: All of the conditions are judged.
    - **or**: One of the conditions is judged.
  rules.[N].condition_group.time_range.start_time
    string    **Parameter description**: start time for rule triggering. The value is in the format of HH:mm.
  rules.[N].condition_group.time_range.end_time
    string    **Parameter description**: end time for rule triggering. The value is in the format of HH:mm. If the end time is the same as the start time, the rule is triggered at any time of a day.
  rules.[N].condition_group.time_range.days_of_week
    string    **Parameter description**: list of days in a week. Days are separated by commas (,). The value **1** indicates Sunday, the value **2** indicates Monday, and the rest can be deduced by analogy. By default, every day is included. The date in the week list indicates the start date.
  rules.[N].actions.[N].type
    string    **Parameter description**: rule action type. Device-side rules support only **DEVICE_CMD**.
    **Options**:
    - **DEVICE_CMD**: delivering a device command message.
    - **SMN_FORWARDING**: sending an SMN message.
    - **DEVICE_ALARM**: reporting a device alarm. This type can only be selected when **condition** contains **DEVICE_DATA**. The action of this type must be unique.
  rules.[N].actions.[N].device_command.device_id
    string    **Parameter description**: ID of the device that the command is delivered to.
    - When a device data rule is created, if **device_id** is empty, the command is delivered to the device for which the rule is triggered.
    - This parameter cannot be left empty when a scheduled rule is created.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  rules.[N].actions.[N].device_command.cmd.command_name
    string    **Parameter description**: command name, which is defined in the product model associated with the device.
  rules.[N].actions.[N].device_command.cmd.command_body
    object    **Parameter description**: command parameter in JSON format.
    An example command delivered to an LwM2M device is **{"value":"1"}**, which is a key-value pair. Each key is a **paraName** parameter in commands in the product model.
    An example command delivered to an MQTT device is **{"header": {"mode": "ACK","from": "/users/testUser","method": "SET_TEMPERATURE_READ_PERIOD","to":"/devices/{device_id}/services/{service_id}"},"body": {"value" : "1"}}**.
    - **mode**: indicates whether the device needs to reply an acknowledgment message after receiving a command. The default value is **ACK**. This parameter is mandatory. **ACK** indicates that an acknowledgment message must be replied. **NOACK** indicates that no acknowledgment message is required. Other values are invalid.
    - **from**: indicates the address of the command sender. This parameter is optional. The formats of requests initiated by the application, application server, and IoT platform are /users/{*userId*}, /{*serviceName*}, and /cloud/{*serviceName*}, respectively.
    - **to**: indicates the address of the command receiver. The value is in the format of /devices/{*device_id*}/services/{*service_id*}. This parameter is optional.
    - **method**: indicates the command name defined in the product model. This parameter is optional.
    - **body**: indicates the message body of the command. The value consists of key-value pairs. Each key is a **paraName** parameter in commands in the product model. This parameter optional. The specific format depends on the application and device.
  rules.[N].actions.[N].device_command.cmd.service_id
    string    **Parameter description**: ID of the device service that the device command belongs to, which is defined in the product model associated with the device.
  rules.[N].actions.[N].device_command.cmd.buffer_timeout
    integer    **Parameter description**: duration for the platform to cache a device command before delivering it to the device, in seconds. After the duration elapses, the platform does not deliver this command. The default value is **172800** (48 hours).
    If **buffer_timeout** is set to **0**, the command is delivered to the device immediately regardless of the command delivery mode set on the platform.
  rules.[N].actions.[N].device_command.cmd.response_timeout
    integer    **Parameter description**: validity period of a command response, in seconds. If the platform does not receive a response to a command within the time specified by **response_timeout**, the command times out. The default value is **1800**.
  rules.[N].actions.[N].device_command.cmd.mode
    string    **Parameter description**: mode in which device commands are delivered. This parameter is valid only when the value of **buffer_timeout** is greater than **0**.
    - **ACTIVE**: The platform directly delivers commands to devices.
    - **PASSIVE**: After creating a device command, the platform caches the command. When the device goes online or the execution result of the previous command is reported, the platform delivers this command.
  rules.[N].actions.[N].smn_forwarding.region_name
    string    **Parameter description**: region where the SMN service is deployed.
  rules.[N].actions.[N].smn_forwarding.project_id
    string    **Parameter description**: ID of the project to which the SMN service belongs.
  rules.[N].actions.[N].smn_forwarding.theme_name
    string    **Parameter description**: SMN topic name.
  rules.[N].actions.[N].smn_forwarding.topic_urn
    string    **Parameter description**: SMN topic URN.
  rules.[N].actions.[N].smn_forwarding.message_content
    string    **Parameter description**: SMS or email content.
  rules.[N].actions.[N].smn_forwarding.message_template_name
    string    **Parameter description**: SMN template name.
  rules.[N].actions.[N].smn_forwarding.message_title
    string    **Parameter description**: SMS or email topic. The value is UTF-8 encoded and cannot exceed 521 bytes.
  rules.[N].actions.[N].device_alarm.name
    string    **Parameter description**: alarm name.
  rules.[N].actions.[N].device_alarm.alarm_status
    string    **Parameter description**: alarm status.
    **Options**:
    - **fault**: The alarm is reported.
    - **recovery**: The alarm is cleared.
  rules.[N].actions.[N].device_alarm.severity
    string    **Parameter description**: alarm severity.
    **Options**: **warning**, **minor**, **major**, and **critical**.
  rules.[N].actions.[N].device_alarm.dimension
    string    **Parameter description**: Alarm dimension, which is used together with the alarm name and alarm severity to identify an alarm. Alarms of the user dimension are used by default. Alarms of the device and resource space dimensions are supported.
    **Options**:
    - device: device dimension.
    - app: resource space dimension.
  rules.[N].actions.[N].device_alarm.description
    string    **Parameter description**: alarm description.
  rules.[N].rule_type
    string    Rule type.
    - **DEVICE_LINKAGE**: cloud linkage rule.
    - **DEVICE_SIDE**: Device-side rule.
  rules.[N].status
    string    Rule status. The default value is **active**.
    - **active**: activated.
    - **inactive**: not activated.
  rules.[N].app_id
    string    Resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the rule to create will belong. If this parameter is not specified, the rule to create will belong to the [[default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk).
  rules.[N].edge_node_ids.[N]
    array<string>    List of edge node IDs.
  rules.[N].last_update_time
    string    UTC time when the rule was last updated. The value is in the format of yyyyMMdd'T'HHmmss'Z'.
  rules.[N].device_side.device_ids.[N]
    array<string>    ** Parameter description**: IDs of target devices to which the device-side rule is delivered. A unique device ID is allocated by the platform during device registration.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
