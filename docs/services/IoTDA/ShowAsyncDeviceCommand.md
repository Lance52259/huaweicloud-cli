# ShowAsyncDeviceCommand

物联网平台可查询指定id的命令。


- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/devices/{{device_id}}/async-commands/{{command_id}}`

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
  --command_id
    required    string    path    **参数说明**：下发命令的命令id，用于唯一标识一个消息，在下发命令时由物联网平台分配获得。
    **取值范围**：长度不超过100，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --device_id
    required    string    path    **参数说明**：下发命令的设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
```

## 请求示例

1. 执行 `hcloud IoTDA ShowAsyncDeviceCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ShowAsyncDeviceCommand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "command_id": "value",
    "device_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA ShowAsyncDeviceCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  device_id
    string    设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
  command_id
    string    设备命令ID，用于唯一标识一条命令，在下发设备命令时由物联网平台分配获得。
  service_id
    string    设备命令所属的设备服务ID，在设备关联的产品模型中定义。
  command_name
    string    设备命令名称，在设备关联的产品模型中定义。
  paras
    object    设备执行的命令，Json格式，里面是一个个健值对，如果service_id不为空，每个健都是profile中命令的参数名（paraName）;如果service_id为空则由用户自定义命令格式。设备命令示例：{"value":"1"}，具体格式需要应用和设备约定。
  expire_time
    integer    物联网平台缓存命令的时长， 单位秒。
  status
    string    下发命令的状态。
    ·PENDING表示未下发,在物联网平台缓存着
    ·EXPIRED表示命令已经过期，即缓存的时间超过设定的expire_time
    ·SENT表示命令正在下发
    ·DELIVERED表示命令已送达设备
    ·SUCCESSFUL表示命令已经成功执行
    ·FAILED表示命令执行失败
    ·TIMEOUT表示命令下发之后，没有收到设备确认或者响应结果一定时间后超时
  result
    object    设备命令执行的详细结果，由设备返回，Json格式。
  created_time
    string    命令的创建时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  sent_time
    string    物联网平台发送命令的时间，如果命令是立即下发， 则该时间与命令创建时间一致， 如果是缓存命令， 则是命令实际下发的时间。"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  delivered_time
    string    物联网平台将命令送达到设备的时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  send_strategy
    string    下发策略， immediately表示立即下发，delay表示缓存起来，等数据上报或者设备上线之后下发。
  response_time
    string    设备响应命令的时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "command_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "command_name": "ON_OFF",
  "created_time": "20151212T121212Z",
  "delivered_time": "20151212T121212Z",
  "device_id": "c1224afb-e9f0-4916-8220-b6bab568e888",
  "expire_time": 0,
  "paras": {
    "value": "ON"
  },
  "response_time": "20151212T131312Z",
  "result": {
    "code": 200
  },
  "send_strategy": "immediately",
  "sent_time": "20151212T121212Z",
  "service_id": "Switch",
  "status": "DELIVERED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
