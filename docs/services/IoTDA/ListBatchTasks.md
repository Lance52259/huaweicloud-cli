# ListBatchTasks

应用服务器可调用此接口查询物联网平台中批量任务列表，每一个任务又包括具体的任务内容、任务状态、任务完成情况统计等。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/batchtasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --task_type
    required    string    query    **参数说明**：批量任务类型。
    **取值范围**：
    - softwareUpgrade: 软件升级任务
    - firmwareUpgrade: 固件升级任务
    - moduleUpgrade: 模块升级任务
    - createDevices: 批量创建设备任务
    - deleteDevices: 批量删除设备任务
    - freezeDevices: 批量冻结设备任务
    - unfreezeDevices: 批量解冻设备任务
    - createCommands: 批量创建同步命令任务
    - createAsyncCommands: 批量创建异步命令任务
    - createMessages: 批量创建消息任务
    - updateDeviceShadows：批量配置设备影子任务
    - updateDevices：批量更新设备任务
  --app_id
    optional    string    query    **参数说明**：资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，可以携带该参数查询指定资源空间下的任务列表，不携带该参数则会查询该用户下所有任务列表。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。 
    **取值范围**：0-500的整数，默认为0。
  --status
    optional    string    query    **参数说明**：批量任务的状态，可选参数。
    **取值范围**：
    - Initializing: 初始化中。
    - Waitting: 等待中。
    - Processing: 执行中。
    - Success: 成功。
    - Fail: 失败。
    - PartialSuccess: 部分成功。
    - Stopped: 停止。
    - Stopping: 停止中。
