# AddDeviceGroup

This API is used by an application to create a device group. Up to 1000 device groups, including parent device groups and child device groups, can be created in a Huawei Cloud account. The maximum number of group levels is five. It means that the relationship tree of groups can have up to five levels.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/device-group`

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
    optional    string    body    **Parameter description**: resource space ID. This parameter is optional. If you have multiple resource spaces, you can use this parameter to specify the resource space to which the device group to create will belong. If this parameter is not specified, the device group to create will belong to the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0).
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --description
    optional    string    body    **Parameter description**: device group description.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and question marks (?) are allowed. '#().,& %@!-.
  --dynamic_group_rule
    optional    string    body    **Parameter description**: The syntax of dynamic device group rules is the same as that of advanced search. You only need to fill in the **where** clause.
  --group_type
    optional    string    body    **Parameter description**: device group type. A static device group is used by default. When a dynamic device group is used, enter the dynamic device group rule.
  --name
    optional    string    body    **Parameter description**: device group name, which must be unique in a single resource space.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and question marks (?) are allowed. '#().,& %@!-.
  --super_group_id
    optional    string    body    **Parameter description**: ID of the parent device group. If this parameter is carried, a child device group is created under the parent device group.
    **Value**: The value can contain a maximum of 36 characters, including hexadecimal strings and hyphens (-).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA AddDeviceGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA AddDeviceGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "description": "GroupA",
    "dynamic_group_rule": "device_id = 'testDeviceId' and node_id = 'testNodeId'",
    "group_type": "STATIC",
    "name": "GroupA",
    "super_group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA AddDeviceGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  group_id
    string    Device group ID. The ID is unique and is allocated by the platform during device group creation.
  name
    string    Device group name, which must be unique in a single resource space.
  description
    string    Device group description.
  super_group_id
    string    ID of the parent device group.
  group_type
    string    Device group type, which can be dynamic or static.
  dynamic_group_rule
    string    Dynamic device group rule.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "description": "GroupA",
  "group_id": "04ed32dc1b0025b52fe3c01a27c2babc",
  "group_type": "STATIC",
  "name": "GroupA",
  "super_group_id": "04ed32dc1b0025b52fe3c01a27c2b0a8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
