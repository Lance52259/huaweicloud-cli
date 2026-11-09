# CreateProvisioningTemplate

This API is used by an application to create a pre-provisioning template on the IoT platform. For a device not registered, you can use a pre-provisioning template to automatically register the device information on the IoT platform when the device connects to the platform for the first time.
- A pre-provisioning template takes effect only after it is bound to at least one device CA certificate.
- An instance can have a maximum of 10 pre-provisioning templates.
- This API is supported only by standard and enterprise editions.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/provisioning-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0121.html)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    SP user token. Obtain it by calling the IoBPS service.
  --template_body.parameters
    required    object    body    **Parameter description**: pre-provisioning template parameters, which can be extracted from the user fields of pre-provisioning device certificates. The configuration format is {"*parameter*":{"type":"String"}}. Huawei Cloud IoT platform defines the parameters that can be declared and referenced in pre-provisioning templates. A device certificate must contain the parameters referenced in the template.
    - **iotda::certificate::country**: country/region, C
    - **iotda::certificate::organization**: organization, O
    - **iotda::certificate::organizational_unit**: organizational unit, OU
    - **iotda::certificate::distinguished_name_qualifier**: distinguishable name qualifier, dnQualifier
    - **iotda::certificate::state_name**: province, ST
    - **iotda::certificate::common_name**: common name, CN
    - **iotda::certificate::serial_number**: serial number, serialNumber
    
    **type** indicates the parameter type. Currently, only **String** is supported.
    
    Configuration example:
    
    '{"iotda::certificate::country":{"type":"String"},
    
    "iotda::certificate::organization":{"type":"String"},
    
    "iotda::certificate::organizational_unit":{"type":"String"},
    
    "iotda::certificate::distinguished_name_qualifier":{"type":"String"},
    
    "iotda::certificate::state_name":{"type":"String"},
    
    "iotda::certificate::common_name":{"type":"String"},
    
    "iotda::certificate::serial_number":{"type":"String"}}'
  --template_body.resources.device.node_id.ref
    required    string    body    Parameter reference name.
  --template_body.resources.device.product_id
    required    object    body    **Parameter description**: ID of the product to which the device belongs. The value can be a static string ID or dynamic parameters referenced from the template.
    - Static string: **642bf260f2f9030e44210d8d**. **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. "
    - Parameter reference: {"ref": "iotda::certificate::country"}
  --template_name
    required    string    body    **Parameter description**: name of the pre-provisioning template.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --description
    optional    string    body    **Parameter description**: description of the pre-provisioning template.
    **Value**: The value can contain a maximum of 2,048 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --template_body.resources.device.device_id.ref
    optional    string    body    Parameter reference name.
  --template_body.resources.device.device_name.ref
    optional    string    body    Parameter reference name.
  --template_body.resources.device.tags.[N].tag_key
    optional    object    body    **Parameter description**: tag key name. The value can be a static string or dynamic parameters referenced from the template.
    - Static string: **myTagKey**. **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
    - Parameter reference: {"ref": "iotda::certificate::country"}
  --template_body.resources.device.tags.[N].tag_value
    optional    object    body    **Parameter description**: tag value. The value can be a static string or dynamic parameters referenced from the template.
    - Static string: "myTagValue". **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
    - Parameter reference: {"ref": "iotda::certificate::country"}
  --template_body.resources.policy.policy_ids.[N]
    optional    array<string>    body    **Parameter description**: ID list of policies to be bound to a device.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateProvisioningTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateProvisioningTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateProvisioningTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  template_id
    string    **Parameter description**: ID of the pre-provisioning template.
  template_name
    string    **Parameter description**: name of the pre-provisioning template.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  description
    string    **Parameter description**: description of the pre-provisioning template.
    **Value**: The value can contain a maximum of 2,048 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  template_body.parameters
    object    **Parameter description**: pre-provisioning template parameters, which can be extracted from the user fields of pre-provisioning device certificates. The configuration format is {"*parameter*":{"type":"String"}}. Huawei Cloud IoT platform defines the parameters that can be declared and referenced in pre-provisioning templates. A device certificate must contain the parameters referenced in the template.
    - **iotda::certificate::country**: country/region, C
    - **iotda::certificate::organization**: organization, O
    - **iotda::certificate::organizational_unit**: organizational unit, OU
    - **iotda::certificate::distinguished_name_qualifier**: distinguishable name qualifier, dnQualifier
    - **iotda::certificate::state_name**: province, ST
    - **iotda::certificate::common_name**: common name, CN
    - **iotda::certificate::serial_number**: serial number, serialNumber
    
    **type** indicates the parameter type. Currently, only **String** is supported.
    
    Configuration example:
    
    '{"iotda::certificate::country":{"type":"String"},
    
    "iotda::certificate::organization":{"type":"String"},
    
    "iotda::certificate::organizational_unit":{"type":"String"},
    
    "iotda::certificate::distinguished_name_qualifier":{"type":"String"},
    
    "iotda::certificate::state_name":{"type":"String"},
    
    "iotda::certificate::common_name":{"type":"String"},
    
    "iotda::certificate::serial_number":{"type":"String"}}'
  template_body.resources.device.device_name.ref
    string    Parameter reference name.
  template_body.resources.device.device_id.ref
    string    Parameter reference name.
  template_body.resources.device.node_id.ref
    string    Parameter reference name.
  template_body.resources.device.product_id
    object    **Parameter description**: ID of the product to which the device belongs. The value can be a static string ID or dynamic parameters referenced from the template.
    - Static string: **642bf260f2f9030e44210d8d**. **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. "
    - Parameter reference: {"ref": "iotda::certificate::country"}
  template_body.resources.device.tags.[N].tag_key
    object    **Parameter description**: tag key name. The value can be a static string or dynamic parameters referenced from the template.
    - Static string: **myTagKey**. **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
    - Parameter reference: {"ref": "iotda::certificate::country"}
  template_body.resources.device.tags.[N].tag_value
    object    **Parameter description**: tag value. The value can be a static string or dynamic parameters referenced from the template.
    - Static string: "myTagValue". **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
    - Parameter reference: {"ref": "iotda::certificate::country"}
  template_body.resources.policy.policy_ids.[N]
    array<string>    **Parameter description**: ID list of policies to be bound to a device.
  create_time
    string    Time when a pre-provisioning template is created on the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  update_time
    string    Time when the pre-provisioning template is updated in the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
