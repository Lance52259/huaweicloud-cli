# CreateBatchTask

应用服务器可调用此接口为创建批量处理任务，对多个设备进行批量操作。当前支持批量软固件升级、批量创建设备、批量删除设备、批量冻结设备、批量解冻设备、批量创建命令、批量创建消息任务。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/batchtasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --task_name
    required    string    body    **参数说明**：批量任务名称。
    **取值范围**：长度不超过128，只允许中文、字母、数字、下划线（_）的组合。
  --task_type
    required    string    body    **参数说明**：批量任务类型。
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
    optional    string    body    **参数说明**：资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的批量任务归属到哪个资源空间下，否则创建的批量任务将会归属到[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --document
    optional    object    body    **参数说明**：执行任务数据文档，Json格式，Json里面是(K,V)键值对。当task_type为firmwareUpgrade，softwareUpgrade，createCommands，createAsyncCommands，createMessages，updateDeviceShadows，支持该参数。
    - softwareUpgrade|firmwareUpgrade|moduleUpgrade，需要填写key为package_ids，value为在平台上传的软固件附件id，id由portal软件库包管理上传并查询获得。eg：“{"package_ids": ["32822e5744a45ede319d2c50"]}”。
    - createCommands，需要填写同步命令相关参数，eg：“{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"}}”，参考[[设备同步命令](https://support.huaweicloud.com/api-iothub/iot_06_v5_0038.html)](tag:hws)[[设备同步命令](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0038.html)](tag:hws_hk))。
    - createAsyncCommands，需要填写异步命令相关参数，eg：“{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"},"expire_time":0,"send_strategy":"immediately"}”，参考[[设备异步命令](https://support.huaweicloud.com/api-iothub/iot_06_v5_0040.html)](tag:hws)[[设备异步命令](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0040.html)](tag:hws_hk))。
    - createMessages，需要填写消息下发相关参数，eg：“{"message_id":"99b32da9-cd17-4cdf-a286-f6e849cbc364","name":"messageName","message":"HelloWorld","encoding":"none","payload_format":"standard","topic":"messageDown","topic_full_name":"/device/message/down"}”，参考[[下发设备消息](https://support.huaweicloud.com/api-iothub/iot_06_v5_0059.html)](tag:hws)[[下发设备消息](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0059.html)](tag:hws_hk))。
    - updateDeviceShadows，需要填写配置设备影子相关参数，eg：“{"shadow": [{"service_id": "WaterMeter","desired": {"temperature": "60"}}]}”，参考[[配置设备影子预期数据](https://support.huaweicloud.com/api-iothub/iot_06_v5_0072.html)](tag:hws)[[配置设备影子预期数据](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0072.html)](tag:hws_hk))。限制说明：1. service_id和desired参数必填。2. 配置的service_id数量不大于5个且service_id不能重复。3. 配置参数内容大小不超过10K。
  --document_source
    optional    string    body    **参数说明**：上传的批量任务文件ID。当task_type为createDevices，updateDevices，deleteDevices，freezeDevices，unfreezeDevices时，支持该参数。使用该参数时，需要先调用批量任务的文件管理接口上传文件来获取文件ID，文件样例请参见 [批量注册设备模板](https://iot-developer.obs.cn-north-4.myhuaweicloud.com/IoTM/2023-3/BatchCreateDevices_Template.xlsx)，[批量更新设备模板](https://iot-developer.obs.cn-north-4.myhuaweicloud.com/IoTM/2023-3/BatchUpdateDevices_Template.xlsx)，[批量删除设备模板](https://developer.obs.cn-north-4.myhuaweicloud.com/template/BatchDeleteDevices_Template.xlsx)，[批量冻结设备模板](https://developer.obs.cn-north-4.myhuaweicloud.com/template/BatchFreezeDevices_Template.xlsx)，[批量解冻设备模板](https://developer.obs.cn-north-4.myhuaweicloud.com/template/BatchUnfreezeDevices_Template.xlsx)。同时使用targets、targets_filter、document_source参数时，只有一个参数会生效，且平台优先使用targets，其次是targets_filter，最后是document_source。
  --need_confirm
    optional    boolean    body    **参数说明**：当需要自主控制该任务时设置此参数，当task_type为firmwareUpgrade，softwareUpgrade，moduleUpgrade支持该参数。软固件升级的场景下，当need_confirm为true时，任务分发后所有子任务一直为waitting状态，需要调确认接口后才变为processing状态，任务开始分发，不设置或者设置为false时子任务自动分发。
    **取值范围**：true: 需要确认才分发子任务，false: 不需要确认自动分发子任务。
  --targets.[N]
    optional    array<string>    body    **参数说明**：执行批量任务的目标，此处填写device_id列表，且最多支持3万个device_id。当task_type为firmwareUpgrade，softwareUpgrade，deleteDevices，freezeDevices，unfreezeDevices，createCommands，createAsyncCommands，createMessages，updateDeviceShadows，支持该参数。同时使用targets、targets_filter、document_source参数时，只有一个参数会生效，且平台优先使用targets，其次是targets_filter，最后是document_source。
    **取值范围**：device_id列表。device_id支持长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --targets_filter.{*}
    optional    object    body    **参数说明**：任务目标筛选参数。Json格式，里面是一个个键值对，（K,V）格式标识筛选targets需要的参数，目前支持的K有group_ids（V填写group_id数组，eg:["e495cf17-ff79-4294-8f64-4d367919d665"]，任务则会筛选出来符合该群组条件的设备作为目标）。当task_type为firmwareUpgrade，softwareUpgrade，deleteDevices，freezeDevices，unfreezeDevices，createCommands，createAsyncCommands，createMessages，updateDeviceShadows，支持该参数。同时使用targets、targets_filter、document_source参数时，只有一个参数会生效，且平台优先使用targets，其次是targets_filter，最后是document_source。
  --task_ext_info
    optional    object    body    **参数说明**：批量任务额外扩展信息，当task_type为firmwareUpgrade，softwareUpgrade支持该参数。软固件升级的场景下，平台下发获取版本信息通知和平台下发升级通知将携带该字段。
    **取值范围**：最长不超过512个字符。
  --task_mode
    optional    string    body    **参数说明**：批量任务的模式，当前只支持网关模式，当task_type为firmwareUpgrade，softwareUpgrade支持该参数。软固件升级的场景下，若升级的设备为某个网关的子设备，则平台下发获取版本信息通知和平台下发升级通知将携带task_id（软固件升级批量任务的任务ID）和sub_device_count（批量任务中网关设备包含的升级子设备数量）字段。
    **取值范围**：GATEWAY: 网关模式。
  --task_policy.retry_count
    optional    integer    body    **参数说明**：批量任务子任务自动重试次数。
    **取值范围**：如果传入retry_interval参数，则需传入该参数，最大支持重试5次。
  --task_policy.retry_interval
    optional    integer    body    **参数说明**：批量任务子任务失败后，自动重试时间间隔，单位：分钟。
    **取值范围**：最大1440(24小时)，不传入此参数表示不重试，如果传入retry_count参数则需要传入该参数。
  --task_policy.schedule_time
    optional    string    body    **参数说明**：批量任务指定执行时间。
    **取值范围**：7天内，不传入此参数表示立即执行，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateBatchTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateBatchTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "Ev8FVvCfOdQDzrFrxSOemiw_aMca",
    "document": {
      "package_ids": [
        "32822e5744a45ede319d2c50"
      ]
    },
    "document_source": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "need_confirm": false,
    "targets": [
      {}
    ],
    "targets_filter": {
      "{*}": "value"
    },
    "task_ext_info": {},
    "task_mode": "GATEWAY",
    "task_name": "BatchCommandTask",
    "task_policy": {
      "retry_count": 5,
      "retry_interval": 60,
      "schedule_time": "20151212T121212Z"
    },
    "task_type": "softwareUpgrade"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateBatchTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  task_id
    string    批量任务ID，创建批量任务时由物联网平台分配获得。
  task_name
    string    批量任务名称。
  task_type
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
  task_mode
    string    **参数说明**：批量任务的模式，当前只支持网关模式，当task_type为firmwareUpgrade，softwareUpgrade支持该参数。软固件升级的场景下，若升级的设备为某个网关的子设备，则平台下发获取版本信息通知和平台下发升级通知将携带task_id（软固件升级批量任务的任务ID）和sub_device_count（批量任务中网关设备包含的升级子设备数量）字段。
    **取值范围**：GATEWAY: 网关模式。
  need_confirm
    boolean    **参数说明**：当需要自主控制该任务时设置此参数，当task_type为firmwareUpgrade，softwareUpgrade,moduleUpgrade支持该参数。软固件升级的场景下，当need_confirm为true时，任务分发后所有子任务一直为waitting状态，需要调确认接口后才变为processing状态，任务开始分发，不设置或者设置为false时子任务自动分发。
    **取值范围**：true: 需要确认才分发子任务，false: 不需要确认自动分发子任务。
  task_ext_info
    object    **参数说明**：批量任务额外扩展信息，当task_type为firmwareUpgrade，softwareUpgrade支持该参数。软固件升级的场景下，平台下发获取版本信息通知和平台下发升级通知将携带该字段。
    **取值范围**：最长不超过512个字符。
  targets.[N]
    array<string>    执行批量任务的目标，当task_type为firmwareUpgrade，softwareUpgrade，deleteDevices，freezeDevices，unfreezeDevices，createCommands，createAsyncCommands，createMessages，updateDeviceShadows，此处填写device_id列表。
  targets_filter.{*}
    object    任务目标筛选参数。Json格式，里面是一个个键值对，（K,V）格式标识筛选targets需要的参数，目前支持的K有group_ids（V填写group_id数组，eg:["e495cf17-ff79-4294-8f64-4d367919d665"]，任务则会筛选出来符合该群组条件的设备作为目标）
  document
    object    执行任务数据文档，Json格式。(当task_type为softwareUpgrade|firmwareUpgrade，也就是软固件升级任务时，Json里面是(K,V)键值对，需要填写key为package_id，value为在平台上传的软固件附件id，id由portal软件库包管理上传并查询获得。当task_type为createCommands，也就是批量创建同步命令任务时，Json里面是命令相关参数，eg：{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"}}，参考[[设备同步命令](https://support.huaweicloud.com/api-iothub/iot_06_v5_0038.html)](tag:hws)[[设备同步命令](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0038.html)](tag:hws_hk))。当task_type为createAsyncCommands，也就是批量创建异步命令任务时，Json里面是命令相关参数，eg：{"service_id":"water","command_name":"ON_OFF","paras":{"value":"ON"},"expire_time":0,"send_strategy":"immediately"}，参考[[设备异步命令](https://support.huaweicloud.com/api-iothub/iot_06_v5_0040.html)](tag:hws)[[设备异步命令](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0040.html)](tag:hws_hk))。当task_type为updateDeviceShadows，也就是批量配置设备影子任务时，Json里面是命令相关参数，eg：{"shadow": [{"service_id": "WaterMeter","desired": {"temperature": "60"}}]}，参考[[配置设备影子预期数据](https://support.huaweicloud.com/api-iothub/iot_06_v5_0072.html)](tag:hws)[[配置设备影子预期数据](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0072.html)](tag:hws_hk))。
  task_policy.schedule_time
    string    **参数说明**：批量任务指定执行时间。
    **取值范围**：7天内，不传入此参数表示立即执行，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  task_policy.retry_count
    integer    **参数说明**：批量任务子任务自动重试次数。
    **取值范围**：如果传入retry_interval参数，则需传入该参数，最大支持重试5次。
  task_policy.retry_interval
    integer    **参数说明**：批量任务子任务失败后，自动重试时间间隔，单位：分钟。
    **取值范围**：最大1440(24小时)，不传入此参数表示不重试，如果传入retry_count参数则需要传入该参数。
  status
    string    批量任务的状态，可选参数，取值范围：Success|Fail|Processing|PartialSuccess|Stopped|Waitting|Initializing|Stopping。
    - Initializing: 初始化中。
    - Waitting: 等待中。
    - Processing: 执行中。
    - Success: 成功。
    - Fail: 失败。
    - PartialSuccess: 部分成功。
    - Stopped: 停止。
    - Stopping 停止中。
  status_desc
    string    批量任务状态描述(包含主任务失败错误信息)
  task_progress.total
    integer    子任务总个数。
  task_progress.processing
    integer    正在执行的子任务个数。
  task_progress.success
    integer    执行成功的子任务个数。
  task_progress.fail
    integer    执行失败的的子任务个数。
  task_progress.waitting
    integer    等待执行的子任务个数。
  task_progress.fail_wait_retry
    integer    失败等待重试的子任务个数。
  task_progress.stopped
    integer    停止的子任务个数。
  task_progress.removed
    integer    移除的子任务个数。
  create_time
    string    批量任务的创建时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
