# ShowStorCapacityRegionByDimension

查询指定区域的存储池按照volumeTypeName（存储池卷类型）维度划分后的容量信息。查询范围：仅支持查询本级ManageOne容量数据。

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
- 请求方式：`GET /rest/capacity/v1/capbase/regions/{{regionId}}/resource-types/storage-pool/dimension-types/{{dimensionType}}/capacities`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dimensionType
    required    string    path    维度查询类型，type取值可为volumeTypeName（存储池卷类型）。
  --regionId
    required    string    path    逻辑区域的ID，获取参考“资源管理”章节中“查询指定资源类型的所有实例”接口，接口url为“rest/cmdb/v1/instances/SYS_BusinessRegion”，具体值为响应示例中“objList” 中“resId”。范围是0 - FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF，16进制32位数，支持同时传入多个区域ID求容量总和，传入多个区域ID时使用逗号分隔。
  --limit
    optional    integer    query    分页长度，表示分页查询时每页的最大数据记录条数。
  --offset
    optional    integer    query    分页起始位置。
  --sort
    optional    string    query    排序字段，表示按照哪个字段排序，字段前面有-符号表示降序排列，没有-符号表示升序排列，当前支持的取值为：
    * storPoolTotalGb（存储池总容量）
    * storPoolAllocatedRatio（存储池分配率）
    * storPoolUsageRatio（存储池使用率）
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ShowStorCapacityRegionByDimension --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowStorCapacityRegionByDimension --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "dimensionType": "value",
    "regionId": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ShowStorCapacityRegionByDimension --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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
          "dimensionValue": "SSD"
        }
      ]
    },
    {
      "capacity": {
        "actualCapacity": {
          "freeCapacity": {
            "capacityValue": "736",
            "displayCapacity": "736 GB",
            "ratio": 91.09,
            "unit": "GB"
          },
          "totalCapacity": {
            "capacityValue": "808",
            "displayCapacity": "808 GB",
            "unit": "GB"
          },
          "usedCapacity": {
            "capacityValue": "72",
            "displayCapacity": "72 GB",
            "ratio": 8.91,
            "unit": "GB"
          }
        },
        "collectTime": null,
        "oversubscriptionCapacity": {
          "allocatedCapacity": {
            "capacityValue": "600",
            "displayCapacity": "600 GB",
            "ratio": 74.26,
            "unit": "GB"
          },
          "freeCapacity": {
            "capacityValue": "208",
            "displayCapacity": "208 GB",
            "ratio": 25.74,
            "unit": "GB"
          },
          "oversubscriptionRatio": 1,
          "totalCapacity": {
            "capacityValue": "808",
            "displayCapacity": " 808 GB",
            "unit": "GB"
          }
        }
      },
      "dimensions": [
        {
          "dimensionType": "volumeTypeName",
          "dimensionValue": "SATA"
        }
      ]
    }
  ],
  "totalCount": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
