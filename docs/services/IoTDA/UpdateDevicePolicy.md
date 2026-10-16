# UpdateDevicePolicy

应用服务器可调用此接口在物联网平台更新策略。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/device-policies/{{policy_id}}`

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
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --policy_id
    required    string    path    策略ID
  --policy_name
    optional    string    body    **参数说明**：策略名称。
    **取值范围**：长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --statement.[N].actions.[N]
    optional    array<string>    body    用于指定策略允许或拒绝的操作。格式为：服务名:资源:操作。当前支持的操作类型如下：
    - iotda:devices:publish：设备使用MQTT协议发布消息。
    - iotda:devices:subscribe：设备使用MQTT协议订阅消息。
  --statement.[N].effect
    optional    string    body    指定是允许还是拒绝该操作。既有允许（ALLOW）又有拒绝（DENY）的授权语句时，遵循拒绝（DENY）优先的原则。
    - ALLOW：允许。
    - DENY：拒绝。
  --statement.[N].resources.[N]
    optional    array<string>    body    用于指定允许或拒绝对其执行操作的资源。格式为：资源类型:资源名称。如设备订阅的资源为：topic:/v1/${devices.deviceId}/test/hello。
    
    **取值范围**：资源列表长度最小为1，最大为10，列表中的资源取值范围：仅支持字母，数字，以及/{}$=+#?*:._-组合。
```

## 请求示例

1. 执行 `hcloud IoTDA UpdateDevicePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateDevicePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy_name": "value",
    "statement": [
      {
        "actions": [
          {}
        ],
        "effect": "value",
        "resources": [
          {}
        ]
      }
    ]
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA UpdateDevicePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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
