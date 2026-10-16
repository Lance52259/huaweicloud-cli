# ListExportTasks

应用服务器可调用此接口查询已创建的导出任务列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/export-tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    **参数说明**：Sp用户Token。通过调用IoBPS服务获取SP用户Token。
  --Stage-Auth-Token
    optional    string    header    **参数说明**：Stage用户的Token, 仅提供给IoStage服务使用。
  --resource_type
    required    string    query    导出源资源类型，支持批量任务导出类型BatchTask。
  --app_id
    optional    string    query    应用ID。此参数为非必选参数，rule_id不携带切app_type为APP时，该参数生效，用于兼容平台老用户存在多应用的场景。存在多应用的用户需要使用该接口时，必须携带该参数指定查询哪个应用下的消息订阅，否则接口会提示错误。如果用户存在多应用，同时又不想携带该参数，可以联系华为技术支持对用户数据做应用合并。
  --app_type
    optional    string    query    租户规则的生效范围，默认GLOBAL，rule_id不携带的时候，该参数生效，取值如下：
    - GLOBAL：生效范围为租户级
    - APP：生效范围为应用级，如果类型为APP，需要携带app_id，如果不带，生效范围为defaultApp。
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为1-50的整数。
  --marker
    optional    string    query    上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
  --offset
    optional    integer    query    表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
  --resource_condition
    optional    string    query    资源过滤条件，Json格式，里面是(K,V)键值对，当resource_type为BatchTasks时填写填写key为task_id，value为BatchTask的task_id(task_id从批量任务接口获得)。当app_type为APP时，导出的结果也会在该app范围内，否则为租户级别筛选。
```

## 请求示例

1. 执行 `hcloud IoTDA ListExportTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListExportTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "app_type": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "resource_condition": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud IoTDA ListExportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  export_tasks.[N].export_task_id
    string    导出任务唯一id。
  export_tasks.[N].resource_type
    string    导出源资源类型，支持批量任务导出类型BatchTask。
  export_tasks.[N].resource_condition
    object    资源过滤条件，Json格式，里面是(K,V)键值对，当resource_type为BatchTask时填写填写key为task_id，value为BatchTask的task_id(task_id从批量任务接口获得)。
  export_tasks.[N].export_format
    string    导出格式，目前xls格式。
  export_tasks.[N].status
    string    任务状态，状态分别有：Processing：执行中，Success：成功，Failed：失败。
  export_tasks.[N].export_count
    integer    已导出的资源数量。
  export_tasks.[N].progress
    integer    导出任务的执行进度，取值范围为1-100，当100表示进度为100%，任务完成。
  export_tasks.[N].create_time
    string    在物联网平台创建产品的时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z'，如2020-08-12T12:12:12.333Z。
  export_tasks.[N].end_time
    string    导出任务的执行结束时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z'，如2020-08-12T12:12:12.333Z。
  export_tasks.[N].app_type
    string    租户规则的生效范围，默认GLOBAL，取值如下：
    - GLOBAL：生效范围为租户级
    - APP：生效范围为应用级，如果类型为APP，需要携带app_id，如果不带，生效范围为defaultApp。
  export_tasks.[N].app_id
    string    应用ID。此参数为非必选参数，用于兼容平台老用户存在多应用的场景。存在多应用的用户需要使用该接口时，必须携带该参数指定创建的规则归属到哪个应用下，否则接口会提示错误。如果用户存在多应用，同时又不想携带该参数，可以联系华为技术支持对用户数据做应用合并。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "export_tasks": [
    {
      "app_id": "string",
      "app_type": "string",
      "create_time": "2020-08-12T12:12:12.333Z",
      "end_time": "2020-08-12T12:12:12.333Z",
      "export_count": 10000,
      "export_format": "xls",
      "export_task_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
      "progress": 98,
      "resource_condition": {
        "task_id": "32822e5744a45ede319d2c50"
      },
      "resource_type": "BatchTask",
      "status": "Processing"
    }
  ],
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
