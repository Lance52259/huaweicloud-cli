# ListProperties

设备的产品模型中定义了物联网平台可向设备下发的属性，应用服务器可调用此接口向设备发送指令用以查询设备的实时属性, 并由设备将属性查询的结果同步返回给应用服务器。
注意：此接口适用于MQTT设备，暂不支持NB-IoT设备。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/devices/{{device_id}}/properties`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0121.html)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0121.html)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --Stage-Auth-Token
    optional    string    header    Stage用户的Token, 仅提供给IoStage服务使用
  --device_id
    required    string    path    **参数说明**：下发属性的设备ID，用于唯一标识一个设备，在注册设备时由物联网平台分配获得。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --service_id
    required    string    query    **参数说明**：设备的服务ID，在设备关联的产品模型中定义。
```

## 请求示例

1. 执行 `hcloud IoTDA ListProperties --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListProperties --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "device_id": "value",
    "project_id": "value"
  },
  "query": {
    "service_id": "value"
  }
}
```

```bash
hcloud IoTDA ListProperties --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    设备属性查询ID，用于唯一标识一条属性查询，在下发查询属性时由物联网平台分配获得。
  response
    object    设备上报的属性执行结果。Json格式，具体格式需要应用和设备约定。
  error_code
    string    属性查询异常错误码。
  error_msg
    string    属性查询异常错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "response": {
    "services": {
      "eventTime": "20190606T121212Z",
      "properties": {
        "PhV_phsA": "1",
        "PhV_phsB": "2"
      },
      "serviceId": "Temperature"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
