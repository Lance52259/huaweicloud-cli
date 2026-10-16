# ShowDryRunConfig

This API is used to query policy dry run configurations of an organization. It can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/dry-run-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --policy_type
    required    string    query    Name of a dry run policy type. It can be service_control_policy.
  --root_id
    required    string    query    Unique ID of a root.
```

## Examples

```bash
hcloud Organizations ShowDryRunConfig --cli-profile=profileName --policy_type=value --root_id=value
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
    "agency_name": "",
    "bucket_name": "",
    "bucket_prefix": "",
    "created_at": "2024-11-15T06:31:46Z",
    "policy_type": "service_control_policy",
    "region_id": "",
    "root_id": "r-o1qqtqfo7xl427v7g",
    "status": "disabled",
    "updated_at": "2024-11-15T06:31:46Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
