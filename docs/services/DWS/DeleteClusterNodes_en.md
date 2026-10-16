# DeleteClusterNodes

Delete idle nodes.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/nodes/delete`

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
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --node_list.[N]
    required    array<string>    body    **Parameter Description**:
    Idle node ID list.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --operate_type
    required    string    body    **Parameter Description**:
    Operation type. Generally, delete is sufficient.
    **Constraints**:
    N/A.
    **Value Range**:
    clear: Clear failed idle nodes
    delete: Delete idle nodes
    **Default Value**:
    N/A.
```

## Examples

1. Run `hcloud DWS DeleteClusterNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS DeleteClusterNodes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_list": [
      {}
    ],
    "operate_type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS DeleteClusterNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "error_code": "DWS.0000",
  "error_msg": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
