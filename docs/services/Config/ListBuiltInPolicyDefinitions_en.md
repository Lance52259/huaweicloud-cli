# ListBuiltInPolicyDefinitions

This API is used to query built-in policies.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/policy-definitions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Specifies the language of the information to return. The default value is zh-cn.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
```

## Examples

```bash
hcloud Config ListBuiltInPolicyDefinitions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  value.[N].id
    string    Specifies the policy ID.
  value.[N].name
    string    Specifies the policy name.
  value.[N].display_name
    string    Specifies the policy display name.
  value.[N].policy_type
    string    Specifies the policy type.
  value.[N].description
    string    Specifies the policy description.
  value.[N].policy_rule_type
    string    Specifies the policy syntax type.
  value.[N].policy_rule
    object    Specify the policy rule.
  value.[N].trigger_type
    string    Specify the trigger type. The options are "resource" and "period"
  value.[N].keywords.[N]
    array<string>    Specifies the keyword.
  value.[N].default_resource_types.[N].provider
    string    Specifies the resource provider.
  value.[N].default_resource_types.[N].type
    string    Specifies the resource type.
  value.[N].parameters.{*}.name
    string    Specify the policy parameter name.
  value.[N].parameters.{*}.description
    string    Specify the policy parameter description.
  value.[N].parameters.{*}.allowed_values.[N]
    array<object>    Specifies allowed values of the policy parameter.
  value.[N].parameters.{*}.default_value
    string    Specifies the default value of the policy parameter.
  value.[N].parameters.{*}.minimum
    number    Specifies the minimum value of the policy parameter.
  value.[N].parameters.{*}.maximum
    number    Specifies the maximum value of the policy parameter.
  value.[N].parameters.{*}.min_items
    integer    Specifies the minimum number of the policy parameter.
  value.[N].parameters.{*}.max_items
    integer    Specifies the maximum number of the policy parameter.
  value.[N].parameters.{*}.min_length
    integer    Specifies the minimum string length for policy parameters or for each item.
  value.[N].parameters.{*}.max_length
    integer    Specifies the maximum string length for policy parameters or for each item.
  value.[N].parameters.{*}.pattern
    string    Specifies the pattern for policy parameters or for each item.
  value.[N].parameters.{*}.type
    string    Specifies the type of the policy parameter.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 9,
    "next_marker": null
  },
  "value": [
    {
      "description": "The mounted EVS disk is non-compliant if it is not encrypted.",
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
      "description": "Specify a tag. The resource is non-compliant if it does not contain a specific tag.",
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
      "description": "Specify a list of allowed image IDs. The ECS resource is non-compliant if the image it used is not in the allowed list.",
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
      "description": "The EVS disk is non-compliant if it is unmounted.",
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
      "description": "Specify a list of allowed EVS disk specifications. The EVS disk is non-compliant if its volume type is not in the allowed list.",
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
      "description": "The ECS resource is non-compliant if its flavor type is not in the allowed list.",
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
      "description": "The ECS resource is non-compliant if it binds a public IP.",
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
      "description": "The ECS resource is non-compliant if it binds a public IP.",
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
      "description": "Specify a VPC ID. The ECS resource is non-compliant if it is not in a specific VPC.",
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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
