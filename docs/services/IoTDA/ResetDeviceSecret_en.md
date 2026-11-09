# ResetDeviceSecret

This API is used by an application to reset a device secret. If the request contains a secret, the platform resets the device secret to the specified secret. If the request does not contain a secret, the platform automatically generates a new random secret and returns it.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices/{{device_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --device_id
    required    string    path    **Parameter description**: device ID, which uniquely identifies a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --action_id
    required    string    query    **Parameter description**: operation performed on a device.
    **Options**:
    - **resetSecret**: resetting the secret. Note: Due to protocol restrictions, NB-IoT device secrets must be hexadecimal values.
  --force_disconnect
    optional    boolean    body    **Parameter description**: whether to forcibly disconnect a device. Only long-connection devices are supported. The default value is **false**.
  --secret
    optional    string    body    **Parameter description**: device secret. When this parameter is specified, the platform resets the device secret to the specified value. If this parameter is not specified, the platform automatically generates a device secret.
    **Value**: The value can contain 8 to 32 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --secret_type
    optional    string    body    **Parameter description**:。 **Value**: - PRIMARY：reset master secret。Primary secret used for device access authentication.。 - SECONDARY：reset secondary secret。Secondary secret used when the master secret fails to pass the authentication and does not take effect for devices connected through CoAP.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ResetDeviceSecret --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ResetDeviceSecret --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "force_disconnect": false,
    "secret": "3b935a250c50dc2c6d481d048cefdc3c",
    "secret_type": "PRIMARY"
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ResetDeviceSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  device_id
    string    Device ID, used to uniquely identify a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
  secret
    string    Device secret.
  secret_type
    string    **Parameter description**:。 **Value**: - PRIMARY:reset master secret。Primary secret used for device access authentication.。 - SECONDARY:reset secondary secret。Secondary secret used when the master secret fails to pass the authentication and does not take effect for devices connected through CoAP.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "secret": "3b935a250c50dc2c6d481d048cefdc3c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
