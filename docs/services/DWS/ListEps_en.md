# ListEps

Query the enterprise project information of all clusters.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/enterprise-projects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Parameter Description**:
    Page size, default 10.
    **Constraints**:
    N/A.
    **Value Range**:
    Valid value greater than or equal to 1.
    **Default Value**:
    10
  --offset
    optional    integer    query    **Parameter Description**:
    Pagination offset, starting from 0, page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0
    **Default Value**:
    0
```

## Examples

```bash
hcloud DWS ListEps --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].cluster_id
    string    **Parameter Description**:
    Cluster ID.
    **Value Range**:
    N/A.
  resources.[N].eps_id
    string    **Parameter Description**:
    Enterprise project ID.
    **Value Range**:
    N/A.
  count
    integer    **Parameter Description**:
    Total pagination count.
    **Value Range**:
    Greater than or equal to 0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "resources": [
    {
      "cluster_id": "9967c918-98df-4344-b945-d43396b2570d",
      "eps_id": "0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
