# CreateLogicalCluster

Create a logical cluster using nodes in the elastic pool. This interface is no longer maintained and may be taken offline in later versions. The corresponding function of this interface has been taken offline in the new version.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/logical-clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --logical_cluster.cluster_rings.[N].ring_hosts.[N].back_ip
    required    string    body    **Parameter Description**:
    Backend IP address.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --logical_cluster.cluster_rings.[N].ring_hosts.[N].cpu_cores
    required    integer    body    **Parameter Description**:
    Host CPU cores.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --logical_cluster.cluster_rings.[N].ring_hosts.[N].disk_size
    required    number    body    **Parameter Description**:
    Host disk size.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --logical_cluster.cluster_rings.[N].ring_hosts.[N].host_name
    required    string    body    **Parameter Description**:
    Host name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --logical_cluster.cluster_rings.[N].ring_hosts.[N].memory
    required    number    body    **Parameter Description**:
    Host memory.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --logical_cluster.logical_cluster_name
    required    string    body    **Parameter Description**:
    Logical cluster name.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --logical_cluster.cluster_rings.[N].un_shrinkable_cluster_ring
    optional    boolean    body    **Parameter Description**:
    Whether scale-in is allowed.
    **Constraints**:
    N/A.
    **Value Range**:
    false|true.
    **Default Value**:
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS CreateLogicalCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS CreateLogicalCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "logical_cluster": {
      "cluster_rings": [
        {
          "ring_hosts": [
            {
              "back_ip": "string",
              "cpu_cores": 0,
              "disk_size": 0,
              "host_name": "string",
              "memory": 0
            }
          ],
          "un_shrinkable_cluster_ring": true
        }
      ],
      "logical_cluster_name": "string"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS CreateLogicalCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "error_msg": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
