# ShowSubscriptionResources

This API is used to query resource subscription information.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/subscription/resource`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --sku
    required    string    query    **Definition**
    SKU information.
    - **FLOW_DATA_BANDWIDTH**: data traffic bandwidth
    - **CSS_CAPACITY**: CSS storage capacity
    - **PAIMON_CAPACITY**: Paimon storage capacity
    - **OBS_CAPACITY**: OBS storage capacity
    - **JOB_CAPACITY**: job processing capacity
    - **AD_HOC_COUNT**: number of ad hoc queries
    
    **Constraints**
    N/A
    **Range**
    - FLOW_DATA_BANDWIDTH
    - CSS_CAPACITY
    - PAIMON_CAPACITY
    - OBS_CAPACITY
    - **JOB_CAPACITY**
    - **AD_HOC_COUNT**
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowSubscriptionResources/v2 --cli-profile=profileName --project_id=value --workspace_id=value --sku=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID.
  sku
    string    **Definition**
    SKU type.
    - **FLOW_DATA_BANDWIDTH**: data bandwidth
    - **CSS_CAPACITY**: index cluster capacity
    - **PAIMON_CAPACITY**: database capacity
    - **OBS_CAPACITY**: object storage capacity
    - **JOB_CAPACITY**: job capacity
    - **AD_HOC_COUNT**: number of ad hoc queries
    
    **Constraints**
    N/A
    **Range**
    - FLOW_DATA_BANDWIDTH
    - CSS_CAPACITY
    - PAIMON_CAPACITY
    - OBS_CAPACITY
    - **JOB_CAPACITY**
    - **AD_HOC_COUNT**
    
    **Default Value**
    N/A
  upper_limit
    number    Resource upper limit.
  unit
    string    Quota unit, such as GB, number of records, and shards.
  step
    number    Quota step.
  used_amount
    number    Number of used resources.
  unused_amount
    number    Number of available resources.
  version
    integer    Version number.
  create_time
    integer    Timestamp, in ms.
  update_time
    integer    Timestamp, in ms.
  index_storage_upper_limit
    integer    Index storage upper limit.
  index_shards_upper_limit
    integer    Index shard upper limit.
  index_shards_unused
    integer    Number of available index shards.
  partitions_unused
    integer    Number of available partitions.
  partition_upper_limit
    integer    Partition upper limit.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 0,
  "index_shards_unused": 58,
  "index_shards_upper_limit": 100,
  "index_storage_upper_limit": 120,
  "partition_upper_limit": 100,
  "partitions_unused": 79,
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "sku": "FLOW_DATA_BANDWIDTH",
  "step": 0.1,
  "unit": "MB",
  "unused_amount": 44.5,
  "update_time": 0,
  "upper_limit": 50,
  "used_amount": 5.5,
  "version": 1200
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
