# ShowProduct

This API is used by an application to query details of a product model that has been imported to the IoT platform, including the services, properties, and commands in the product model.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/products/{{product_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --product_id
    required    string    path    **Parameter description**: product ID, which uniquely identifies a product. It is allocated by the platform after the product is created on the platform.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --app_id
    optional    string    query    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space that the product to be queried belongs to. If this parameter is not specified, the product in the default resource space will be queried. If there is no product in the default resource space, the earliest created product will be queried. If you have multiple resource spaces and do not want to specify this parameter, contact Huawei technical engineers to combine your resource spaces.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

```bash
hcloud IoTDA ShowProduct --cli-profile=profileName --project_id=value --product_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    Resource space ID.
  app_name
    string    Resource space name.
  product_id
    string    Product ID, which uniquely identifies a product. It is allocated by the platform after the product is created on the platform.
  name
    string    Product name.
  device_type
    string    Device type.
  protocol_type
    string    Protocol used by a device. Options: **MQTT**, **CoAP**, **HTTP**, **HTTPS**, **Modbus**, **ONVIF**, **OPC-UA**, **OPC-DA**, **TCP**, **UDP**, and **Other**.
  data_format
    string    Format of the data reported by the device. Options: **json** and **binary**.
  manufacturer_name
    string    Manufacturer name.
  industry
    string    Industry to which the device belongs.
  description
    string    Product description.
  service_capabilities.[N].service_id
    string    **Parameter description**: service ID of the device. The value must be unique in a product.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, and special characters (_?'#().,&%@!-$) are allowed.
  service_capabilities.[N].service_type
    string    **Parameter description**: service type of the device.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, and special characters (_?'#().,&%@!-$) are allowed.
  service_capabilities.[N].properties.[N].property_name
    string    **Parameter description**: device property name. The value must be unique in the device service. If device property names are used as keys in the device shadow JSON file, the names cannot contain periods (.), dollar signs ($), and the null character (hexadecimal ASCII code 00). A device shadow file that contains these special characters cannot be updated.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  service_capabilities.[N].properties.[N].data_type
    string    **Parameter description**: data type of the device property.
    Options: **int**, **long**, **decimal**, **string**, **DateTime**, **jsonObject**, **enum**, **boolean**, and **string list**.
  service_capabilities.[N].properties.[N].required
    boolean    **Parameter description**: whether the device property is mandatory. The default value is **false**.
  service_capabilities.[N].properties.[N].enum_list.[N]
    array<string>    **Parameter description**: list of enumerated values of the device property.
  service_capabilities.[N].properties.[N].min
    string    **Parameter description**: minimum value of the device property.
    **Value length**: 1–16 characters
  service_capabilities.[N].properties.[N].max
    string    **Parameter description**: maximum value of the device property.
    **Value length**: 1–16 characters
  service_capabilities.[N].properties.[N].max_length
    integer    **Parameter description**: maximum length of the device property.
  service_capabilities.[N].properties.[N].step
    number    **Parameter description**: step of the device property.
  service_capabilities.[N].properties.[N].unit
    string    **Parameter description**: unit of the device property.
    **Value length**: a maximum of 16 characters
  service_capabilities.[N].properties.[N].method
    string    **Parameter description**: access mode of the device property.
    Options: **RWE**, **RW**, **RE**, **WE**, **E**, **W**, and **R**.
    - **R**: The property value can be read.
    - **W**: The property value can be written.
    - **E**: The property value can be subscribed to, that is, an event is reported when the property value changes.
  service_capabilities.[N].properties.[N].description
    string    **Parameter description**: description of the device property.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, spaces, and special characters (_?'#().,;&%@!-/) are allowed.
  service_capabilities.[N].properties.[N].default_value
    object    **Parameter description**: default value of the device property. If the default value is set, it will be written to the desired data of the device shadow when the product is used to create a device. When the device goes online, the default value will be delivered to the device.
  service_capabilities.[N].commands.[N].command_name
    string    **Parameter description**: device command name. The value must be unique in the device service.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  service_capabilities.[N].commands.[N].paras.[N].para_name
    string    **Parameter description**: parameter name.
    **Value**: The value can contain a maximum of 32 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  service_capabilities.[N].commands.[N].paras.[N].data_type
    string    **Parameter description**: data type of the parameter.
    Options: **int**, **long**, **decimal**, **string**, **DateTime**, **jsonObject**, **enum**, **boolean**, and **string list**.
  service_capabilities.[N].commands.[N].paras.[N].required
    boolean    **Parameter description**: whether the parameter is mandatory. The default value is **false**.
  service_capabilities.[N].commands.[N].paras.[N].enum_list.[N]
    array<string>    **Parameter description**: list of enumerated values of the parameter.
  service_capabilities.[N].commands.[N].paras.[N].min
    string    **Parameter description**: minimum value of the parameter.
    **Value length**: 1–16 characters
  service_capabilities.[N].commands.[N].paras.[N].max
    string    **Parameter description**: maximum value of the parameter.
    **Value length**: 1–16 characters
  service_capabilities.[N].commands.[N].paras.[N].max_length
    integer    **Parameter description**: maximum length of the parameter.
  service_capabilities.[N].commands.[N].paras.[N].step
    number    **Parameter description**: step of the parameter.
  service_capabilities.[N].commands.[N].paras.[N].unit
    string    **Parameter description**: unit of the parameter.
    **Value length**: a maximum of 16 characters
  service_capabilities.[N].commands.[N].paras.[N].description
    string    **Parameter description**: parameter description.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, spaces, and special characters (_?'#().,;&%@!-/) are allowed.
  service_capabilities.[N].commands.[N].responses.[N].response_name
    string    **Parameter description**: name of the device command response.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].para_name
    string    **Parameter description**: parameter name.
    **Value**: The value can contain a maximum of 32 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].data_type
    string    **Parameter description**: data type of the parameter.
    Options: **int**, **long**, **decimal**, **string**, **DateTime**, **jsonObject**, **enum**, **boolean**, and **string list**.
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].required
    boolean    **Parameter description**: whether the parameter is mandatory. The default value is **false**.
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].enum_list.[N]
    array<string>    **Parameter description**: list of enumerated values of the parameter.
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].min
    string    **Parameter description**: minimum value of the parameter.
    **Value length**: 1–16 characters
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].max
    string    **Parameter description**: maximum value of the parameter.
    **Value length**: 1–16 characters
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].max_length
    integer    **Parameter description**: maximum length of the parameter.
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].step
    number    **Parameter description**: step of the parameter.
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].unit
    string    **Parameter description**: unit of the parameter.
    **Value length**: a maximum of 16 characters
  service_capabilities.[N].commands.[N].responses.[N].paras.[N].description
    string    **Parameter description**: parameter description.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, spaces, and special characters (_?'#().,;&%@!-/) are allowed.
  service_capabilities.[N].events.[N].event_type
    string    **Parameter description**: device event type. The value must be unique in the device service.
    **Value**: The value can contain a maximum of 32 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  service_capabilities.[N].events.[N].paras.[N].para_name
    string    **Parameter description**: parameter name.
    **Value**: The value can contain a maximum of 32 characters. Only letters, digits, and special characters (_?'#().,&%@!-) are allowed.
  service_capabilities.[N].events.[N].paras.[N].data_type
    string    **Parameter description**: data type of the parameter.
    Options: **int**, **long**, **decimal**, **string**, **DateTime**, **jsonObject**, **enum**, **boolean**, and **string list**.
  service_capabilities.[N].events.[N].paras.[N].required
    boolean    **Parameter description**: whether the parameter is mandatory. The default value is **false**.
  service_capabilities.[N].events.[N].paras.[N].enum_list.[N]
    array<string>    **Parameter description**: list of enumerated values of the parameter.
  service_capabilities.[N].events.[N].paras.[N].min
    string    **Parameter description**: minimum value of the parameter.
    **Value length**: 1–16 characters
  service_capabilities.[N].events.[N].paras.[N].max
    string    **Parameter description**: maximum value of the parameter.
    **Value length**: 1–16 characters
  service_capabilities.[N].events.[N].paras.[N].max_length
    integer    **Parameter description**: maximum length of the parameter.
  service_capabilities.[N].events.[N].paras.[N].step
    number    **Parameter description**: step of the parameter.
  service_capabilities.[N].events.[N].paras.[N].unit
    string    **Parameter description**: unit of the parameter.
    **Value length**: a maximum of 16 characters
  service_capabilities.[N].events.[N].paras.[N].description
    string    **Parameter description**: parameter description.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, spaces, and special characters (_?'#().,;&%@!-/) are allowed.
  service_capabilities.[N].description
    string    **Parameter description**: description of the device service.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, spaces, and special characters (_?'#().,;&%@!-/) are allowed.
  service_capabilities.[N].option
    string    **Parameter description**: whether the device service is mandatory. Currently, this field is not a functional field and is used only for identification.
    **Options**:
    - **Master**: master service
    - **Mandatory**: mandatory service
    - **Optional**: optional service
    The default value is **Optional**.
  create_time
    string    Time when a product was created on the platform. The format is yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
