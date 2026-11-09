# AddBridge

This API is used by an application to create a bridge on the IoT platform. Only the created bridge can connect to the platform.
- An instance supports a maximum of 20 bridges.
- This API is supported only by **standard and enterprise editions**.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/bridges`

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
  --bridge_name
    required    string    body    Bridge name.
  --bridge_id
    optional    string    body    Bridge ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA AddBridge --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA AddBridge --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bridge_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
    "bridge_name": "dianabridge"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA AddBridge --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  bridge_id
    string    Bridge ID, which uniquely identifies a bridge. The value of this parameter is specified during bridge registration or allocated by the platform.
  bridge_name
    string    Bridge name.
  auth_info.auth_type
    string    Authentication mode. Currently, secret authentication (SECRET) is supported. If you use secret authentication, specify the **secret** parameter. If **auth_type** is not set, the secret authentication is used.
  auth_info.secret
    string    Bridge secret. This parameter is mandatory when **auth_type** is **SECRET**.
  create_time
    string    Time when the bridge was registered on the platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "auth_info": {
    "auth_type": "SECRET",
    "secret": "3b935a250c50dc2c6d481d048cefdc3c"
  },
  "bridge_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "bridge_name": "dianabridge"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
