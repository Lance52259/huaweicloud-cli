# UpdateAgencyPolicy

This API is used to update an agency permission policy.

- Service: DRS (DRS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/agency/{{agency_name}}/policy`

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
  --bind_role_names.[N]
    required    array<string>    body    Collection of permission policies bound to an agency.
  --unbind_role_names.[N]
    required    array<string>    body    Collection of permission policies unbound from an agency.
```

## Examples

1. Run `hcloud DRS UpdateAgencyPolicy/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UpdateAgencyPolicy/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bind_role_names": [
      {}
    ],
    "unbind_role_names": [
      {}
    ]
  },
  "path": {
    "agency_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS UpdateAgencyPolicy/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Missing response body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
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
