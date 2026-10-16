# ListOtpDevicesByUserId

Queries OTP devices of a user.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/users/{{user_id}}/otp-devices`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    required    string    path    User ID.
```

## Examples

```bash
hcloud Workspace ListOtpDevicesByUserId --cli-profile=profileName --project_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  otp_devices.[N].id
    string    User's OTP device ID.
  otp_devices.[N].user_id
    string    User ID.
  otp_devices.[N].user_name
    string    Username.
  otp_devices.[N].status
    string    User's OTP device status.
    - **UNREGISTER**: unbound
    - **REGISTERED**: bound
  otp_devices.[N].create_time
    string    Time when a user's OTP device is bound.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "otp_devices": [
    {
      "create_time": "2020-04-10 06:45:14",
      "id": "5311a768c22f4d30914fe50ffdfd1ba5",
      "status": "UNREGISTER",
      "user_id": "8a2c3f9579d240820179d51e6caf0001",
      "user_name": "zhangsan"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
