# ShowPoolStatistics

This API is used to obtain the statistics of a specified resource pool. This API is used when you need to obtain the resource usage, allocation, or usage of a resource pool. Before using this API, ensure that the resource pool exists and you have the administrator permissions. After the API is called, the system returns the statistics of the resource pool, including the total resource usage, allocated resources, usage, and resource allocation trend. If the resource pool does not exist, the user does not have the permission to perform the operation, or the resource pool is unavailable, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/statistics/pools`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspaceId
    optional    string    query    **Definition**: Workspace. The default value is **0**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowPoolStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  statistics.status.creating
    integer    **Definition**: Statistics about resource pools that are being created.
    **Range**: N/A
  statistics.status.created
    integer    **Definition**: Number of resource pools that are successfully created.
    **Range**: N/A
  statistics.status.failed
    integer    **Definition**: Number of resource pools that failed to be created in the last three days. The maximum value is **500**.
    **Range**: N/A
  statistics.status.pending
    integer    **Definition**: Number of resource pools in the waiting status, usually yearly/monthly pools that have not been paid.
    **Range**: N/A
  operationTime
    string    **Definition**: Time when the statistics are collected.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operationTime": "2022-12-05 11:15:59.329633162 +0000 UTC",
  "statistics": {
    "status": {
      "created": 3,
      "creating": 0,
      "failed": 1,
      "pending": 0
    }
  }
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ModelArts.50005000",
  "error_msg": "internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
