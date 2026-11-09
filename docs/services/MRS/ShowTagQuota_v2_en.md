# ShowTagQuota

Query Tag Quota

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/tags/quota`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --auto_scaling_policy_tags
    optional    boolean    query    query the tags of the elastic scaling policy
```

## Examples

```bash
hcloud MRS ShowTagQuota/v2 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  available_quota
    integer    可使用配额大小
  total_quota
    integer    总配额大小
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "available_quota": 2,
  "total_quota": 10
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "error_code": "MRS.00000000",
    "error_msg": "Cluster not exist"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
