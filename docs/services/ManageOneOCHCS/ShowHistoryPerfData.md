# ShowHistoryPerfData

查询历史性能数据，根据传入参数中的"range"字段所取的枚举值或从开始到结束时间范围内的查询数据。有汇聚数据情况下，返回结果序列是平均值序列，并包含最大值、最小值以及对应时间戳。

  |SLA项|定义|
  |-----|-----|
  |请求成功率|≥99.9%|
  |可用性|Tier1|
  |数据一致性|最终一致，不一致时长<1 min|
  |吞吐量|700 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/performance/v1/data-svc/history-data/action/query`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --HistoryPerfDataRequest
    required    object    body    -
  --indicator_ids.[N]
    required    array<integer>    body    监控指标标识列表。监控指标标识列表获取参考“性能监控”章节中“获取监控对象类型支持的监控指标”接口，接口url为“/rest/performance/v1/mgr-svc/obj-types/{obj-type-id}/indicators”，具体值为响应示例中“indicator_ids”。
  --obj_ids.[N]
    required    array<string>    body    监控对象标识列表，对应资源管理实例ID。管理实例ID获取参考“资源管理”章节中“查询指定资源类型的所有实例”接口，接口url为“/rest/cmdb/v1/instances/{className}”或 “租户保障”章节中“租户资源查询接口”接口，接口url为“/rest/tenant-resource/v1/tenant/resources/{class-name}”，管理实例ID的具体值为响应示例中“objList” 中“resId”。 查询资源管理实例ID前需要调用“性能监控”章节“获取所有监控对象类型”接口查询“obj_type_id”和“resource_category”的对应关系。如果“obj_type_id”对应的“resource_category”值为“CLOUD_BANDWIDTHS”，“CLOUD_BMS”，“CLOUD_DCS”，“CLOUD_ELB”，“CLOUD_FLOATING_IPS”、“CLOUD_HOST_NIC”、“CLOUD_LISTENER”、“CLOUD_NODE”、“CLOUD_OBS”、“CLOUD_ODS_CDB”、“CLOUD_ODS_PDB”、“CLOUD_RDS”、“CLOUD_SFS_SHARE”、“CLOUD_TASK”、“CLOUD_VM”、“CLOUD_VM_NIC”、“CLOUD_VOLUME”、“CLOUD_VSM”则查询接口“/rest/tenant-resource/v1/tenant/resources/{class-name}”，调用接口时“class-name”的值传“resource_category”的值。如果“obj_type_id”对应的“resource_category”为“SYS_BigDataCluster”、“SYS_BigDataHost”、“SYS_CHSM”、“SYS_Cluster”、“SYS_Controller”、“SYS_FCSwitch”、“SYS_FCSwitchPort”、“SYS_Lun”、“SYS_NPU”、“SYS_NetworkDevice”、“SYS_NetworkDeviceBoard”、“SYS_NetworkDevicePort”、“SYS_OpticalTerminationPoint”、“SYS_PhysicalHost”、“SYS_PhysicalServer”、“SYS_Psu”、“SYS_StorDevice”、“SYS_StorageDisk”、“SYS_StoragePool”、“SYS_StoragePort”、“SYS_VM”、“SYS_VM_NIC”、“SYS_X86Server”则查询接口“/rest/cmdb/v1/instances/{className}”，调用接口时“className”的值传“resource_category”的值。
  --obj_type_id
    required    integer    body    监控对象类型标识。监控对象类型标识获取参考“性能监控”章节中“获取所有监控对象类型”接口，接口url为“/rest/performance/v1/mgr-svc/obj-types”，具体值为响应示例中“obj_type_id”。
  --begin_time
    optional    integer    body    查询开始时刻，必须比 end_time 小，仅 range 为 BEGIN_END_TIME 时生效。
  --end_time
    optional    integer    body    查询结束时刻，必须比 begin_time 大，仅 range 为 BEGIN_END_TIME 时生效。
  --ext_dimensions.[N].field
    optional    string    body    性能指标维度的名称。
  --ext_dimensions.[N].value
    optional    string    body    性能指标维度的值。
  --indicators.[N]
    optional    array<string>    body    监控指标列表。
  --interval
    optional    string    body    间隔粒度枚举字符串，要求全大写
  --obj_type
    optional    string    body    监控对象类型。
  --projectIds.[N]
    optional    array<string>    body    租户项目ID列表。
  --range
    optional    string    body    时间范围枚举字符串，要求全大写。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowHistoryPerfData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowHistoryPerfData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "HistoryPerfDataRequest": "value",
    "begin_time": 1,
    "end_time": 1,
    "ext_dimensions": [
      {
        "field": "value",
        "value": "value"
      }
    ],
    "indicator_ids": [
      {}
    ],
    "indicators": [
      {}
    ],
    "interval": "value",
    "obj_ids": [
      {}
    ],
    "obj_type": "value",
    "obj_type_id": 1,
    "projectIds": [
      {}
    ],
    "range": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowHistoryPerfData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "47FEBD5002AB344D90EC6CFCD6127BA3": {
      "1407379178586113": {
        "avg": {
          "1552480943834": "48.55555555555556"
        },
        "max": {
          "1552480740000": "49.0"
        },
        "min": {
          "1552480890000": "48.0"
        },
        "series": [
          {
            "1552480500000": "49.0"
          },
          {
            "1552480800000": "48.42857142857143"
          }
        ]
      },
      "1407379178651656": {
        "avg": {
          "1552480943834": "80.0"
        },
        "max": {
          "1552480740000": "80.0"
        },
        "min": {
          "1552480740000": "80.0"
        },
        "series": [
          {
            "1552480500000": "80.0"
          },
          {
            "1552480800000": "80.0"
          }
        ]
      }
    }
  },
  "error_code": 0,
  "error_msg": "Successful",
  "status_code": 200
}
```

## 常见错误码

该云服务暂无内置错误码数据。
