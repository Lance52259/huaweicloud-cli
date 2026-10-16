# ShowAgencyInfo

This API is used to query agency permission details.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/agency/{{agency_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Values:
    - en-us
    - zh-cn
  --agency_name
    required    string    path    Agency name.
```

## Examples

```bash
hcloud DRS ShowAgencyInfo/v5 --cli-profile=profileName --project_id=value --agency_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_existed
    boolean    Whether an agency exists.
  name
    string    Agency name.
  roles.[N].name
    string    Policy name.
  roles.[N].description
    string    Policy description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_existed": true,
  "name": "DRS_AGENTCY",
  "roles": [
    {
      "description": "Policy description 1",
      "name": "DRS FullAccess"
    },
    {
      "description": "Policy description 2",
      "name": "Tenant Administrator"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.00000000",
  "error_msg": "Success"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DRS.00000000",
  "error_msg": "Success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
