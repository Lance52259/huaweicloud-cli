# ShowCapacityResourcePoolInfo

Obtain the current capacity information of the specified resource type in the specified resource pool. Only the capacity data of ManageOne at the current level can be queried.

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
- Request: `GET /rest/capacity/v1/capbase/resource-pools/{{resourcePoolId}}/resource-types/{{resourceType}}/current-capacities`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resourcePoolId
    required    string    path    Indicates the Resource Pool ID. You can obtain resource management instance IDs from resId in objList of the response example of the Querying All Instances of a Specified CI Type interface in "Resource Management." The URL of the interface is /rest/cmdb/v1/instances/SYS_ResourcePool. The value ranges from 0 to FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF, 16 Decimal 32 digits.
  --resourceType
    required    string    path    Indicates the resource type. Multiple resource types are supported. Separate multiple types with a comma (,). The value can be:
    * cpu
    * memory
    * storage-pool
    * bms
    * eip
    * obs
    * npu
    * gpu
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCapacityResourcePoolInfo --cli-profile=profileName --resourcePoolId=value --resourceType=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cpu": {
    "actualCapacity": {
      "freeCapacity": {
        "capacityValue": "0",
        "displayCapacity": "0 cores",
        "ratio": 100,
        "unit": "cores"
      },
      "totalCapacity": {
        "capacityValue": "21330",
        "displayCapacity": "21330 cores",
        "unit": "cores"
      },
      "usedCapacity": {
        "capacityValue": "0",
        "displayCapacity": "0 cores",
        "ratio": 0,
        "unit": "cores"
      }
    },
    "collectTime": "2016-07-28 16:18:40 GMT+08:00",
    "oversubscriptionCapacity": {
      "allocatedCapacity": {
        "capacityValue": "43952",
        "displayCapacity": "43952 cores",
        "ratio": 68.69,
        "unit": "cores"
      },
      "freeCapacity": {
        "capacityValue": "20038",
        "displayCapacity": "20038 cores",
        "ratio": 31.31,
        "unit": "cores"
      },
      "oversubscriptionRatio": 3,
      "totalCapacity": {
        "capacityValue": "63990",
        "displayCapacity": "63990 cores",
        "unit": "cores"
      }
    }
  },
  "eip": null,
  "memory": null,
  "storagePool": null
}
```

## Common Error Codes

No built-in error code data for this service.
