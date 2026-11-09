# ResetBridgeSecret

This API is used by an application to reset the bridge secret on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/bridges/{{bridge_id}}/reset-secret`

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
  --bridge_id
    required    string    path    Bridge ID.
  --force_disconnect
    optional    boolean    body    Whether to forcibly disconnect a bridge. Only persistent connections are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ResetBridgeSecret --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ResetBridgeSecret --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "force_disconnect": false
  },
  "path": {
    "bridge_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ResetBridgeSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bridge_id
    string    Bridge ID.
  secret
    string    Bridge secret.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bridge_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "secret": "3b935a250c50dc2c6d481d048cefdc3c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
