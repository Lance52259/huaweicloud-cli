# ListAzoneCapacities

查询可用分区下容量统计(仅支持Openstack类型资源池容量查询。不支持两级运维场景。)。

curl调用示例：
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.0/capacity/azone/vmware.type2?cloud_infra_id=NFVI_xian-region-2"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/capacity/azone/{{azone_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --azone_id
    required    string    path    可用分区ID。
  --cloud_infra_id
    required    string    query    资源池ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListAzoneCapacities --cli-profile=profileName --azone_id=value --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cpuMemory": {
    "cpu": {
      "actualCapacity": {
        "freeCapacity": {
          "capacityValue": "0",
          "displayCapacity": "0 核",
          "ratio": 56.802727,
          "unit": "核"
        },
        "totalCapacity": {
          "capacityValue": "110",
          "displayCapacity": "110 核",
          "unit": "核"
        },
        "usedCapacity": {
          "capacityValue": "0",
          "displayCapacity": "0 核",
          "ratio": 43.197273,
          "unit": "核"
        }
      },
      "collectTime": "",
      "isDataEmpty": "false",
      "oversubscriptionCapacity": {
        "allocatedCapacity": {
          "capacityValue": "63",
          "unit": "核"
        },
        "freeCapacity": {
          "capacityValue": "267",
          "unit": "核"
        },
        "totalCapacity": {
          "capacityValue": "330",
          "unit": "核"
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

## 常见错误码

该云服务暂无内置错误码数据。
