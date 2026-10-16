# ShowCapacityAzoneInfo

Query the current capacity information of a specified resource type in a specified AZ. Only the capacity data of ManageOne at the current level can be queried.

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
- Request: `GET /rest/capacity/v1/capbase/azones/{{azoneId}}/resource-types/{{resourceType}}/current-capacities`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --azoneId
    required    string    path    Indicates the AZ ID. You can obtain resource management instance IDs from resId in objList of the response example of the Querying All Instances of a Specified CI Type interface in "Resource Management." The URL of the interface is /rest/cmdb/v1/instances/SYS_Azone. The value ranges from 0 to FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF, 16 Decimal 32 digits.
  --resourceType
    required    string    path    Indicates the resource type. Multiple resource types are supported. Separate multiple types with a comma (,). The value can be:
    * cpu
    * memory
    * storage-pool
    * bms
    * npu
    * gpu
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCapacityAzoneInfo --cli-profile=profileName --azoneId=value --resourceType=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bms": {
    "cpu": {
      "actualCapacity": {
        "freeCapacity": {
          "capacityValue": "28057",
          "displayCapacity": "28057 cores",
          "ratio": 50.43,
          "unit": "cores"
        },
        "totalCapacity": {
          "capacityValue": "55639",
          "displayCapacity": "28057 cores",
          "unit": "cores"
        },
        "usedCapacity": {
          "capacityValue": "27582",
          "displayCapacity": "28057 cores",
          "ratio": 49.57,
          "unit": "cores"
        }
      },
      "collectTime": "2018-05-17 20:23:22 455",
      "isDataEmpty": "false",
      "updateTime": 1526559802455
    },
    "disk": {
      "actualCapacity": {
        "freeCapacity": {
          "capacityValue": "100",
          "displayCapacity": "100 TB",
          "ratio": 50,
          "unit": "TB"
        },
        "totalCapacity": {
          "capacityValue": "200",
          "displayCapacity": "200 TB",
          "unit": "TB"
        },
        "usedCapacity": {
          "capacityValue": "100",
          "displayCapacity": "100 TB",
          "ratio": 50,
          "unit": "TB"
        }
      },
      "collectTime": "2018-05-17 20:23:22 455",
      "isDataEmpty": "false",
      "updateTime": 1526559802455
    },
    "memory": {
      "actualCapacity": {
        "freeCapacity": {
          "capacityValue": "28057",
          "displayCapacity": "27.4 GB",
          "ratio": 50.43,
          "unit": "MB"
        },
        "totalCapacity": {
          "capacityValue": "55639",
          "displayCapacity": "54.33 GB",
          "unit": "MB"
        },
        "usedCapacity": {
          "capacityValue": "27582",
          "displayCapacity": "26.94 GB",
          "ratio": 49.57,
          "unit": "MB"
        }
      },
      "collectTime": "2018-05-17 20:23:22 455",
      "isDataEmpty": "false",
      "updateTime": 1526559802455
    }
  },
  "cpu": null,
  "eip": null,
  "memory": {
    "actualCapacity": {
      "freeCapacity": {
        "ratio": 100
      },
      "totalCapacity": {
        "capacityValue": "55639",
        "displayCapacity": "54.33 GB",
        "unit": "MB"
      },
      "usedCapacity": {
        "ratio": 0
      }
    },
    "collectTime": "2016-11-15 22:06:29 CST",
    "oversubscriptionCapacity": {
      "allocatedCapacity": {
        "capacityValue": "27582",
        "displayCapacity": "26.94 GB",
        "ratio": 49.57,
        "unit": "MB"
      },
      "freeCapacity": {
        "capacityValue": "28057",
        "displayCapacity": "27.4 GB",
        "ratio": 50.43,
        "unit": "MB"
      },
      "oversubscriptionRatio": 1,
      "totalCapacity": {
        "capacityValue": "55639",
        "displayCapacity": "54.33 GB",
        "unit": "MB"
      }
    }
  },
  "storagePool": null
}
```

## Common Error Codes

No built-in error code data for this service.
