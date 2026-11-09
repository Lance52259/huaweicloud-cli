# CreateBindingDevice

This API is used to bind an MFA device.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3.0/OS-MFA/mfa-devices/bind`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --authentication_code_first
    required    string    body    Verification code 1.
  --authentication_code_second
    required    string    body    Verification code 2.
  --serial_number
    required    string    body    Serial number of the virtual MFA device.
  --user_id
    required    string    body    ID of the user to whom you will bind the virtual MFA device.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateBindingDevice/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateBindingDevice/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "authentication_code_first": "string",
    "authentication_code_second": "string",
    "serial_number": "string",
    "user_id": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateBindingDevice/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 409)

```json
{
  "error_code": "IAM.0005",
  "error_msg": "Conflict occurred when attempting to store %(type)s - %(details)s."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
