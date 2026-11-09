# ListBuiltInPolicyDefinitions

列出用户的内置策略

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/policy-definitions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，默认为"zh-cn"中文
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
```

## 请求示例

```bash
hcloud Config ListBuiltInPolicyDefinitions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value.[N].id
    string    策略id
  value.[N].name
    string    策略名字
  value.[N].display_name
    string    策略展示名
  value.[N].policy_type
    string    策略类型
  value.[N].description
    string    策略描述
  value.[N].policy_rule_type
    string    策略语法类型
  value.[N].policy_rule
    object    策略规则
  value.[N].trigger_type
    string    触发器类型，可选值：resource, period
  value.[N].keywords.[N]
    array<string>    关键字
  value.[N].default_resource_types.[N].provider
    string    云服务名称
  value.[N].default_resource_types.[N].type
    string    资源类型
  value.[N].parameters.{*}.name
    string    策略参数名字
  value.[N].parameters.{*}.description
    string    策略参数描述
  value.[N].parameters.{*}.allowed_values.[N]
    array<object>    策略参数允许值
  value.[N].parameters.{*}.default_value
    string    策略参数默认值
  value.[N].parameters.{*}.minimum
    number    策略参数的最小值，当参数类型为Integer或Float时生效。
  value.[N].parameters.{*}.maximum
    number    策略参数的最大值，当参数类型为Integer或Float时生效。
  value.[N].parameters.{*}.min_items
    integer    策略参数的最小项数，当参数类型为Array时生效。
  value.[N].parameters.{*}.max_items
    integer    策略参数的最大项数，当参数类型为Array时生效。
  value.[N].parameters.{*}.min_length
    integer    策略参数的最小字符串长度或每项的最小字符串长度，当参数类型为String或Array时生效。
  value.[N].parameters.{*}.max_length
    integer    策略参数的最大字符串长度或每项的最大字符串长度，当参数类型为String或Array时生效。
  value.[N].parameters.{*}.pattern
    string    策略参数的字符串正则要求或每项的字符串正则要求，当参数类型为String或Array时生效。
  value.[N].parameters.{*}.type
    string    策略参数类型
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 9,
    "next_marker": null
  },
  "value": [
    {
      "description": "已挂载的云硬盘未进行加密，视为“不合规”",
      "id": "5fa365476eed194ccb2c04d1",
      "keywords": [
        "evs",
        "ecs"
      ],
      "name": "volumes-encrypted-check",
      "parameters": {},
      "policy_rule": {
        "allOf": [
          {
            "comparator": "equals",
            "pattern": "evs",
            "value": "${resource().provider}"
          },
          {
            "comparator": "equals",
            "pattern": "volumes",
            "value": "${resource().type}"
          },
          {
            "comparator": "equals",
            "pattern": "in-use",
            "value": "${resource().properties.status}"
          },
          {
            "anyOf": [
              {
                "comparator": "notContainsKey",
                "pattern": "systemEncrypted",
                "value": "${resource().properties.metadata}"
              },
              {
                "comparator": "equals",
                "pattern": "0",
                "value": "${resource().properties.metadata.systemEncrypted}"
              }
            ]
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    },
    {
      "description": "指定一个标签，不具有此标签的资源，视为“不合规”",
      "id": "5fa9f89b6eed194ccb2c04db",
      "keywords": [
        "tag"
      ],
      "name": "required-tag-check",
      "parameters": {
        "specifiedTagKey": {
          "allowed_values": null,
          "default_value": null,
          "description": "the specified tag key",
          "name": null,
          "type": "String"
        },
        "specifiedTagValue": {
          "allowed_values": null,
          "default_value": null,
          "description": "The list of allowed tag value, permit all if empty",
          "name": null,
          "type": "Array"
        }
      },
      "policy_rule": {
        "anyOf": [
          {
            "comparator": "equals",
            "pattern": false,
            "value": "${contains(resource().tags, parameters('specifiedTagKey'))}"
          },
          {
            "allOf": [
              {
                "comparator": "greater",
                "pattern": 0,
                "value": "${length(parameters('specifiedTagValue'))}"
              },
              {
                "comparator": "notIn",
                "pattern": "${parameters('specifiedTagValue')}",
                "value": "${getValue(resource().tags, parameters('specifiedTagKey'))}"
              }
            ]
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    },
    {
      "description": "指定允许的云硬盘类型列表，云硬盘的类型不在指定的范围内，视为“不合规”",
      "id": "5fa265c0aa1e6afc05a0ff07",
      "keywords": [
        "ecs",
        "ims"
      ],
      "name": "allowed-images-by-id",
      "parameters": {
        "listOfAllowedImages": {
          "allowed_values": null,
          "default_value": null,
          "description": "The list of allowed image IDs",
          "name": null,
          "type": "Array"
        }
      },
      "policy_rule": {
        "allOf": [
          {
            "comparator": "equals",
            "pattern": "ecs",
            "value": "${resource().provider}"
          },
          {
            "comparator": "equals",
            "pattern": "cloudservers",
            "value": "${resource().type}"
          },
          {
            "comparator": "notIn",
            "pattern": "${parameters('listOfAllowedImages')}",
            "value": "${resource().properties.metadata.meteringImageId}"
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    },
    {
      "description": "云硬盘未挂载给任何云服务器，视为“不合规”",
      "id": "5fa36558aa1e6afc05a3d0a7",
      "keywords": [
        "evs"
      ],
      "name": "volume-inuse-check",
      "parameters": {},
      "policy_rule": {
        "allOf": [
          {
            "comparator": "equals",
            "pattern": "evs",
            "value": "${resource().provider}"
          },
          {
            "comparator": "equals",
            "pattern": "volumes",
            "value": "${resource().type}"
          },
          {
            "comparator": "equals",
            "pattern": "available",
            "value": "${resource().properties.status}"
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    },
    {
      "description": "指定允许的规格列表，云硬盘的规格不在指定的范围内，视为“不合规”",
      "id": "5fa3a1196eed194ccb2c04d7",
      "keywords": [
        "evs"
      ],
      "name": "allowed_volume_specs",
      "parameters": {
        "listOfAllowedSpecs": {
          "allowed_values": null,
          "default_value": null,
          "description": "The list of allowed disk specifications",
          "name": null,
          "type": "Array"
        }
      },
      "policy_rule": {
        "allOf": [
          {
            "comparator": "equals",
            "pattern": "evs",
            "value": "${resource().provider}"
          },
          {
            "comparator": "equals",
            "pattern": "volumes",
            "value": "${resource().type}"
          },
          {
            "comparator": "notIn",
            "pattern": "${parameters('listOfAllowedSpecs')}",
            "value": "${resource().properties.volumeType}"
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    },
    {
      "description": "ECS资源的规格不在指定的范围内，视为“不合规”",
      "id": "5f8d549bffeecc14f1fb522a",
      "keywords": [
        "ecs"
      ],
      "name": "allowed_ecs_flavors",
      "parameters": {
        "listOfAllowedFlavors": {
          "allowed_values": null,
          "default_value": null,
          "description": "The list of allowed flavor types",
          "name": null,
          "type": "Array"
        }
      },
      "policy_rule": {
        "allOf": [
          {
            "comparator": "equals",
            "pattern": "ecs",
            "value": "${resource().provider}"
          },
          {
            "comparator": "equals",
            "pattern": "cloudservers",
            "value": "${resource().type}"
          },
          {
            "comparator": "notIn",
            "pattern": "${parameters('listOfAllowedFlavors')}",
            "value": "${resource().properties.flavor.name}"
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    },
    {
      "description": "弹性公网IP未进行任何绑定，视为“不合规”",
      "id": "5fa3a1196eed194ccb2c04d5",
      "keywords": [
        "vpc"
      ],
      "name": "eip-unbound-check",
      "parameters": {},
      "policy_rule": {
        "allOf": [
          {
            "comparator": "equals",
            "pattern": "vpc",
            "value": "${resource().provider}"
          },
          {
            "comparator": "equals",
            "pattern": "publicips",
            "value": "${resource().type}"
          },
          {
            "comparator": "equals",
            "pattern": "DOWN",
            "value": "${resource().properties.status}"
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    },
    {
      "description": "ECS资源具有公网IP，视为“不合规”",
      "id": "5f8d5428ffeecc14f1fb5205",
      "keywords": [
        "ecs"
      ],
      "name": "ecs-instance-no-public-ip",
      "parameters": {},
      "policy_rule": {
        "allOf": [
          {
            "comparator": "equals",
            "pattern": "ecs",
            "value": "${resource().provider}"
          },
          {
            "comparator": "equals",
            "pattern": "cloudservers",
            "value": "${resource().type}"
          },
          {
            "comparator": "greater",
            "pattern": 0,
            "value": "${length(filter(resource().properties.addresses, lambda x: equals(x.OsExtIpsType, 'floating')))}"
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    },
    {
      "description": "指定虚拟私有云ID，不属于此VPC的ECS资源，视为“不合规”",
      "id": "5fa265c0aa1e6afc05a0ff10",
      "keywords": [
        "ecs",
        "vpc"
      ],
      "name": "ecs-instance-in-vpc",
      "parameters": {
        "vpcId": {
          "allowed_values": null,
          "default_value": null,
          "description": "VPC ID that contains the ECS instance",
          "name": null,
          "type": "String"
        }
      },
      "policy_rule": {
        "allOf": [
          {
            "comparator": "equals",
            "pattern": "ecs",
            "value": "${resource().provider}"
          },
          {
            "comparator": "equals",
            "pattern": "cloudservers",
            "value": "${resource().type}"
          },
          {
            "comparator": "notEquals",
            "pattern": "${parameters('vpcId')}",
            "value": "${resource().properties.metadata.vpcId}"
          }
        ]
      },
      "policy_rule_type": "dsl",
      "policy_type": "builtin"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
