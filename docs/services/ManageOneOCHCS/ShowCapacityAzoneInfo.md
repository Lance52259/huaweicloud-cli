# ShowCapacityAzoneInfo

查询指定的可用区的指定资源类型的当前容量信息。查询范围：仅支持查询本级ManageOne容量数据。

  |SLA项|定义|
  |-----|-----|
  |请求成功率| ≥99.9%|
  |可用性|Tier 1|
  |数据一致性|最终一致，不一致时长<1min|
  |吞吐量|1200 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/capacity/v1/capbase/azones/{{azoneId}}/resource-types/{{resourceType}}/current-capacities`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --azoneId
    required    string    path    可用区的ID，获取参考“资源管理”章节中“查询指定资源类型的所有实例”接口，接口url为“rest/cmdb/v1/instances/SYS_Azone”，具体值为响应示例中“objList” 中“resId”。范围是0 - FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF，16进制32位数。
  --resourceType
    required    string    path    资源类型，支持同时传入多个资源类型同时查询多种资源类型的容量信息，传入多个资源类型时使用逗号分隔，可取值为：
    * cpu
    * memory
    * storage-pool
    * bms
    * npu
    * gpu
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCapacityAzoneInfo --cli-profile=profileName --azoneId=value --resourceType=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务暂无内置错误码数据。
