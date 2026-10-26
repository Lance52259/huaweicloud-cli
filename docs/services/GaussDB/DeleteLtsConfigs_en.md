# DeleteLtsConfigs

This API is used to delete LTS configurations in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/logs/lts-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --log_configs.[N].instance_id
    required    string    body    Instance ID.
  --log_configs.[N].log_type
    required    string    body    Log type.
```

## Examples

```bash
hcloud GaussDB DeleteLtsConfigs --cli-profile=profileName --project_id=value --log_configs.[N].instance_id=value --log_configs.[N].log_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
