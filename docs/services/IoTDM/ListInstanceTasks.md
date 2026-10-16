# ListInstanceTasks

用户可以调用此接口查询设备接入实例任务列表。


- 云服务：IoTDM（IoTDM）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/iotda-instances/{{instance_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数说明**：实例ID。
    **取值范围**：长度不超过36，由小写字母[a-f]、数字、连接符（-）的组成。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-500的整数，默认为500。
  --marker
    optional    string    query    上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。 - 限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。 取值范围：0-500的整数，默认为0。
```

## 请求示例

1. 执行 `hcloud IoTDM ListInstanceTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDM ListInstanceTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

```bash
hcloud IoTDM ListInstanceTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
  tasks.[N].task_id
    string    **参数说明**：实任务ID。
  tasks.[N].type
    string    **参数说明**：实例任务类型。
    **取值范围**：
    - CREATE：创建实例任务
    - MODIFY：实例规格变更任务
    - DELETE：实例删除任务
    - FREEZE：实例冻结任务
    - UNFREEZE：实例解冻任务
    - UPDATE_ACCESS_CONFIG：修改实例接入信息任务
    - UPDATE_ALLOW_LISTS： 修改实例接入白名单任务
    - OPEN_SNAT：启用实例SNAT配置任务
  tasks.[N].status
    string    **参数说明**：任务状态。
    **取值范围**：
    - PENDING：等待执行
    - RUNNING：执行中
    - SUCCESS：执行成功
    - FAILED：执行失败
  tasks.[N].status_detail
    string    **参数说明**：任务状态描述。
  tasks.[N].create_time
    string    **参数说明**：实例任务的创建时间。格式为："yyyy-MM-dd'T'HH:mm:ss.SSS'Z'"
  tasks.[N].start_time
    string    **参数说明**：实例任务的开始时间。格式为："yyyy-MM-dd'T'HH:mm:ss.SSS'Z'"
  tasks.[N].end_time
    string    **参数说明**：实例任务的结束时间。格式为："yyyy-MM-dd'T'HH:mm:ss.SSS'Z'"
  tasks.[N].target_config.flavor.type
    string    **参数说明**：待创建设备接入实例的规格名称。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)中的规格编码。
  tasks.[N].target_config.flavor.size
    integer    **参数说明**：待创建设备接入标准版实例的单元数量。详情请参见[[产品规格说明](https://support.huaweicloud.com/productdesc-iothub/iot_04_0014.html)](tag:hws)[[产品规格说明](https://support.huaweicloud.com/intl/zh-cn/productdesc-iothub/iot_04_0014.html)](tag:hws_hk)。当instance_type是standard时，该参数必填。
  tasks.[N].target_config.charge_mode
    string    **参数说明**：实例的付费方式。
    **取值范围**：
    - prePaid：包年/包月
    - postPaid：按需计费
  tasks.[N].operate_window.start_time
    string    **参数说明**：变更时间窗开始时间，UTC时间，格式为："HH:mm"
  tasks.[N].operate_window.end_time
    string    **参数说明**：变更时间窗结束时间，UTC时间，格式为："HH:mm"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page": {
    "count": 1,
    "marker": 1805431584415871305
  },
  "tasks": [
    {
      "create_time": "2020-08-19T01:52:49.493Z",
      "end_time": "2020-08-19T01:52:49.492Z",
      "operate_window": null,
      "start_time": "2020-08-19T01:52:49.492Z",
      "status": "SUCCESS",
      "target_config": null,
      "task_id": "075f413d-a3bb-4243-974d-8eb9221c2df8",
      "type": "CREATE"
    },
    {
      "create_time": "2021-08-19T01:52:49.493Z",
      "end_time": "2021-08-19T01:52:49.492Z",
      "operate_window": {
        "end_time": "22:00",
        "start_time": "18:00"
      },
      "start_time": "2021-08-19T01:52:49.492Z",
      "status": "PENDING",
      "target_config": {
        "flavor": {
          "size": 2,
          "type": "iotda.standard.s2"
        }
      },
      "task_id": "075f413d-a3bb-4243-974d-8eb9221c1234",
      "type": "MODIFY"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
