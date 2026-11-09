# CreateProvisioningTemplate

应用服务器可调用此接口在物联网平台创建一个预调配模板。用户的设备未在平台注册时，可以通过预调配模板在设备首次接入物联网平台时将设备信息自动注册到物联网平台。
- 该预调配模板至少需要绑定到一个设备CA证书下才能生效。
- 一个实例最多可有10个预调配模板。
- 仅标准版实例、企业版实例支持该接口调用，基础版不支持。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/provisioning-templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --template_body.parameters
    required    object    body    **参数说明**：预调配模板参数， ，配置格式为{"parameter":{"type":"String"}} ，其中parameter目前支持从预调配设备的证书的使用者字段提取内容，证书必须包含模板中定义的所有参数值，华为云IoT平台定义了可在预调配模板中声明和引用的如下参数:
    - iotda::certificate::country (国家/地区,C )
    - iotda::certificate::organization (组织,O)
    - iotda::certificate::organizational_unit (组织单位,OU)
    - iotda::certificate::distinguished_name_qualifier (可辨别名称限定符,dnQualifier)
    - iotda::certificate::state_name (省市,ST)
    - iotda::certificate::common_name (公用名,CN)
    - iotda::certificate::serial_number (序列号,serialNumber)
    
    type描述parameter的类型，目前仅支持string。
    
    配置样例：
    
    '{"iotda::certificate::country":{"type":"String"},
    
    "iotda::certificate::organization":{"type":"String"},
    
    "iotda::certificate::organizational_unit":{"type":"String"},
    
    "iotda::certificate::distinguished_name_qualifier":{"type":"String"},
    
    "iotda::certificate::state_name":{"type":"String"},
    
    "iotda::certificate::common_name":{"type":"String"},
    
    "iotda::certificate::serial_number":{"type":"String"}}'
  --template_body.resources.device.node_id.ref
    required    string    body    参数引用名称
  --template_body.resources.device.product_id
    required    object    body    **参数说明**：设备所属的产品id，可以是一个明确的静态字符串id，也可以是动态的模板参数引用
    - 明确的静态字符串："642bf260f2f9030e44210d8d"。**取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。"
    - 参数引用: {"ref" : "iotda::certificate::country"}
  --template_name
    required    string    body    **参数说明**：预调配模板名称。
    **取值范围**：长度不超过128，只允许中文、字母、数字、下划线（_）、连接符（-）的组合。
  --description
    optional    string    body    **参数说明**：预调配模板的描述信息。
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  --template_body.resources.device.device_id.ref
    optional    string    body    参数引用名称
  --template_body.resources.device.device_name.ref
    optional    string    body    参数引用名称
  --template_body.resources.device.tags.[N].tag_key
    optional    object    body    **参数说明**：标签键名称，可以是一个明确的静态字符串，也可以是动态的模板参数引用
    - 明确的静态字符串："myTagKey"。**取值范围**：长度不超过64，只允许中文、字母、数字、以及_.-等字符的组合
    - 参数引用: {"ref" : "iotda::certificate::country"}
  --template_body.resources.device.tags.[N].tag_value
    optional    object    body    **参数说明**：标签值，可以是一个明确的静态字符串，也可以是动态的模板参数引用
    - 明确的静态字符串："myTagValue"。**取值范围**：长度不超过128，只允许中文、字母、数字、以及_.-等字符的组合。
    - 参数引用: {"ref" : "iotda::certificate::country"}
  --template_body.resources.policy.policy_ids.[N]
    optional    array<string>    body    **参数说明**：设备需要绑定的策略id列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateProvisioningTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateProvisioningTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "myTemplate",
    "template_body": {
      "parameters": "{\"iotda::certificate::country\":{\"type\":\"String\"},\"iotda::certificate::organization\":{\"type\":\"String\"},\"iotda::certificate::organizational_unit\":{\"type\":\"String\"},\"iotda::certificate::distinguished_name_qualifier\":{\"type\":\"String\"},\"iotda::certificate::state_name\":{\"type\":\"String\"},\"iotda::certificate::common_name\":{\"type\":\"String\"},\"iotda::certificate::serial_number\":{\"type\":\"String\"}}",
      "resources": {
        "device": {
          "device_id": {
            "ref": "string"
          },
          "device_name": {
            "ref": "string"
          },
          "node_id": {
            "ref": "string"
          },
          "product_id": "642bf260f2f9030e44210d8d",
          "tags": [
            {
              "tag_key": "myTagKey",
              "tag_value": {
                "ref": "iotda::certificate::country"
              }
            }
          ]
        },
        "policy": {
          "policy_ids": [
            {}
          ]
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
hcloud IoTDA CreateProvisioningTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  template_id
    string    **参数说明**：预调配模板ID。
  template_name
    string    **参数说明**：预调配模板名称。
    **取值范围**：长度不超过128，只允许中文、字母、数字、下划线（_）、连接符（-）的组合。
  description
    string    **参数说明**：预调配模板的描述信息。
    **取值范围**：长度不超过2048，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合
  template_body.parameters
    object    **参数说明**：预调配模板参数， ，配置格式为{"parameter":{"type":"String"}} ，其中parameter目前支持从预调配设备的证书的使用者字段提取内容，证书必须包含模板中定义的所有参数值，华为云IoT平台定义了可在预调配模板中声明和引用的如下参数:
    - iotda::certificate::country (国家/地区,C )
    - iotda::certificate::organization (组织,O)
    - iotda::certificate::organizational_unit (组织单位,OU)
    - iotda::certificate::distinguished_name_qualifier (可辨别名称限定符,dnQualifier)
    - iotda::certificate::state_name (省市,ST)
    - iotda::certificate::common_name (公用名,CN)
    - iotda::certificate::serial_number (序列号,serialNumber)
    
    type描述parameter的类型，目前仅支持string。
    
    配置样例：
    
    '{"iotda::certificate::country":{"type":"String"},
    
    "iotda::certificate::organization":{"type":"String"},
    
    "iotda::certificate::organizational_unit":{"type":"String"},
    
    "iotda::certificate::distinguished_name_qualifier":{"type":"String"},
    
    "iotda::certificate::state_name":{"type":"String"},
    
    "iotda::certificate::common_name":{"type":"String"},
    
    "iotda::certificate::serial_number":{"type":"String"}}'
  template_body.resources.device.device_name.ref
    string    参数引用名称
  template_body.resources.device.device_id.ref
    string    参数引用名称
  template_body.resources.device.node_id.ref
    string    参数引用名称
  template_body.resources.device.product_id
    object    **参数说明**：设备所属的产品id，可以是一个明确的静态字符串id，也可以是动态的模板参数引用
    - 明确的静态字符串："642bf260f2f9030e44210d8d"。**取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。"
    - 参数引用: {"ref" : "iotda::certificate::country"}
  template_body.resources.device.tags.[N].tag_key
    object    **参数说明**：标签键名称，可以是一个明确的静态字符串，也可以是动态的模板参数引用
    - 明确的静态字符串："myTagKey"。**取值范围**：长度不超过64，只允许中文、字母、数字、以及_.-等字符的组合
    - 参数引用: {"ref" : "iotda::certificate::country"}
  template_body.resources.device.tags.[N].tag_value
    object    **参数说明**：标签值，可以是一个明确的静态字符串，也可以是动态的模板参数引用
    - 明确的静态字符串："myTagValue"。**取值范围**：长度不超过128，只允许中文、字母、数字、以及_.-等字符的组合。
    - 参数引用: {"ref" : "iotda::certificate::country"}
  template_body.resources.policy.policy_ids.[N]
    array<string>    **参数说明**：设备需要绑定的策略id列表
  create_time
    string    在物联网平台创建预调配模板的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  update_time
    string    在物联网平台更新预调配模板的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "create_time": "20230810T070547Z",
  "description": "myTemplate",
  "template_body": {
    "parameters": {
      "iotda::certificate::common_name": {
        "type": "String"
      },
      "iotda::certificate::country": {
        "type": "String"
      },
      "iotda::certificate::distinguished_name_qualifier": {
        "type": "String"
      },
      "iotda::certificate::organization": {
        "type": "String"
      },
      "iotda::certificate::organizational_unit": {
        "type": "String"
      },
      "iotda::certificate::serial_number": {
        "type": "String"
      },
      "iotda::certificate::state_name": {
        "type": "String"
      }
    },
    "resources": {
      "device": {
        "device_name": {
          "ref": "iotda::certificate::organization"
        },
        "node_id": {
          "ref": "iotda::certificate::common_name"
        },
        "product_id": {
          "ref": "iotda::certificate::organization"
        }
      },
      "policy": {
        "policy_ids": [
          "5c90fa7d3c4e4405e8525079"
        ]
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
