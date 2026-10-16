# CreateAutopilotClusterMasterSnapshot

This API is used to back up a cluster.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3.1/projects/{{project_id}}/clusters/{{cluster_id}}/operation/snapshot`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
```

## Examples

```bash
hcloud CCE CreateAutopilotClusterMasterSnapshot/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  uid
    string    **Definition**
    Task ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  metadata.apiVersion
    string    **Definition**
    API version, which defaults to **v3.1**
    **Constraints**
    N/A
    **Range**
    - **v3.1**
    
    **Default Value**
    v3.1
  metadata.kind
    string    **Definition**
    Task type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metadata": {
    "apiVersion": "v3.1",
    "kind": "Snapshot"
  },
  "uid": "15376f1b-daa6-4e2d-96a6-e9d5d7caeaa2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
