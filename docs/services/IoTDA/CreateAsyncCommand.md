# CreateAsyncCommand

设备的产品模型中定义了物联网平台可向设备下发的命令，应用服务器可调用此接口向指定设备下发异步命令，以实现对设备的控制。平台负责将命令发送给设备，并将设备执行命令结果异步通知应用服务器。 命令执行结果支持灵活的数据流转，应用服务器通过调用物联网平台的创建规则触发条件（Resource:device.command.status，Event:update）、创建规则动作并激活规则后，当命令状态变更时，物联网平台会根据规则将结果发送到规则指定的服务器，如用户自定义的HTTP服务器，AMQP服务器，以及华为云的其他储存服务器等, 详情参考[[设备命令状态变更通知](https://support.huaweicloud.com/api-iothub/iot_06_v5_01212.html)](tag:hws)[[设备命令状态变更通知](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_01212.html)](tag:hws_hk)。
注意：
- 此接口适用于NB设备异步命令下发，暂不支持其他协议类型设备命令下发。
- 此接口仅支持单个设备异步命令下发，如需多个设备异步命令下发，请参见 [[创建批量任务](https://support.huaweicloud.com/api-iothub/iot_06_v5_0045.html)](tag:hws)[[创建批量任务](https://support.huaweicloud.com/intl/zh-cn/api-iothub/iot_06_v5_0045.html)](tag:hws_hk)。


- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/devices/{{device_id}}/async-commands`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --paras
    required    object    body    **参数说明**：设备执行的命令，Json格式，里面是一个个健值对，如果service_id不为空，每个健都是profile中命令的参数名（paraName）;如果service_id为空则由用户自定义命令格式。设备命令示例：{"value":"1"}，具体格式需要应用和设备约定， 最大32K。
  --send_strategy
    required    string    body    **参数说明**：下发策略，默认缓存下发。
    **取值范围**：
    - immediately:表示立即下发，此时expire_time无效。
    - delay:表示缓存下发，等数据上报或者设备上线之后下发。expire_time为0或空时，命令会默认缓存24小时。
  --command_name
    optional    string    body    **参数说明**：设备命令名称，在设备关联的产品模型中定义。如设备需要编解码插件来解析命令，此参数为必填项。
    **取值范围**：长度不超过128的字符串。
  --expire_time
    optional    integer    body    **参数说明**：物联网平台缓存命令的时长， 单位秒, 平台最多缓存20条消息（即最多缓存20条PENDING状态的命令） 该参数在send_strategy字段为delay时有效，默认缓存24小时，最大缓存2天。
  --service_id
    optional    string    body    **参数说明**：设备命令所属的设备服务ID，在设备关联的产品模型中定义。如设备需要编解码插件来解析命令，此参数为必填项。
    **取值范围**：长度不超过64的字符串。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateAsyncCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateAsyncCommand --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "command_name": "ON_OFF",
    "expire_time": 0,
    "paras": {
      "value": "ON"
    },
    "send_strategy": "immediately",
    "service_id": "Switch"
  },
  "path": {
    "device_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateAsyncCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
    string    设备命令状态,如果命令被缓存，返回PENDING, 如果命令下发给设备，返回SENT。
  created_time
    string    命令的创建时间，"yyyyMMdd'T'HHmmss'Z'"格式的UTC字符串。
  send_strategy
    string    下发策略， immediately表示立即下发，delay表示缓存起来，等数据上报或者设备上线之后下发。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "command_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "command_name": "ON_OFF",
  "created_time": "20151212T121212Z",
  "device_id": "c1224afb-e9f0-4916-8220-b6bab568e888",
  "expire_time": 0,
  "paras": {
    "value": "ON"
  },
  "send_strategy": "immediately",
  "service_id": "Switch",
  "status": "SENT"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
