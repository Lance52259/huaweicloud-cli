# CreateDevicePolicy

应用服务器可调用此接口在物联网平台创建一个策略，该策略需要绑定到设备和产品下才能生效。
- 一个实例最多能创建50个设备策略。
- 仅**标准版实例、企业版实例**支持该接口调用，基础版不支持。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/device-policies`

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
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --policy_name
    required    string    body    **参数说明**：策略名称。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --statement.[N].actions.[N]
    required    array<string>    body    用于指定策略允许或拒绝的操作。格式为：服务名:资源:操作。当前支持的操作类型如下：
    - iotda:devices:publish：设备使用MQTT协议发布消息。
    - iotda:devices:subscribe：设备使用MQTT协议订阅消息。
  --statement.[N].effect
    required    string    body    指定是允许还是拒绝该操作。既有允许（ALLOW）又有拒绝（DENY）的授权语句时，遵循拒绝（DENY）优先的原则。
    - ALLOW：允许。
    - DENY：拒绝。
  --statement.[N].resources.[N]
    required    array<string>    body    用于指定允许或拒绝对其执行操作的资源。格式为：资源类型:资源名称。如设备订阅的资源为：topic:/v1/${devices.deviceId}/test/hello。
    
    **取值范围**：资源列表长度最小为1，最大为10，列表中的资源取值范围：仅支持字母，数字，以及/{}$=+#?*:._-组合。
  --app_id
    optional    string    body    **参数说明**：资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的设备归属到哪个资源空间下，否则创建的设备将会归属到[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateDevicePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateDevicePolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "policy_name": "myPolicy",
    "statement": [
      {
        "actions": [
          {}
        ],
        "effect": "ALLOW",
        "resources": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateDevicePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  app_id
    string    **参数说明**：资源空间ID。
  policy_id
    string    策略ID。
  policy_name
    string    策略名称。
  statement.[N].effect
    string    指定是允许还是拒绝该操作。既有允许（ALLOW）又有拒绝（DENY）的授权语句时，遵循拒绝（DENY）优先的原则。
    - ALLOW：允许。
    - DENY：拒绝。
  statement.[N].actions.[N]
    array<string>    用于指定策略允许或拒绝的操作。格式为：服务名:资源:操作。当前支持的操作类型如下：
    - iotda:devices:publish：设备使用MQTT协议发布消息。
    - iotda:devices:subscribe：设备使用MQTT协议订阅消息。
  statement.[N].resources.[N]
    array<string>    用于指定允许或拒绝对其执行操作的资源。格式为：资源类型:资源名称。如设备订阅的资源为：topic:/v1/${devices.deviceId}/test/hello。
    
    **取值范围**：资源列表长度最小为1，最大为10，列表中的资源取值范围：仅支持字母，数字，以及/{}$=+#?*:._-组合。
  create_time
    string    在物联网平台创建策略的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  update_time
    string    在物联网平台更新策略的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "create_time": "20230810T070547Z",
  "policy_id": "5c90fa7d3c4e4405e8525079",
  "policy_name": "testPolicy",
  "statement": [
    {
      "actions": [
        "iotda:devices:publish",
        "iotda:devices:subscribe"
      ],
      "effect": "ALLOW",
      "resources": [
        "topic:/v1/${devices.deviceId}/test/hello",
        "topic:/v1/${devices.productId}/test/hello"
      ]
    }
  ],
  "update_time": "20230810T070547Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
