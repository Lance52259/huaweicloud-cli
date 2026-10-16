# ShowClusterVolumeUsage

Query disk usage of the cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/volume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Explanation**:
    ID of the cluster to be updated. For how to obtain, see how to get the cluster ID.
    **Constraints**:
    Not involved.
    **Value Range**:
    See how to get the cluster ID.
    **Default Value**:
    Not involved.
```

## Examples

```bash
hcloud CSS ShowClusterVolumeUsage/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].diskInfoList.[N].id
    string    **Parameter Explanation**:
    Node ID.
    **Value Range**:
    Not involved.
  [N].diskInfoList.[N].name
    string    **Parameter Explanation**:
    Node name.
    **Value Range**:
    Not involved.
  [N].diskInfoList.[N].diskCapacity
    string    **Parameter Explanation**:
    Total storage capacity of the node.
    **Value Range**:
    Not involved.
  [N].diskInfoList.[N].diskUsed
    string    **Parameter Explanation**:
    Used storage capacity of the node.
    **Value Range**:
    Not involved.
  [N].diskInfoList.[N].percentage
    string    **Parameter Explanation**:
    Storage usage rate of the node.
    **Value Range**:
    Not involved.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "diskInfoList": [
    {
      "diskCapacity": "97.86",
      "diskUsed": "5.05",
      "id": "700915c3-15da-455f-9a6e-8b853b8665ac",
      "name": "css-9062-ess-esn-1-1",
      "percentage": "5.16"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
