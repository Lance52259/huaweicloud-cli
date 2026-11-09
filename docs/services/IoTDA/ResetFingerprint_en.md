# ResetFingerprint

This API is used by an application to reset a device fingerprint. A device fingerprint will be reset to the specified one. If a device fingerprint is not specified, it is set to the certificate fingerprint used when the device is connected to the platform for the first time.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/devices/{{device_id}}/reset-fingerprint`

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
  --fingerprint
    optional    string    body    **Parameter description**: device fingerprint. If this parameter is specified, the platform resets the device fingerprint to the specified value. If this parameter is not specified, the device fingerprint is set to the certificate fingerprint used when the device is connected to the platform for the first time.
    **Value**: The value is a string of 40 or 64 hexadecimal characters.
  --fingerprint_type
    optional    string    body    **Parameter description**: resetFingerprint type。**Value**： - PRIMARY:reset master fingerprint。 primary fingerprint, primary fingerprint used for device access authentication. - SECONDARY:reset secondary fingerprint。secondary fingerprint，secondary fingerprint used when the master fingerprint fails to pass the authentication.
  --force_disconnect
    optional    boolean    body    **Parameter description**: whether to forcibly disconnect a device. Only long-connection devices are supported. The default value is **false**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ResetFingerprint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ResetFingerprint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fingerprint": "dc0f1016f495157344ac5f1296335cff725ef22f",
    "fingerprint_type": "PRIMARY",
    "force_disconnect": false
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ResetFingerprint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  device_id
    string    Device ID, used to uniquely identify a device. The value of this parameter is specified during device registration or allocated by the platform. If the value is allocated by the platform, the value is in the format of *[product_id]*_*[node_id]*.
  fingerprint
    string    Device fingerprint.
  fingerprint_type
    string    **Parameter description**: resetFingerprint type。**Value**： - PRIMARY:reset master fingerprint。 primary fingerprint, primary fingerprint used for device access authentication. - SECONDARY:reset secondary fingerprint。secondary fingerprint，secondary fingerprint used when the master fingerprint fails to pass the authentication.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
  "fingerprint": "dc0f1016f495157344ac5f1296335cff725ef22f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
