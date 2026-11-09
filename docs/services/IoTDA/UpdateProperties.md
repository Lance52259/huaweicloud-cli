# UpdateProperties

设备的产品模型中定义了物联网平台可向设备下发的属性，应用服务器可调用此接口向指定设备下发属性。平台负责将属性以同步方式发送给设备，并将设备执行属性结果同步返回。
注意：此接口适用于MQTT设备，暂不支持NB-IoT设备。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/devices/{{device_id}}/properties`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --services
    optional    object    body    **参数说明**：设备执行的属性，Json格式，里面是一个个健值对，如果serviceId不为空，每个健都是profile中属性的参数名（paraName）;如果serviceId为空则由用户自定义属性格式。设属性令示例：[{"service_id": "Temperature","properties": {"value": 57}},{"service_id": "Battery","properties": {"level": 80}}]，具体格式需要应用和设备约定。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA UpdateProperties --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateProperties --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "services": [
      {
        "properties": {
          "value": 57
        },
        "service_id": "Temperature"
      },
      {
        "properties": {
          "level": 80
        },
        "service_id": "Battery"
      }
    ]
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
hcloud IoTDA UpdateProperties --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    设备属性更新ID，用于唯一标识一条属性更新，在下发更新属性时由物联网平台分配获得。
  response
    object    设备上报的属性执行结果。Json格式，具体格式需要应用和设备约定。
  error_code
    string    属性更新异常错误码。
  error_msg
    string    属性更新异常错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "b1224afb-e9f0-4916-8220-b6bab568e888",
  "response": {
    "result_code": 0,
    "result_desc": "success"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
