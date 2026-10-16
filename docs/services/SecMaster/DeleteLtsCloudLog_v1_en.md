# DeleteLtsCloudLog

This API is used to list cloud log resources.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/collector/cloudlogs/config/{{csvc}}/{{source_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --csvc
    required    string    path    Log category.
  --source_name
    required    string    path    Log name.
```

## Examples

```bash
hcloud SecMaster DeleteLtsCloudLog/v1 --cli-profile=profileName --project_id=value --csvc=value --source_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  source_name
    string    Log name.
  config_name
    string    Configuration name.
  success
    boolean    Whether the request is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config_name": "foo",
  "source_name": "lts",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
