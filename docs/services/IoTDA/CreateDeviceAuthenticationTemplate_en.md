# CreateDeviceAuthenticationTemplate

This API is used by an application to create a device authentication template on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/device-authentication-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. Log in to the IoTDA console and choose **Overview** in the navigation pane to check the instance ID.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain.
  --template_body.parameters
    required    object    body    **Parameter description**: authentication template parameters. The clientId, username, and device certificate attributes in the MQTT connection parameters are preset on the platform.
    - **iotda::mqtt::client_id**: client ID in the MQTT connection parameter triplet
    - **iotda::mqtt::username**: username in the MQTT connection parameter triplet
    - **iotda::certificate::country**: country/region, C
    - **iotda::certificate::organization**: organization, O
    - **iotda::certificate::organizational_unit**: organizational unit, OU
    - **iotda::certificate::distinguished_name_qualifier**: distinguishable name qualifier, dnQualifier
    - **iotda::certificate::state_name**: province and city, ST
    - **iotda::certificate::common_name**: common name, CN
    - **iotda::certificate::serial_number**: serial number, serialNumber
    - **iotda::device::secret**: original secret of a device
  --template_body.resources.device_id
    required    object    body    Device ID. The JSON object can obtain the device ID from parameters only by using the function under FunctionDefinition.
  --template_name
    required    string    body    **Parameter description**: name of an authentication template.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --description
    optional    string    body    **Parameter description**: description of an authentication template.
    **Value**: The value can contain a maximum of 2,048 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  --status
    optional    string    body    **Parameter description**: whether the authentication template is activated. Only one authentication template can be active at a time.
    - **ACTIVE**: The authentication template is enabled.
    - **INACTIVE** (default): The authentication template is disabled.
  --template_body.resources.password
    optional    object    body    The MQTT authentication password is required for password authentication mode, not for certificate authentication mode. To generate the password from the parameters, use the FunctionDefinition function. The platform verifies that the parsed function result matches the MQTT connection password for successful authentication. The function must contain the device original secret parameter *${iotda::device::secret}* and can be used only in the hash function.
  --template_body.resources.timestamp.pattern
    optional    string    body    Date and time format.
  --template_body.resources.timestamp.type
    optional    string    body    **UNIX**: Unix timestamp, which is a long integer at the second level. **FORMAT**: time format specified in the format field.
  --template_body.resources.timestamp.value
    optional    object    body    Timestamp of the device connection. You can use the FunctionDefinition function to generate the timestamp. To disable timestamp verification, leave this field empty (**{}**).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateDeviceAuthenticationTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateDeviceAuthenticationTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateDeviceAuthenticationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  template_id
    string    Authentication template ID.
  template_name
    string    Authentication template name.
  create_time
    string    Time when an authentication template is created. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  update_time
    string    Time when the authentication template was last modified. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  description
    string    Description of an authentication template.
  status
    string    **Parameter description**: authentication template status.
    - **ACTIVE**: The authentication template is enabled.
    - **INACTIVE**: The authentication template is disabled.
  template_body.parameters
    object    **Parameter description**: authentication template parameters. The clientId, username, and device certificate attributes in the MQTT connection parameters are preset on the platform.
    - **iotda::mqtt::client_id**: client ID in the MQTT connection parameter triplet
    - **iotda::mqtt::username**: username in the MQTT connection parameter triplet
    - **iotda::certificate::country**: country/region, C
    - **iotda::certificate::organization**: organization, O
    - **iotda::certificate::organizational_unit**: organizational unit, OU
    - **iotda::certificate::distinguished_name_qualifier**: distinguishable name qualifier, dnQualifier
    - **iotda::certificate::state_name**: province and city, ST
    - **iotda::certificate::common_name**: common name, CN
    - **iotda::certificate::serial_number**: serial number, serialNumber
    - **iotda::device::secret**: original secret of a device
  template_body.resources.device_id
    object    Device ID. The JSON object can obtain the device ID from parameters only by using the function under FunctionDefinition.
  template_body.resources.timestamp.type
    string    **UNIX**: Unix timestamp, which is a long integer at the second level. **FORMAT**: time format specified in the format field.
  template_body.resources.timestamp.pattern
    string    Date and time format.
  template_body.resources.timestamp.value
    object    Timestamp of the device connection. You can use the FunctionDefinition function to generate the timestamp. To disable timestamp verification, leave this field empty (**{}**).
  template_body.resources.password
    object    The MQTT authentication password is required for password authentication mode, not for certificate authentication mode. To generate the password from the parameters, use the FunctionDefinition function. The platform verifies that the parsed function result matches the MQTT connection password for successful authentication. The function must contain the device original secret parameter *${iotda::device::secret}* and can be used only in the hash function.
```

## Output Examples

### Successful response example (HTTP 201)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