```

## 请求示例

1. 执行 `hcloud IoTDA ListBatchTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListBatchTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "status": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud IoTDA ListBatchTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  batchtasks.[N].task_id
    string    批量任务ID，创建批量任务时由物联网平台分配获得。
  batchtasks.[N].task_name
    string    批量任务名称。
  batchtasks.[N].task_type
    string    批量任务类型，取值范围：firmwareUpgrade，softwareUpgrade，createDevices，deleteDevices，freezeDevices，unfreezeDevices，createCommands，createAsyncCommands，createMessages，updateDeviceShadows。
    - softwareUpgrade: 软件升级任务
    - firmwareUpgrade: 固件升级任务
    - createDevices: 批量创建设备任务
    - deleteDevices: 批量删除设备任务
    - freezeDevices: 批量冻结设备任务
    - unfreezeDevices: 批量解冻设备任务
    - createCommands: 批量创建同步命令任务
    - createAsyncCommands: 批量创建异步命令任务
    - createMessages: 批量创建消息任务
    - updateDeviceShadows: 批量配置设备影子任务
    - updateDevices：批量更新设备任务
  batchtasks.[N].task_mode
    string    **参数说明**：批量任务的模式，当前只支持网关模式，当task_type为firmwareUpgrade，softwareUpgrade支持该参数。软固件升级的场景下，若升级的设备为某个网关的子设备，则平台下发获取版本信息通知和平台下发升级通知将携带task_id（软固件升级批量任务的任务ID）和sub_device_count（批量任务中网关设备包含的升级子设备数量）字段。
    **取值范围**：GATEWAY: 网关模式。
  batchtasks.[N].need_confirm
    boolean    **参数说明**：当需要自主控制该任务时设置此参数，当task_type为firmwareUpgrade，softwareUpgrade,moduleUpgrade支持该参数。软固件升级的场景下，当need_confirm为true时，任务分发后所有子任务一直为waitting状态，需要调确认接口后才变为processing状态，任务开始分发，不设置或者设置为false时子任务自动分发。
    **取值范围**：true: 需要确认才分发子任务，false: 不需要确认自动分发子任务。
  batchtasks.[N].task_ext_info
    object    **参数说明**：批量任务额外扩展信息，当task_type为firmwareUpgrade，softwareUpgrade支持该参数。软固件升级的场景下，平台下发获取版本信息通知和平台下发升级通知将携带该字段。
    **取值范围**：最长不超过512个字符。
  batchtasks.[N].targets.[N]
    array<string>    执行批量任务的目标，当task_type为firmwareUpgrade，softwareUpgrade，deleteDevices，freezeDevices，unfreezeDevices，createCommands，createAsyncCommands，createMessages，updateDeviceShadows，此处填写device_id列表。
  batchtasks.[N].targets_filter.{*}
    object    任务目标筛选参数。Json格式，里面是一个个键值对，（K,V）格式标识筛选targets需要的参数，目前支持的K有group_ids（V填写group_id数组，eg:["e495cf17-ff79-4294-8f64-4d367919d665"]，任务则会筛选出来符合该群组条件的设备作为目标）
  batchtasks.[N].document
    object    执行任务数据文档，Json格式。(当task_type为softwareUpgrade|firmwareUpgrade，也就是软固件升级任务时，Json里面是(K,V)键值对，需要填写key为package_id，value为在平台上传的软固件附件id，id由portal软件库包管理上传并查询获得。当task_type为createCommands，也就是批量创建同步命令任务时，Json里面是命令相关参数，eg：{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"}}，参考[[设备同步命令](https://support.huaweicloud.com/api-iothub/iot_06_v5_0038.html)](tag:hws)[[设备同步命令](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0038.html)](tag:hws_hk))。当task_type为createAsyncCommands，也就是批量创建异步命令任务时，Json里面是命令相关参数，eg：{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"},"expire_time":0,"send_strategy":"immediately"}，参考[[设备异步命令](https://support.huaweicloud.com/api-iothub/iot_06_v5_0040.html)](tag:hws)[[设备异步命令](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0040.html)](tag:hws_hk))。当task_type为updateDeviceShadows，也就是批量配置设备影子任务时，Json里面是命令相关参数，eg：{"shadow": [{"service_id": "WaterMeter","desired": {"temperature": "60"}}]}，参考[[配置设备影子预期数据](https://support.huaweicloud.com/api-iothub/iot_06_v5_0072.html)](tag:hws)[[配置设备影子预期数据](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0072.html)](tag:hws_hk))。
  batchtasks.[N].task_policy.schedule_time
    string    **参数说明**：批量任务指定执行时间。
    **取值范围**：7天内，不传入此参数表示立即执行，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  batchtasks.[N].task_policy.retry_count
    integer    **参数说明**：批量任务子任务自动重试次数。
    **取值范围**：如果传入retry_interval参数，则需传入该参数，最大支持重试5次。
  batchtasks.[N].task_policy.retry_interval
    integer    **参数说明**：批量任务子任务失败后，自动重试时间间隔，单位：分钟。
    **取值范围**：最大1440(24小时)，不传入此参数表示不重试，如果传入retry_count参数则需要传入该参数。
  batchtasks.[N].status
    string    批量任务的状态，可选参数，取值范围：Success|Fail|Processing|PartialSuccess|Stopped|Waitting|Initializing|Stopping。
    - Initializing: 初始化中。
    - Waitting: 等待中。
    - Processing: 执行中。
    - Success: 成功。
    - Fail: 失败。
    - PartialSuccess: 部分成功。
    - Stopped: 停止。
    - Stopping 停止中。
  batchtasks.[N].status_desc
    string    批量任务状态描述(包含主任务失败错误信息)
  batchtasks.[N].task_progress.total
    integer    子任务总个数。
  batchtasks.[N].task_progress.processing
    integer    正在执行的子任务个数。
  batchtasks.[N].task_progress.success
    integer    执行成功的子任务个数。
  batchtasks.[N].task_progress.fail
    integer    执行失败的的子任务个数。
  batchtasks.[N].task_progress.waitting
    integer    等待执行的子任务个数。
  batchtasks.[N].task_progress.fail_wait_retry
    integer    失败等待重试的子任务个数。
  batchtasks.[N].task_progress.stopped
    integer    停止的子任务个数。
  batchtasks.[N].task_progress.removed
    integer    移除的子任务个数。
  batchtasks.[N].create_time
    string    批量任务的创建时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "batchtasks": [
    {
      "create_time": "20151212T121212Z",
      "document": {
        "package_id": "32822e5744a45ede319d2c50"
      },
      "status": "Success",
      "status_desc": "string",
      "targets": [
        "e495cf17-ff79-4294-8f64-4d367919d665"
      ],
      "targets_filter": {
        "group_ids": [
          "e495cf17-ff79-4294-8f64-4d367919d665"
        ]
      },
      "task_id": "5c8ba99030344005c02316ad",
      "task_name": "testname",
      "task_policy": {
        "retry_count": 5,
        "retry_interval": 60,
        "schedule_time": "20151212T121212Z"
      },
      "task_progress": {
        "fail": 0,
        "fail_wait_retry": 0,
        "processing": 0,
        "stopped": 0,
        "success": 0,
        "total": 0,
        "waitting": 0
      },
      "task_type": "softwareUpgrade"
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
