# ShowResetPwd

Querying Whether One-Click Password Reset Is Supported

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/baremetalservers/{{server_id}}/os-resetpwd-flag`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID.You can obtain the BMS ID from the BMS console or using the Querying BMSs (Native OpenStack API) API.
```

## Examples

```bash
hcloud BMS ShowResetPwd --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resetpwd_flag
    string    Specifies whether one-click password resetting is supported.True: One-click password resetting is supported.False: One-click password resetting is not supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resetpwd_flag": "False"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
