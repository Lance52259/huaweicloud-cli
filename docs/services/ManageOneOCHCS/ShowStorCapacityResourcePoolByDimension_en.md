# ShowStorCapacityResourcePoolByDimension

Query the capacity of a storage pool collected by volumeTypeName in a specified resource pool. Only the capacity data of ManageOne at the current level can be queried.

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
- Request: `GET /rest/capacity/v1/capbase/resource-pools/{{resourcePoolId}}/resource-types/storage-pool/dimension-types/{{dimensionType}}/capacities`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --dimensionType
    required    string    path    Indicates the dimension type. The value of this parameter can be volumeTypeName (volume type of a storage pool).
  --resourcePoolId
    required    string    path    Indicates the Resource Pool ID. You can obtain resource management instance IDs from resId in objList of the response example of the Querying All Instances of a Specified CI Type interface in "Resource Management." The URL of the interface is /rest/cmdb/v1/instances/SYS_ResourcePool. The value ranges from 0 to FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF, 16 Decimal 32 digits. Multiple resource pool IDs are supported. Separate them with a comma (,).
  --limit
    optional    integer    query    Indicates the maximum number of records displayed per page during page-based query.
  --offset
    optional    integer    query    Indicates the serial number of the first record displayed per page.
  --sort
    optional    string    query    Indicates the sorting field. A hyphen (-) before the sorting field indicates that records are sorted in descending order. If there is no hyphen (-) before the sorting field, records are sorted in ascending order. The value of this parameter can be storPoolTotalGb, storPoolAllocatedRatio, or storPoolUsageRatio.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowStorCapacityResourcePoolByDimension --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowStorCapacityResourcePoolByDimension --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "dimensionType": "value",
    "resourcePoolId": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowStorCapacityResourcePoolByDimension --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capacityList": [
    {
      "capacity": {
        "actualCapacity": {
          "freeCapacity": {
            "capacityValue": "16485.84",
            "displayCapacity": "16.1 TB",
            "ratio": 81.94,
            "unit": "GB"
          },
          "totalCapacity": {
            "capacityValue": "20118.84",
            "displayCapacity": "19.65 TB",
            "unit": "GB"
          },
          "usedCapacity": {
            "capacityValue": "3633",
            "displayCapacity": "3.55 TB",
            "ratio": 18.06,
            "unit": "GB"
          }
        },
        "collectTime": null,
        "oversubscriptionCapacity": {
          "allocatedCapacity": {
            "capacityValue": "220",
            "displayCapacity": "220 GB",
            "ratio": 1.09,
            "unit": "GB"
          },
          "freeCapacity": {
            "capacityValue": "19898.84",
            "displayCapacity": "19.43 TB",
            "ratio": 98.91,
            "unit": "GB"
          },
          "oversubscriptionRatio": 1,
          "totalCapacity": {
            "capacityValue": "20118.84",
            "displayCapacity": " 19.65 TB",
            "unit": "GB"
          }
        }
      },
      "dimensions": [
        {
          "dimensionType": "volumeTypeName",
          "dimensionValue": ""
        }
      ]
    }
  ],
  "totalCount": 1
}
```

## Common Error Codes

No built-in error code data for this service.
