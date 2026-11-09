# UpdateProduct

应用服务器可调用此接口修改已导入物联网平台的指定产品模型，包括产品模型的服务、属性、命令等。此接口仅修改了产品，未修改和安装插件，如果修改了产品中的service定义，且在平台中有对应的插件，请修改并重新安装插件。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/products/{{product_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --product_id
    required    string    path    **参数说明**：产品ID，用于唯一标识一个产品，在物联网平台创建产品后由平台分配获得。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --app_id
    optional    string    body    **参数说明**：资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数，指定要修改的产品属于哪个资源空间；若不携带，则优先修改默认资源空间下产品，如默认资源空间下无对应产品，则按照产品创建时间修改最早创建产品。如果用户存在多资源空间，同时又不想携带该参数，可以联系华为技术支持对用户数据做资源空间合并。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --data_format
    optional    string    body    **参数说明**：设备上报数据的格式。
    **取值范围**：
    - json：JSON格式
    - binary：二进制码流格式
  --description
    optional    string    body    **参数说明**：产品的描述信息。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  --device_type
    optional    string    body    **参数说明**：设备类型。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --industry
    optional    string    body    **参数说明**：设备所属行业。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --manufacturer_name
    optional    string    body    **参数说明**：厂商名称。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --name
    optional    string    body    **参数说明**：产品名称。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --protocol_type
    optional    string    body    **参数说明**：设备使用的协议类型。注：禁止其他协议类型修改为CoAP。
    **取值范围**：MQTT，CoAP，HTTP，HTTPS，Modbus，ONVIF，OPC-UA，OPC-DA，Other，TCP，UDP。
  --service_capabilities.[N].commands.[N].command_name
    optional    string    body    **参数说明**：设备命令名称。注：设备服务内不允许重复。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --service_capabilities.[N].commands.[N].paras.[N].data_type
    optional    string    body    **参数说明**：参数的数据类型。
    **取值范围**：int，long，decimal，string，DateTime，jsonObject，enum，boolean，string list。
  --service_capabilities.[N].commands.[N].paras.[N].description
    optional    string    body    **参数说明**：参数的描述。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  --service_capabilities.[N].commands.[N].paras.[N].enum_list.[N]
    optional    array<string>    body    **参数说明**：参数的枚举值列表。
  --service_capabilities.[N].commands.[N].paras.[N].max
    optional    string    body    **参数说明**：参数的最大值。
    **取值范围**：长度1-16。
  --service_capabilities.[N].commands.[N].paras.[N].max_length
    optional    integer    body    **参数说明**：参数的最大长度。
  --service_capabilities.[N].commands.[N].paras.[N].min
    optional    string    body    **参数说明**：参数的最小值。
    **取值范围**：长度1-16。
  --service_capabilities.[N].commands.[N].paras.[N].para_name
    optional    string    body    **参数说明**：参数的名称。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --service_capabilities.[N].commands.[N].paras.[N].required
    optional    boolean    body    **参数说明**：参数是否必选。默认为false。
  --service_capabilities.[N].commands.[N].paras.[N].step
    optional    number    body    **参数说明**：参数的步长。
  --service_capabilities.[N].commands.[N].paras.[N].unit
    optional    string    body    **参数说明**：参数的单位。
    **取值范围**：长度不超过16。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].data_type
    optional    string    body    **参数说明**：参数的数据类型。
    **取值范围**：int，long，decimal，string，DateTime，jsonObject，enum，boolean，string list。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].description
    optional    string    body    **参数说明**：参数的描述。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].enum_list.[N]
    optional    array<string>    body    **参数说明**：参数的枚举值列表。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].max
    optional    string    body    **参数说明**：参数的最大值。
    **取值范围**：长度1-16。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].max_length
    optional    integer    body    **参数说明**：参数的最大长度。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].min
    optional    string    body    **参数说明**：参数的最小值。
    **取值范围**：长度1-16。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].para_name
    optional    string    body    **参数说明**：参数的名称。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].required
    optional    boolean    body    **参数说明**：参数是否必选。默认为false。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].step
    optional    number    body    **参数说明**：参数的步长。
  --service_capabilities.[N].commands.[N].responses.[N].paras.[N].unit
    optional    string    body    **参数说明**：参数的单位。
    **取值范围**：长度不超过16。
  --service_capabilities.[N].commands.[N].responses.[N].response_name
    optional    string    body    **参数说明**：设备命令响应名称。
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --service_capabilities.[N].description
    optional    string    body    **参数说明**：设备服务的描述信息。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  --service_capabilities.[N].events.[N].event_type
    optional    string    body    **参数说明**：设备事件类型。注：设备服务内不允许重复。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --service_capabilities.[N].events.[N].paras.[N].data_type
    optional    string    body    **参数说明**：参数的数据类型。
    **取值范围**：int，long，decimal，string，DateTime，jsonObject，enum，boolean，string list。
  --service_capabilities.[N].events.[N].paras.[N].description
    optional    string    body    **参数说明**：参数的描述。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  --service_capabilities.[N].events.[N].paras.[N].enum_list.[N]
    optional    array<string>    body    **参数说明**：参数的枚举值列表。
  --service_capabilities.[N].events.[N].paras.[N].max
    optional    string    body    **参数说明**：参数的最大值。
    **取值范围**：长度1-16。
  --service_capabilities.[N].events.[N].paras.[N].max_length
    optional    integer    body    **参数说明**：参数的最大长度。
  --service_capabilities.[N].events.[N].paras.[N].min
    optional    string    body    **参数说明**：参数的最小值。
    **取值范围**：长度1-16。
  --service_capabilities.[N].events.[N].paras.[N].para_name
    optional    string    body    **参数说明**：参数的名称。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --service_capabilities.[N].events.[N].paras.[N].required
    optional    boolean    body    **参数说明**：参数是否必选。默认为false。
  --service_capabilities.[N].events.[N].paras.[N].step
    optional    number    body    **参数说明**：参数的步长。
  --service_capabilities.[N].events.[N].paras.[N].unit
    optional    string    body    **参数说明**：参数的单位。
    **取值范围**：长度不超过16。
  --service_capabilities.[N].option
    optional    string    body    **参数说明**：指定设备服务是否必选。目前本字段为非功能性字段，仅起到标识作用。
    **取值范围**：
    - Master：主服务
    - Mandatory：必选服务
    - Optional：可选服务
    默认值为Optional。
  --service_capabilities.[N].properties.[N].data_type
    optional    string    body    **参数说明**：设备属性的数据类型。
    **取值范围**：int，long，decimal，string，DateTime，jsonObject，enum，boolean，string list。
  --service_capabilities.[N].properties.[N].default_value
    optional    object    body    **参数说明**：设备属性的默认值。如果设置了默认值，使用该产品创建设备时，会将该属性的默认值写入到该设备的设备影子预期数据中，待设备上线时将该属性默认值下发给设备。
  --service_capabilities.[N].properties.[N].description
    optional    string    body    **参数说明**：设备属性的描述。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  --service_capabilities.[N].properties.[N].enum_list.[N]
    optional    array<string>    body    **参数说明**：设备属性的枚举值列表。
  --service_capabilities.[N].properties.[N].max
    optional    string    body    **参数说明**：设备属性的最大值。
    **取值范围**：长度1-16。
  --service_capabilities.[N].properties.[N].max_length
    optional    integer    body    **参数说明**：设备属性的最大长度。
  --service_capabilities.[N].properties.[N].method
    optional    string    body    **参数说明**：设备属性的访问模式。
    **取值范围**：RWE，RW，RE，WE，E，W，R。
    - R：属性值可读
    - W：属性值可写
    - E：属性值可订阅，即属性值变化时上报事件
  --service_capabilities.[N].properties.[N].min
    optional    string    body    **参数说明**：设备属性的最小值。
    **取值范围**：长度1-16。
  --service_capabilities.[N].properties.[N].property_name
    optional    string    body    **参数说明**：设备属性名称。注：设备服务内不允许重复。属性名称作为设备影子JSON文档中的key不支持特殊字符：点(.)、dollar符号($)、空char(十六进制的ASCII码为00)，如果包含了以上特殊字符则无法正常刷新影子文档。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --service_capabilities.[N].properties.[N].required
    optional    boolean    body    **参数说明**：设备属性是否必选。默认为false。
  --service_capabilities.[N].properties.[N].step
    optional    number    body    **参数说明**：设备属性的步长。
  --service_capabilities.[N].properties.[N].unit
    optional    string    body    **参数说明**：设备属性的单位。
    **取值范围**：长度不超过16。
  --service_capabilities.[N].service_id
    optional    string    body    **参数说明**：设备的服务ID。注：产品内不允许重复。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-$等字符的组合。
  --service_capabilities.[N].service_type
    optional    string    body    **参数说明**：设备的服务类型。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-$等字符的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA UpdateProduct --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateProduct --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "data_format": "json",
    "description": "this is a thermometer produced by Huawei",
    "device_type": "Thermometer",
    "industry": "smartCity",
    "manufacturer_name": "ABC",
    "name": "Thermometer",
    "protocol_type": "MQTT",
    "service_capabilities": [
      {
        "commands": [
          {
            "command_name": "reboot",
            "paras": [
              {
                "data_type": "string",
                "description": "force",
                "enum_list": [
                  {}
                ],
                "max": "100",
                "max_length": 100,
                "min": "1",
                "para_name": "force",
                "required": false,
                "step": 0.1,
                "unit": "km/h"
              }
            ],
            "responses": [
              {
                "paras": [
                  {
                    "data_type": "string",
                    "description": "force",
                    "enum_list": [
                      {}
                    ],
                    "max": "100",
                    "max_length": 100,
                    "min": "1",
                    "para_name": "force",
                    "required": false,
                    "step": 0.1,
                    "unit": "km/h"
                  }
                ],
                "response_name": "ACK"
              }
            ]
          }
        ],
        "description": "temperature",
        "events": [
          {
            "event_type": "reboot",
            "paras": [
              {
                "data_type": "string",
                "description": "force",
                "enum_list": [
                  {}
                ],
                "max": "100",
                "max_length": 100,
                "min": "1",
                "para_name": "force",
                "required": false,
                "step": 0.1,
                "unit": "km/h"
              }
            ]
          }
        ],
        "option": "string",
        "properties": [
          {
            "data_type": "decimal",
            "default_value": {
              "color": "red",
              "size": 1
            },
            "description": "force",
            "enum_list": [
              {}
            ],
            "max": "100",
            "max_length": 100,
            "method": "RW",
            "min": "1",
            "property_name": "temperature",
            "required": true,
            "step": 0.1,
            "unit": "centigrade"
          }
        ],
        "service_id": "temperature",
        "service_type": "temperature"
      }
    ]
  },
  "path": {
    "product_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA UpdateProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_id
    string    资源空间ID。
  app_name
    string    资源空间名称。
  product_id
    string    产品ID，用于唯一标识一个产品，在物联网平台创建产品后由平台分配获得。
  name
    string    产品名称。
  device_type
    string    设备类型。
  protocol_type
    string    设备使用的协议类型。取值范围：MQTT，CoAP，HTTP，HTTPS，Modbus，ONVIF， OPC-UA，OPC-DA，Other，TCP，UDP。
  data_format
    string    设备上报数据的格式，取值范围：json，binary。
  manufacturer_name
    string    厂商名称。
  industry
    string    设备所属行业。
  description
    string    产品的描述信息。
  service_capabilities.[N].service_id
    string    **参数说明**：设备的服务ID。注：产品内不允许重复。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-$等字符的组合。
  service_capabilities.[N].service_type
    string    **参数说明**：设备的服务类型。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-$等字符的组合。
  service_capabilities.[N].properties.[N].property_name
    string    **参数说明**：设备属性名称。注：设备服务内不允许重复。属性名称作为设备影子JSON文档中的key不支持特殊字符：点(.)、dollar符号($)、空char(十六进制的ASCII码为00)，如果包含了以上特殊字符则无法正常刷新影子文档。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  service_capabilities.[N].properties.[N].data_type
    string    **参数说明**：设备属性的数据类型。
    **取值范围**：int，long，decimal，string，DateTime，jsonObject，enum，boolean，string list。
  service_capabilities.[N].properties.[N].required
    boolean    **参数说明**：设备属性是否必选。默认为false。
  service_capabilities.[N].properties.[N].enum_list.[N]
    array<string>    **参数说明**：设备属性的枚举值列表。
  service_capabilities.[N].properties.[N].min
    string    **参数说明**：设备属性的最小值。
    **取值范围**：长度1-16。
  service_capabilities.[N].properties.[N].max
    string    **参数说明**：设备属性的最大值。
    **取值范围**：长度1-16。
  service_capabilities.[N].properties.[N].max_length
    integer    **参数说明**：设备属性的最大长度。
  service_capabilities.[N].properties.[N].step
    number    **参数说明**：设备属性的步长。
  service_capabilities.[N].properties.[N].unit
    string    **参数说明**：设备属性的单位。
    **取值范围**：长度不超过16。
  service_capabilities.[N].properties.[N].method
    string    **参数说明**：设备属性的访问模式。
    **取值范围**：RWE，RW，RE，WE，E，W，R。
    - R：属性值可读
    - W：属性值可写
    - E：属性值可订阅，即属性值变化时上报事件
  service_capabilities.[N].properties.[N].description
    string    **参数说明**：设备属性的描述。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  service_capabilities.[N].properties.[N].default_value
    object    **参数说明**：设备属性的默认值。如果设置了默认值，使用该产品创建设备时，会将该属性的默认值写入到该设备的设备影子预期数据中，待设备上线时将该属性默认值下发给设备。
  service_capabilities.[N].commands.[N].command_name
    string    **参数说明**：设备命令名称。注：设备服务内不允许重复。
    **取值范围**：长度不超过64，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  service_capabilities.[N].commands.[N].paras.[N].para_name
    string    **参数说明**：参数的名称。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  service_capabilities.[N].commands.[N].paras.[N].data_type
    string    **参数说明**：参数的数据类型。
    **取值范围**：int，long，decimal，string，DateTime，jsonObject，enum，boolean，string list。
  service_capabilities.[N].commands.[N].paras.[N].required
    boolean    **参数说明**：参数是否必选。默认为false。
  service_capabilities.[N].commands.[N].paras.[N].enum_list.[N]
    array<string>    **参数说明**：参数的枚举值列表。
  service_capabilities.[N].commands.[N].paras.[N].min
    string    **参数说明**：参数的最小值。
    **取值范围**：长度1-16。
  service_capabilities.[N].commands.[N].paras.[N].max
    string    **参数说明**：参数的最大值。
    **取值范围**：长度1-16。
  service_capabilities.[N].commands.[N].paras.[N].max_length
    integer    **参数说明**：参数的最大长度。
  service_capabilities.[N].commands.[N].paras.[N].step
    number    **参数说明**：参数的步长。
  service_capabilities.[N].commands.[N].paras.[N].unit
    string    **参数说明**：参数的单位。
    **取值范围**：长度不超过16。
  service_capabilities.[N].commands.[N].paras.[N].description
    string    **参数说明**：参数的描述。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  service_capabilities.[N].commands.[N].responses.[N].response_name
    string    **参数说明**：设备命令响应名称。
    **取值范围**：长度不超过128，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].para_name
    string    **参数说明**：参数的名称。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].data_type
    string    **参数说明**：参数的数据类型。
    **取值范围**：int，long，decimal，string，DateTime，jsonObject，enum，boolean，string list。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].required
    boolean    **参数说明**：参数是否必选。默认为false。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].enum_list.[N]
    array<string>    **参数说明**：参数的枚举值列表。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].min
    string    **参数说明**：参数的最小值。
    **取值范围**：长度1-16。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].max
    string    **参数说明**：参数的最大值。
    **取值范围**：长度1-16。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].max_length
    integer    **参数说明**：参数的最大长度。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].step
    number    **参数说明**：参数的步长。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].unit
    string    **参数说明**：参数的单位。
    **取值范围**：长度不超过16。
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].description
    string    **参数说明**：参数的描述。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  service_capabilities.[N].events.[N].event_type
    string    **参数说明**：设备事件类型。注：设备服务内不允许重复。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  service_capabilities.[N].events.[N].paras.[N].para_name
    string    **参数说明**：参数的名称。
    **取值范围**：长度不超过32，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  service_capabilities.[N].events.[N].paras.[N].data_type
    string    **参数说明**：参数的数据类型。
    **取值范围**：int，long，decimal，string，DateTime，jsonObject，enum，boolean，string list。
  service_capabilities.[N].events.[N].paras.[N].required
    boolean    **参数说明**：参数是否必选。默认为false。
  service_capabilities.[N].events.[N].paras.[N].enum_list.[N]
    array<string>    **参数说明**：参数的枚举值列表。
  service_capabilities.[N].events.[N].paras.[N].min
    string    **参数说明**：参数的最小值。
    **取值范围**：长度1-16。
  service_capabilities.[N].events.[N].paras.[N].max
    string    **参数说明**：参数的最大值。
    **取值范围**：长度1-16。
  service_capabilities.[N].events.[N].paras.[N].max_length
    integer    **参数说明**：参数的最大长度。
  service_capabilities.[N].events.[N].paras.[N].step
    number    **参数说明**：参数的步长。
  service_capabilities.[N].events.[N].paras.[N].unit
    string    **参数说明**：参数的单位。
    **取值范围**：长度不超过16。
  service_capabilities.[N].events.[N].paras.[N].description
    string    **参数说明**：参数的描述。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  service_capabilities.[N].description
    string    **参数说明**：设备服务的描述信息。
    **取值范围**：长度不超过128，只允许中文、字母、数字、空白字符、以及_?'#().,;&%@!- ，、：；。/等字符的组合。
  service_capabilities.[N].option
    string    **参数说明**：指定设备服务是否必选。目前本字段为非功能性字段，仅起到标识作用。
    **取值范围**：
    - Master：主服务
    - Mandatory：必选服务
    - Optional：可选服务
    默认值为Optional。
  create_time
    string    在物联网平台创建产品的时间，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "app_name": "testAPP01",
  "create_time": "20190303T081011Z",
  "data_format": "json",
  "description": "this is a thermometer produced by Huawei",
  "device_type": "Thermometer",
  "industry": "smartCity",
  "manufacturer_name": "ABC",
  "name": "Thermometer",
  "product_id": "5ba24f5ebbe8f56f5a14f605",
  "protocol_type": "MQTT",
  "service_capabilities": [
    {
      "commands": [
        {
          "command_name": "reboot",
          "paras": [
            {
              "data_type": "string",
              "description": "force",
              "max": "100",
              "max_length": 100,
              "min": "1",
              "para_name": "force",
              "required": false,
              "step": 0.1,
              "unit": "km/h"
            }
          ],
          "responses": [
            {
              "paras": [
                {
                  "data_type": "string",
                  "description": "force",
                  "max": "100",
                  "max_length": 100,
                  "min": "1",
                  "para_name": "force",
                  "required": false,
                  "step": 0.1,
                  "unit": "km/h"
                }
              ],
              "response_name": "ACK"
            }
          ]
        }
      ],
      "description": "temperature",
      "events": [
        {
          "event_type": "reboot",
          "paras": [
            {
              "data_type": "string",
              "description": "force",
              "max": "100",
              "max_length": 100,
              "min": "1",
              "para_name": "force",
              "required": false,
              "step": 0.1,
              "unit": "km/h"
            }
          ]
        }
      ],
      "option": "Mandatory",
      "properties": [
        {
          "data_type": "decimal",
          "default_value": {
            "color": "red",
            "size": 1
          },
          "description": "force",
          "max": "100",
          "max_length": 100,
          "method": "RW",
          "min": "1",
          "property_name": "temperature",
          "required": true,
          "step": 0.1,
          "unit": "centigrade"
        }
      ],
      "service_id": "temperature",
      "service_type": "temperature"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
