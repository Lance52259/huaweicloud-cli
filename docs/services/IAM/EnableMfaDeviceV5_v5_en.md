# EnableMfaDeviceV5

This API is used to enable a specified virtual MFA device and associate it with a specified IAM user.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/mfa-devices/enable`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --authentication_code_first
    required    string    body    Verification code sent by a device.
  --authentication_code_second
    required    string    body    Subsequent verification code sent by a device.
  --serial_number
    required    string    body    Serial number of a virtual MFA device.
  --user_id
    required    string    body    IAM user ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM EnableMfaDeviceV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM EnableMfaDeviceV5/v5 --skeleton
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
hcloud IAM EnableMfaDeviceV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
