# UpdateDryRunConfig

This API is used to update policy dry run configurations of an organization. It can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/dry-run-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_type
    required    string    body    Name of a dry run policy type. It can be service_control_policy.
  --root_id
    required    string    body    Unique ID of a root.
  --agency_name
    optional    string    body    Agency name. The Organizations service uses this agency to write dry-run logs to the OBS bucket.
  --bucket_name
    optional    string    body    Name of a user bucket.
  --bucket_prefix
    optional    string    body    Prefix of a user bucket.
  --region_id
    optional    string    body    Region where a user bucket is located.
  --status
    optional    string    body    Whether policy dry run is enabled. It can be enabled or disabled.
```

## Examples

1. Run `hcloud Organizations UpdateDryRunConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations UpdateDryRunConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_name": "value",
    "bucket_name": "value",
    "bucket_prefix": "value",
    "policy_type": "value",
    "region_id": "value",
    "root_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud Organizations UpdateDryRunConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "DryRunConfig": {
    "agency_name": "agency_name_string",
    "bucket_name": "scp-dry-run-log",
    "bucket_prefix": "bucket_prefix",
    "created_at": "2024-11-15T06:31:46Z",
    "policy_type": "service_control_policy",
    "region_id": "region_id",
    "root_id": "r-o1qqtqfo7xl427v7g",
    "status": "enabled",
    "updated_at": "2024-11-15T06:31:46Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
