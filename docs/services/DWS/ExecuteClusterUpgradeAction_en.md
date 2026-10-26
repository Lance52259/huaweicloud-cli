# ExecuteClusterUpgradeAction

This API is used to deliver cluster upgrade operations.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1/{{project_id}}/clusters/{{cluster_id}}/upgrade-management/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --action
    required    string    body    Operation to be performed on the current cluster. The options are:
      - update
      - retry
      - rollback
      - commit
  --item_id
    required    string    body    ID of an upgrade item.
```

## Examples

```bash
hcloud DWS ExecuteClusterUpgradeAction --cli-profile=profileName --project_id=value --cluster_id=value --action=value --item_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for delivering upgrade-related operations
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c90807d89a6f9540189a9bef01f042b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
