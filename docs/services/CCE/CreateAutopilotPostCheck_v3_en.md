# CreateAutopilotPostCheck

This API is used to perform a post-upgrade check for a cluster, which is used by the customer to check the cluster status after an upgrade and provide feedback after services are restored. Use this API with the console.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/postcheck`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --apiVersion
    required    string    body    **Definition**
    API version. The value is fixed at **v3** and cannot be changed.
    **Constraints**
    The value cannot be changed.
    **Range**
    - **v3**
    
    **Default Value**
    v3
  --kind
    required    string    body    **Definition**
    API type. The value is fixed at **PostCheckTask** and cannot be changed.
    **Constraints**
    The value cannot be changed.
    **Range**
    - **PostCheckTask**
    
    **Default Value**
    PostCheckTask
  --spec.clusterID
    optional    string    body    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.clusterVersion
    optional    string    body    **Definition**
    Source cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.targetVersion
    optional    string    body    **Definition**
    Current cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CCE CreateAutopilotPostCheck/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateAutopilotPostCheck/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "spec": {
      "clusterID": "value",
      "clusterVersion": "value",
      "targetVersion": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE CreateAutopilotPostCheck/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**
    API version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  kind
    string    **Definition**
    Resource type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  metadata.uid
    string    **Definition**
    Task ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.clusterID
    string    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.clusterVersion
    string    **Definition**
    Source cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.targetVersion
    string    **Definition**
    Current cluster version
    **Constraints**
    N/A
    **Range**
    Supported cluster versions
    **Default Value**
    N/A
  status.phase
    string    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **Success**
    - **Failed**
    - **Error**: An error occurred.
    
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "kind": "PostCheckTask",
  "metadata": {
    "uid": "e99fedf8-348c-4084-b0fd-81bf187df4e0"
  },
  "spec": {
    "clusterID": "8978deaa-1743-11ee-8e46-0255ac10004c",
    "clusterVersion": "v1.15.11-r1",
    "targetVersion": "v1.19.16-r80"
  },
  "status": {
    "phase": "Success"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
