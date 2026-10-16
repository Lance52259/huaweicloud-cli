# ShowStatusResourcePoolCount

Query the quantities of VMs and physical servers in different states in a resource pool. Only the capacity data of ManageOne at the current level can be queried.

  |SLA Item|Definition|
  |-----|-----|
  |Request success rate|≥ 99.9%|
  |Availability|Tier 1|
  |Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
  |Throughput|1200 times/minute|
  |TP50 request latency|500 ms|
  |TP99.9 request latency|2000 ms|

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/capacity/v1/capbase/resource-pools/{{resourcePoolId}}/statistics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resourcePoolId
    required    string    path    Indicates the Resource Pool ID. You can obtain resource management instance IDs from resId in objList of the response example of the Querying All Instances of a Specified CI Type interface in "Resource Management." The URL of the interface is /rest/cmdb/v1/instances/SYS_ResourcePool. The value ranges from 0 to 9223372036854775807. Multiple resourcePool IDs are supported. Separate them with a comma (,).
```

## Examples

```bash
hcloud ManageOneOCHCS ShowStatusResourcePoolCount --cli-profile=profileName --resourcePoolId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host": {
    "fault": 0,
    "normal": 601,
    "other": 0,
    "poweroff": 0
  },
  "vm": {
    "hibernated": 0,
    "other": 14,
    "running": 7550,
    "stopped": 1818
  }
}
```

## Common Error Codes

No built-in error code data for this service.
