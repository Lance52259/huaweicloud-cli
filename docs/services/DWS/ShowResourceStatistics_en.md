# ShowResourceStatistics

This interface is used to query resource statistics.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/resource-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --namespace
    optional    string    query    **Parameter Description**:
    Namespace.
    **Constraints**:
    N/A.
    **Value Range**:
    Fixed value dws.
    **Default Value**:
    dws.
```

## Examples

```bash
hcloud DWS ShowResourceStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster_statistics.active
    integer    **Parameter Description**:
    Active resources.
    **Value Range**:
    N/A.
  cluster_statistics.total
    integer    **Parameter Description**:
    Total resources.
    **Value Range**:
    N/A.
  node_statistics.active
    integer    **Parameter Description**:
    Active resources.
    **Value Range**:
    N/A.
  node_statistics.total
    integer    **Parameter Description**:
    Total resources.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_statistics": {
    "active": 2,
    "total": 2
  },
  "node_statistics": {
    "active": 6,
    "total": 36
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
