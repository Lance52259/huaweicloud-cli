# DeletePolicy

This API is used to delete a protection policy. A protection policy in use cannot be deleted.

- Service: HSS (HSS)
- API Version: v5
- Request: `DELETE /v5/{{project_id}}/rasp/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    query    Policy ID.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. To query all enterprise projects, set this parameter to **all_granted_eps**.
```

## Examples

```bash
hcloud HSS DeletePolicy --cli-profile=profileName --project_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
