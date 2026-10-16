# ListAsyncCommands

查询设备下队列中的命令（处理中的命令），包含PENDING、SENT、DELIVERED三种状态，注意：DELIVERED状态的命令经过系统设定的一段时间（具体以系统配置为准）仍然没有更新，就会从队列中移除，变为历史命令。


- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/devices/{{device_id}}/async-commands`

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
  --device_id
    required    string    path    **参数说明**：下发命令的设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --command_name
    optional    string    query    **参数说明**：命令名称。
  --end_time
    optional    string    query    **参数说明**：查询命令下发时间在endTime之前的记录，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数，默认值为10，取值范围为1-50的整数。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
  --start_time
    optional    string    query    **参数说明**：查询命令下发时间在startTime之后的记录，格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  --status
    optional    string    query    **参数说明**：命令状态。
```

## 请求示例

1. 执行 `hcloud IoTDA ListAsyncCommands --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListAsyncCommands --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "device_id": "value",
    "project_id": "value"
  },
  "query": {
    "command_name": "value",
    "end_time": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

```bash
hcloud IoTDA ListAsyncCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commands.[N].device_id
    string    设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
  commands.[N].command_id
    string    设备命令ID，用于唯一标识一条命令，在下发设备命令时由物联网平台分配获得。
  commands.[N].service_id
    string    设备命令所属的设备服务ID，在设备关联的产品模型中定义。
  commands.[N].command_name
    string    设备命令名称，在设备关联的产品模型中定义。
  commands.[N].expire_time
    integer    物联网平台缓存命令的时长， 单位秒。
  commands.[N].status
    string    下发命令的状态。
    ·PENDING表示未下发,在物联网平台缓存着
    ·EXPIRED表示命令已经过期，即缓存的时间超过设定的expire_time
    ·SENT表示命令正在下发
    ·DELIVERED表示命令已送达设备
    ·SUCCESSFUL表示命令已经成功执行
    ·FAILED表示命令执行失败
    ·TIMEOUT表示命令下发之后，没有收到设备确认或者响应结果一定时间后超时
  commands.[N].created_time
    string    命令的创建时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  commands.[N].sent_time
    string    物联网平台发送命令的时间，如果命令是立即下发， 则该时间与命令创建时间一致， 如果是缓存命令， 则是命令实际下发的时间。"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  commands.[N].delivered_time
    string    物联网平台将命令送达到设备的时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  commands.[N].send_strategy
    string    下发策略， immediately表示立即下发，delay表示缓存起来，等数据上报或者设备上线之后下发。
  commands.[N].response_time
    string    设备响应命令的时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  page.count
    integer    满足查询条件的记录总数。
  page.marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commands": [
    {
      "command_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
      "command_name": "ON_OFF",
      "created_time": "20151212T121212Z",
      "delivered_time": "20151212T131212Z",
      "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "expire_time": 0,
      "response_time": "20151212T131212Z",
      "send_strategy": "immediately",
      "sent_time": "20151212T121212Z",
      "service_id": "Switch",
      "status": "PENDING"
    }
  ],
  "page": {
    "count": 100,
    "marker": "5c8f3d2d3df1f10d803adbda"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
