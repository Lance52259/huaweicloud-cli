# SyncLimitData

This API is used to synchronize SQL throttling tasks of an instance from the kernel plane to the management plane.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sync-limit-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss SyncLimitData --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    **Definition**:
    Synchronization result.
    **Constraints**:
    N/A
    **Range**:
    success  fail
    **Default Value**:
    N/A
  instance_id
    string    **Definition**:
    ID of the instance whose data is to be synchronized.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  node_id
    string    **Definition**:
    ID of the node whose data is to be synchronized. For a centralized instance, it indicates the ID of the primary node. For a distributed instance, it indicates the ID of the CN node.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of synchronized data records.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "8b383ef8c01449e987b998084cd6d422in14",
  "node_id": "09b9df5994f14e11979d73e3256b3116no14",
  "result": "success",
  "total_count": 6
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
