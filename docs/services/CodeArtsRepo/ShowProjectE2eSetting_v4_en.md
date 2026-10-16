# ShowProjectE2eSetting

This API is used to obtain the E2E settings of a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/e2e-setting`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CodeArtsRepo ShowProjectE2eSetting/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "e2e_policies": {
    "auto_extract": true,
    "prefix_symbol": "TicketNo",
    "separator": ";",
    "suffix_symbol": "\\\\n"
  },
  "link": {
    "active": true,
    "app_ak": "testak",
    "app_auth_type": "ak_sk",
    "app_sk": "************",
    "categories": "IR",
    "exclude_statuses": "First release",
    "url": "https://demo.com"
  },
  "req": {
    "active": true,
    "branches": "dev",
    "branches_type": "plain",
    "categories": "Epic,Story",
    "category_codes": "5,7",
    "exclude_status_codes": "1,3",
    "exclude_statuses": "New, resolved",
    "project_type": "scrum"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
