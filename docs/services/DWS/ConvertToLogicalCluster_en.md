# ConvertToLogicalCluster

Convert a physical cluster to a logical cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/convert-to-logical-cluster/{{name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    Must be a valid DWS cluster ID.
    **Value Range**:
    36-digit UUID.
    **Default Value**:
    N/A.
  --name
    required    string    path    **Parameter Description**:
    Logical cluster name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS ConvertToLogicalCluster --cli-profile=profileName --project_id=value --cluster_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "DWS.0000",
  "error_msg": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
