# ListClusterCn

Query the CN node list of a cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/cns`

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
```

## Examples

```bash
hcloud DWS ListClusterCn --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  min_num
    integer    **Parameter Description**:
    Minimum number of CN nodes supported by the cluster.
    **Value Range**:
    N/A.
  max_num
    integer    **Parameter Description**:
    Maximum number of CN nodes supported by the cluster.
    **Value Range**:
    N/A.
  instances.[N].id
    string    **Parameter Description**:
    Node ID.
    **Value Range**:
    N/A.
  instances.[N].name
    string    **Parameter Description**:
    Node name.
    **Value Range**:
    N/A.
  instances.[N].private_ip
    string    **Parameter Description**:
    Internal network IP.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "id": "e07d1bfb-6eac-4827-96e0-d10b8ca29c41",
      "name": "demo-dws-cn-cn-1-1",
      "private_ip": "172.16.69.106"
    }
  ],
  "max_num": 3,
  "min_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
