# ListAzoneCapacity

Query capacity statistics in the AZ(Only capacities of OpenStack resource pools can be queried. The two-level O&M scenario is not supported.).

call the sample for curl:
```
curl -i -H "Accept: application/json"  -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/capacity/azone/vmware.type2?cloud_infra_id=NFVI_xian-region-2"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|120 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/capacity/azone/{{azone_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --azone_id
    required    string    path    AZ ID.
  --cloud_infra_id
    required    string    query    Resuorce Pool ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ListAzoneCapacity --cli-profile=profileName --azone_id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cpuMemory": {
    "cpu": {
      "actualCapacity": {
        "freeCapacity": {
          "capacityValue": "0",
          "displayCapacity": "0 core",
          "ratio": 56.802727,
          "unit": "core"
        },
        "totalCapacity": {
          "capacityValue": "110",
          "displayCapacity": "110 core",
          "unit": "core"
        },
        "usedCapacity": {
          "capacityValue": "0",
          "displayCapacity": "0 core",
          "ratio": 43.197273,
          "unit": "core"
        }
      },
      "collectTime": "",
      "isDataEmpty": "false",
      "oversubscriptionCapacity": {
        "allocatedCapacity": {
          "capacityValue": "63",
          "unit": "core"
        },
        "freeCapacity": {
          "capacityValue": "267",
          "unit": "core"
        },
        "totalCapacity": {
          "capacityValue": "330",
          "unit": "core"
        }
      }
    },
    "disk": null,
    "memory": {
      "actualCapacity": {
        "freeCapacity": {
          "capacityValue": "528.409047814339",
          "displayCapacity": "528.409047814339 GB",
          "ratio": 72.21902,
          "unit": "GB"
        },
        "totalCapacity": {
          "capacityValue": "731.67578125",
          "displayCapacity": "731.67578125 GB",
          "unit": "GB"
        },
        "usedCapacity": {
          "capacityValue": "203.266733435661",
          "displayCapacity": "203.266733435661 GB",
          "ratio": 27.780985,
          "unit": "GB"
        }
      },
      "collectTime": "",
      "isDataEmpty": "false",
      "oversubscriptionCapacity": {
        "allocatedCapacity": {
          "capacityValue": "192.2089958190918",
          "unit": "GB"
        },
        "freeCapacity": {
          "capacityValue": "539.4670028686523",
          "unit": "GB"
        },
        "totalCapacity": {
          "capacityValue": "731.6759948730469",
          "unit": "GB"
        }
      }
    }
  },
  "storage": {
    "capacityList": [
      {
        "capacity": {
          "actualCapacity": {
            "freeCapacity": {
              "capacityValue": "317",
              "displayCapacity": "317 GB",
              "ratio": 45.285713,
              "unit": "GB"
            },
            "totalCapacity": {
              "capacityValue": "700",
              "displayCapacity": "700 GB",
              "unit": "GB"
            },
            "usedCapacity": {
              "capacityValue": "383",
              "displayCapacity": "383 GB",
              "ratio": 54.714287,
              "unit": "GB"
            }
          },
          "collectTime": "2023-11-22 10:30:00 GMT+08:00",
          "isDataEmpty": "false",
          "oversubscriptionCapacity": {
            "allocatedCapacity": {
              "capacityValue": "1754",
              "unit": "GB"
            },
            "freeCapacity": {
              "capacityValue": "1746",
              "unit": "GB"
            },
            "totalCapacity": {
              "capacityValue": "3500",
              "unit": "GB"
            }
          }
        },
        "dimensions": [
          {
            "dimensionType": "volumeTypeName",
            "dimensionValue": "IPSAN_SATA",
            "volumeTypeOriginal": "IPSAN_SATA"
          }
        ]
      }
    ],
    "totalCount": 1
  },
  "vmCount": {
    "vm": {
      "hibernated": 0,
      "isDataEmpty": "false",
      "other": 0,
      "running": 18,
      "stopped": 2
    }
  }
}
```

## Common Error Codes

No built-in error code data for this service.
