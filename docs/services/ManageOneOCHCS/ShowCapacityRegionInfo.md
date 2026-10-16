# ShowCapacityRegionInfo

Obtain the current capacity information of the specified resource type in specified Region. Only the capacity data of ManageOne at the current level can be queried.

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99.9%|
  |Availability|Tier 1|
  |Data Consistency|Eventually consistent, inconsistent duration < 1min|
  |Throughput|1200 times/minute|
  |TP50 Request Delay|500 ms|
  |TP99.9 Request Delay|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/capacity/v1/capbase/regions/{{regionId}}/resource-types/{{resourceType}}/current-capacities`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --regionId
    required    string    path    逻辑区域的ID，获取参考“资源管理”章节中“查询指定资源类型的所有实例”接口，接口url为“rest/cmdb/v1/instances/SYS_BusinessRegion”，具体值为响应示例中“objList” 中“resId”。范围是0 - FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF，16进制32位数。
  --resourceType
    required    string    path    资源类型，支持同时传入多个资源类型同时查询多种资源类型的容量信息，传入多个资源类型时使用逗号分隔，可取值为：
    * cpu
    * memory
    * storage-pool
    * bms
    * eip
    * obs 
    * npu
    * gpu
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowCapacityRegionInfo --cli-profile=profileName --regionId=value --resourceType=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务暂无内置错误码数据。
