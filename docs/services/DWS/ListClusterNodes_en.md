# ListClusterNodes

Query the node list.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/nodes`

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
  --deleted
    optional    string    query    **Parameter Description**:
    Whether deleted. This field is deprecated.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    null
  --filter
    optional    string    query    **Parameter Description**:
    Filter field content.
    **Constraints**:
    N/A.
    **Value Range**:
    When filtering by resource status, the following values are available:
    - ALL: All
    - INST: Used
    - NODE: Idle
    When filtering by node status, the following values are available:
    - ALL: All
    - CREATING: Creating
    - FREE: Idle and available
    - ACTIVE: Available
    - FAILED: Unavailable
    - UNKNOWN: Unknown
    - CREATE_FAILED: Creation failed
    - DELETING: Deleting
    - DELETE_FAILED: Deletion failed
    **Default Value**:
    null
  --filter_by
    optional    string    query    **Parameter Description**:
    Filter field.
    **Constraints**:
    N/A.
    **Value Range**:
    instCreateType: Filter by resource status
    status: Filter by node status
    **Default Value**:
    null
  --limit
    optional    integer    query    **Parameter Description**:
    Paginated query, number of items displayed per page.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    100
  --node_ids
    optional    array<string>    query    **Parameter Description**:
    Node ID list.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    null
  --offset
    optional    integer    query    **Parameter Description**:
    Pagination offset, starting from 0, page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0.
    **Default Value**:
    0
  --order
    optional    string    query    **Parameter Description**:
    Sort: ascending/descending.
    **Constraints**:
    N/A.
    **Value Range**:
    asc: Ascending
    desc: Descending
    **Default Value**:
    null
  --order_by
    optional    string    query    **Parameter Description**:
    Sort field. Returns unordered by default.
    **Constraints**:
    N/A.
    **Value Range**:
    name: Filter by name
    **Default Value**:
    null
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListClusterNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListClusterNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "deleted": "value",
    "filter": "value",
    "filter_by": "value",
    "limit": 1,
    "node_ids": [
      "value1"
    ],
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListClusterNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  node_list.[N].id
    string    **Parameter Description**:
    Node ID.
    **Value Range**:
    N/A.
  node_list.[N].name
    string    **Parameter Description**:
    Node name.
    **Value Range**:
    N/A.
  node_list.[N].status
    string    **Parameter Description**:
    Node status.
    **Value Range**:
    - CREATING: Creating.
    - FREE: Idle.
    - ACTIVE: Normal.
    - FAILED: Unavailable.
    - CREATE_FAILED: Creation failed.
    - DELETING: Deleting.
    - FROZEN: Frozen.
    - STOPPED: Stopped.
  node_list.[N].sub_status
    string    **Parameter Description**:
    Node sub-status.
    **Value Range**:
    - READY: ECS ready.
    - PREPARED: Software deployed.
    - INITED: Node normal.
    - CREATED: Node monitored.
  node_list.[N].spec
    string    **Parameter Description**:
    Node flavor.
    **Value Range**:
    N/A.
  node_list.[N].inst_create_type
    string    **Parameter Description**:
    Instance creation type.
    **Value Range**:
    - INST: Used
    - NODE: Idle node
  node_list.[N].alias_name
    string    **Parameter Description**:
    Node alias.
    **Value Range**:
    N/A.
  node_list.[N].az_code
    string    **Parameter Description**:
    AZ code.
    **Value Range**:
    N/A.
  count
    integer    **Parameter Description**:
    Total number of cluster nodes.
    **Value Range**:
    Integer greater than 0.
  failed_count
    integer    **Parameter Description**:
    Total number of failed logical cluster nodes. Generally 0.
    **Value Range**:
    Integer greater than or equal to 0.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "failed_count": 0,
  "node_list": [
    {
      "alias_name": null,
      "az_code": "cn-north-4c",
      "id": "16413746-258e-4a3c-bea9-8496fdbefde3",
      "inst_create_type": null,
      "name": "ty-default--BGy6PUIN-K-dws-cn-cn-2-1",
      "spec": "dws2.kc1.2xlarge",
      "status": "ACTIVE",
      "sub_status": "CREATED"
    },
    {
      "alias_name": null,
      "az_code": "cn-north-4c",
      "id": "46d8754b-3ed3-4b92-85b5-7479ef5b10ac",
      "inst_create_type": null,
      "name": "ty-default--BGy6PUIN-K-dws-cn-cn-1-1",
      "spec": "dws2.kc1.2xlarge",
      "status": "ACTIVE",
      "sub_status": "CREATED"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
