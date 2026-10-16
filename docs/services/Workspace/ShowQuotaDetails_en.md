# ShowQuotaDetails

Queries tenant quota details of a single site.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/quotas/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --az_code
    optional    string    query    AZ code.
  --site_id
    optional    string    query    Site ID.
```

## Examples

```bash
hcloud Workspace ShowQuotaDetails --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N]
    array<string>    Quota resources, excluding the maximum and minimum limits.
  site_id
    string    Site ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "quota": 2147483647,
      "type": "string",
      "unit": "string",
      "used": 2147483647
    }
  ],
  "site_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
