# UpgradeDetail

The upgrade takes a long time. You can call this API to check the upgrade progress on a node.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/upgrade/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster to be upgraded.
  --action_mode
    optional    string    query    Upgrade behavior to be queried. Currently, its value can only be **AZ_MIGRATION**.
  --limit
    optional    integer    query    Specifies the maximum number of connections displayed on each page.
  --offset
    optional    integer    query    Offset. All VPC endpoint services after this offset will be queried. The offset must be an integer greater than 0 but less than the number of VPC endpoint services.
```

## Examples

1. Run `hcloud CSS UpgradeDetail/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpgradeDetail/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_mode": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CSS UpgradeDetail/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  totalSize
    integer    Number of times a request is delivered to the execution API.
  detailList.[N].id
    string    Task ID.
  detailList.[N].startTime
    string    Start time of the upgrade.
  detailList.[N].endTime
    string    End time of the upgrade.
  detailList.[N].status
    string    Task status.
    - **RUNNING**: The upgrade is in progress.
     - **SUCCESS**: The upgrade succeeded.
    - **FAILED**: The upgrade failed.
    - **PARTIAL_FAILED**: The upgrade partially failed.
  detailList.[N].agencyName
    string    Agency name. You can create an agency to allow CSS to call other cloud services.
  detailList.[N].imageInfo.id
    string    ID of an image that can be upgraded.
  detailList.[N].imageInfo.displayName
    string    Name of an image that can be upgraded.
  detailList.[N].imageInfo.imageDesc
    string    Image description.
  detailList.[N].imageInfo.datastoreType
    string    Image engine type.
  detailList.[N].imageInfo.datastoreVersion
    string    Image engine version.
  detailList.[N].imageInfo.priority
    integer    Priority.
  detailList.[N].totalNodes
    string    Names of the nodes to be upgraded.
  detailList.[N].completedNodes
    string    Names of the nodes that have been upgraded.
  detailList.[N].currentNodeName
    string    Names of the nodes that are being upgraded.
  detailList.[N].executeTimes
    string    Number of retries.
  detailList.[N].migrateParam
    string    Current upgrade behavior of the cluster. The value is displayed if the **query** parameter exists.
  detailList.[N].finalAzInfoMap
    string    Expected result of the cluster upgrade. The value is displayed if the **query** parameter exists.
  detailList.[N].currentNodeDetail.[N].order
    integer    Sequence number of an upgrade task.
  detailList.[N].currentNodeDetail.[N].name
    string    Upgrade task name.
  detailList.[N].currentNodeDetail.[N].status
    string    Current task status.
  detailList.[N].currentNodeDetail.[N].desc
    string    Description of the current task.
  detailList.[N].currentNodeDetail.[N].beginTime
    string    Start time of the current task.
  detailList.[N].currentNodeDetail.[N].endTime
    string    End time of the current task.
  detailList.[N].batchSize
    integer    How many nodes are migrating data at the same time?
  detailList.[N].currentBatchNodes
    string    The node is currently migrating data.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
