# ListClusterScaleInNumbers

Query the appropriate scale-in node count.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/shrink-numbers`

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
  --logical_cluster_name
    optional    string    query    **Parameter Description**:
    Logical cluster name. If this parameter is provided, it indicates obtaining the appropriate scale-in node count for the logical cluster.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS ListClusterScaleInNumbers --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  shrink_sequence.[N]
    array<string>    Parameter Description:
    Appropriate scale-in count.
    Value Range:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "shrink_sequence": [
    "3",
    "7"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
