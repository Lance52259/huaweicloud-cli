# BatchDeleteOtpDevices

Unbinds an OTP device from a user.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/users/{{user_id}}/otp-devices`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    required    string    path    User ID.
  --otp_ids.[N]
    optional    array<string>    body    ID of the OTP device to be unbound.
```

## Examples

1. Run `hcloud Workspace BatchDeleteOtpDevices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDeleteOtpDevices --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "otp_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDeleteOtpDevices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
