# ShowDryRunConfig

This API is used to query policy dry run configurations of an organization. It can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/dry-run-config`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  root.root_id
    string    Unique ID of a root.
  root.status
    string    Dry run status. It can be enabled, pending_enable, disabled, or pending_disable.
  root.bucket_name
    string    Name of a user bucket.
  root.region_id
    string    Region where a user bucket is located.
  root.bucket_prefix
    string    Prefix of a user bucket.
  root.agency_name
    string    Agency name. The Organizations service uses this agency to write dry-run logs to the OBS bucket.
  root.policy_type
    string    Type of a dry-run policy. service_control_policy indicates a service control policy.
  root.created_at
    string    Time when policy dry run is enabled.
  root.updated_at
    string    Time when policy dry run configurations are updated.
```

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
