# UpdateDryRunConfig

This API is used to update policy dry run configurations of an organization. It can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/dry-run-config`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations UpdateDryRunConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations UpdateDryRunConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "string",
    "bucket_name": "string",
    "bucket_prefix": "string",
    "policy_type": "service_control_policy",
    "region_id": "string",
    "root_id": "string",
    "status": "enabled"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations UpdateDryRunConfig --cli-profile=profileName --cli-jsonInput=request.json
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
