# CreateDeviceAuthenticationTemplate

应用服务器可调用此接口在物联网平台创建一个设备鉴权模板。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/device-authentication-templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --template_body.parameters
    required    object    body    **参数说明**：鉴权模板参数，目前平台预制了mqtt协议连接参数中的clientId，username与设备证书中的属性，参数名定义如下:
    - iotda::mqtt::client_id ：mqtt连接参数三元组中的Client Id
    - iotda::mqtt::username ：mqtt连接参数三元组中的User Name
    - iotda::certificate::country (国家/地区,C )
    - iotda::certificate::organization (组织,O)
    - iotda::certificate::organizational_unit (组织单位,OU)
    - iotda::certificate::distinguished_name_qualifier (可辨别名称限定符,dnQualifier)
    - iotda::certificate::state_name (省市,ST)
    - iotda::certificate::common_name (公用名,CN)
    - iotda::certificate::serial_number (序列号,serialNumber)
    - iotda::device::secret ：表示设备原始秘钥
  --template_body.resources.device_id
    required    object    body    设备ID，json对象只能使用FunctionDefinition下的函数从parameters中获取设备ID的取值。
  --template_name
    required    string    body    **参数说明**：鉴权模板名称。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --description
    optional    string    body    **参数说明**：鉴权模板的描述信息。
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  --status
    optional    string    body    **参数说明**：是否激活该鉴权模板，默认状态为未激活，只能有一个激活状态模板
    - ACTIVE：该鉴权模板为激活状态。
    - INACTIVE：该鉴权模板为停用状态。
  --template_body.resources.password
    optional    object    body    mqtt认证密码，该字段只在设备认证方式为密码认证时生效，证书认证时无效，只能使用FunctionDefinition下的函数从parameters中编程密码的生成方式，平台比较函数解析结果与设备mqtt连接时携带的password是否相等，相等则认证通过。函数中必须包含设备原始秘钥参数${iotda::device::secret}，且只能在hash函数中使用。
  --template_body.resources.timestamp.pattern
    optional    string    body    时间日期格式。
  --template_body.resources.timestamp.type
    optional    string    body    UNIX：表示为Unix时间戳秒级别长整数，FORMAT：表示为特定时间格式，需要在format字段中指定具体格式。
  --template_body.resources.timestamp.value
    optional    object    body    设备连接时具体时间戳值，可使用FunctionDefinition下的函数编程时间戳的取值，若想关闭时间戳校验则该字段值设置为空json:{}。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateDeviceAuthenticationTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateDeviceAuthenticationTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "myTemplate",
    "status": "ACTIVE",
    "template_body": {
      "parameters": "{\"iotda::mqtt::client_id\":{\"type\":\"String\"},\"iotda::mqtt::username\":{\"type\":\"String\"},\"iotda::device::secret\":{\"type\":\"String\"}}",
      "resources": {
        "device_id": {
          "Fn::SplitSelect": [
            "$iotda::mqtt::username",
            "\u0026",
            0
          ]
        },
        "password": {
          "Fn::HmacSHA256": [
            {
              "Fn::Sub": [
                "clientId${clientId}deviceName${deviceName}productKey${productKey}timestamp${timestamp}",
                {
                  "clientId": {
                    "Ref": "iotda::mqtt::client_id"
                  },
                  "deviceName": {
                    "Fn::Split": [
                      "$iotda::mqtt::username",
                      "\u0026",
                      0
                    ]
                  },
                  "productKey": {
                    "Fn::Split": [
                      "$iotda::mqtt::username",
                      "\u0026",
                      1
                    ]
                  },
                  "timestamp": {
                    "Fn::Split": [
                      "$iotda::mqtt::client_id",
                      "timestamp=",
                      1
                    ]
                  }
                }
              ]
            },
            "${iotda::device::secret}"
          ]
        },
        "timestamp": {
          "pattern": "yyyyMMddHH",
          "type": "UNIX",
          "value": {}
        }
      }
    },
    "template_name": "myTemplate"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateDeviceAuthenticationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  template_id
    string    鉴权模板id
  template_name
    string    鉴权模板名称
  create_time
    string    鉴权模板创建的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
  update_time
    string    鉴权模板最后一次修改的时间。格式：yyyyMMdd'T'HHmmss'Z'，如：20151212T121212Z。
  description
    string    鉴权模板的描述信息
  status
    string    **参数说明**：鉴权模板状态
    - ACTIVE：该鉴权模板为激活状态。
    - INACTIVE：该鉴权模板为停用状态。
  template_body.parameters
    object    **参数说明**：鉴权模板参数，目前平台预制了mqtt协议连接参数中的clientId，username与设备证书中的属性，参数名定义如下:
    - iotda::mqtt::client_id ：mqtt连接参数三元组中的Client Id
    - iotda::mqtt::username ：mqtt连接参数三元组中的User Name
    - iotda::certificate::country (国家/地区,C )
    - iotda::certificate::organization (组织,O)
    - iotda::certificate::organizational_unit (组织单位,OU)
    - iotda::certificate::distinguished_name_qualifier (可辨别名称限定符,dnQualifier)
    - iotda::certificate::state_name (省市,ST)
    - iotda::certificate::common_name (公用名,CN)
    - iotda::certificate::serial_number (序列号,serialNumber)
    - iotda::device::secret ：表示设备原始秘钥
  template_body.resources.device_id
    object    设备ID，json对象只能使用FunctionDefinition下的函数从parameters中获取设备ID的取值。
  template_body.resources.timestamp.type
    string    UNIX：表示为Unix时间戳秒级别长整数，FORMAT：表示为特定时间格式，需要在format字段中指定具体格式。
  template_body.resources.timestamp.pattern
    string    时间日期格式。
  template_body.resources.timestamp.value
    object    设备连接时具体时间戳值，可使用FunctionDefinition下的函数编程时间戳的取值，若想关闭时间戳校验则该字段值设置为空json:{}。
  template_body.resources.password
    object    mqtt认证密码，该字段只在设备认证方式为密码认证时生效，证书认证时无效，只能使用FunctionDefinition下的函数从parameters中编程密码的生成方式，平台比较函数解析结果与设备mqtt连接时携带的password是否相等，相等则认证通过。函数中必须包含设备原始秘钥参数${iotda::device::secret}，且只能在hash函数中使用。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "create_time": "20230810T070547Z",
  "description": "myTemplate",
  "status": "ACTIVE",
  "template_body": {
    "parameters": {
      "iotda::device::secret": {
        "type": "String"
      },
      "iotda::mqtt::client_id": {
        "type": "String"
      },
      "iotda::mqtt::username": {
        "type": "String"
      }
    },
    "resources": {
      "device_id": {
        "Fn::SplitSelect": [
          "${iotda::mqtt::username}",
          "\u0026",
          0
        ]
      },
      "password": {
        "Fn::HmacSHA256": [
          {
            "Fn::Sub": [
              "clientId${clientId}deviceName${deviceName}productKey${productKey}timestamp${timestamp}",
              {
                "clientId": {
                  "Fn::SplitSelect": [
                    "${iotda::mqtt::client_id}",
                    "|",
                    0
                  ]
                },
                "deviceName": {
                  "Fn::SplitSelect": [
                    "${iotda::mqtt::username}",
                    "\u0026",
                    0
                  ]
                },
                "productKey": {
                  "Fn::SplitSelect": [
                    "${iotda::mqtt::username}",
                    "\u0026",
                    1
                  ]
                },
                "timestamp": {
                  "Fn::SplitSelect": [
                    {
                      "Fn::SplitSelect": [
                        "${iotda::mqtt::client_id}",
                        "|",
                        2
                      ]
                    },
                    "=",
                    1
                  ]
                }
              }
            ]
          },
          "${iotda::device::secret}"
        ]
      },
      "timestamp": {
        "type": "UNIX",
        "value": {
          "Fn::MathDiv": [
            {
              "Fn::ParseLong": {
                "Fn::SplitSelect": [
                  {
                    "Fn::SplitSelect": [
                      "${iotda::mqtt::client_id}",
                      "|",
                      2
                    ]
                  },
                  "=",
                  1
                ]
              }
            },
            1000
          ]
        }
      }
    }
  },
  "template_id": "5c90fa7d3c4e4405e8525079",
  "template_name": "myTemplate",
  "update_time": "20230810T070547Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
