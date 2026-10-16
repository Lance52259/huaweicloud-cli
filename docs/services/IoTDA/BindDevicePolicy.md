# BindDevicePolicy

应用服务器可调用此接口在物联网平台上为批量设备绑定目标策略，目前支持绑定目标类型为：设备、产品，当目标类型为产品时，该产品下所有设备都会生效。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/device-policies/{{policy_id}}/bind`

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
  --target_ids.[N]
    required    array<string>    body    策略绑定的目标ID列表
  --target_type
    required    string    body    **参数说明**：策略绑定的目标类型。
    **取值范围**：device|product|app，device表示设备，product表示产品，app表示整个资源空间。
```

## 请求示例

1. 执行 `hcloud IoTDA BindDevicePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA BindDevicePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "target_ids": [
      {}
    ],
    "target_type": "value"
  },
  "path": {
    "policy_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA BindDevicePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_id
    string    策略ID。
  target_type
    string    **参数说明**：策略的目标类型。
    **取值范围**：device|product|app，device表示设备，product表示产品，app表示整个资源空间。
  success_targets.[N]
    array<string>    成功的目标id列表。
  failure_targets.[N].target_id
    string    失败的目标id。
  failure_targets.[N].error_code
    string    错误码。
  failure_targets.[N].error_msg
    string    错误详情。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure_targets": [
    {
      "error_code": "IOTDA.015204",
      "error_msg": "Operation not allowed. The number of policies bound to the target reaches the upper limit (5).",
      "target_id": "64a7ba7ef9cb063d27e16b97_123458"
    }
  ],
  "policy_id": "5c90fa7d3c4e4405e8525079",
  "success_targets": [
    "64a7ba7ef9cb063d27e16b97_123456",
    "64a7ba7ef9cb063d27e16b97_123457"
  ],
  "target_type": "device"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
