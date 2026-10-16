# UpdateDeviceCertificate

应用服务器可调用此接口在物联网平台更新一个设备证书状态。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/device-certificates/{{certificate_id}}`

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
  --certificate_id
    required    string    path    **参数说明**：设备证书ID，用于唯一标识一个设备证书。在注册设备证书时由物联网平台分配获得。
  --status
    required    string    body    **参数说明**：设备证书状态，默认状态为激活
    - ACTIVE：激活状态。
    - INACTIVE：停用状态。
```

## 请求示例

1. 执行 `hcloud IoTDA UpdateDeviceCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateDeviceCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "status": "value"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA UpdateDeviceCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate_id
    string    **参数说明**：设备证书ID。用来唯一标识一个设备证书
  common_name
    string    **参数说明**：设备证书通用名称。
  expiry_date
    string    **参数说明**：设备证书过期时间。
  fingerprint
    string    **参数说明**：设备证书SHA256指纹。
  status
    string    **参数说明**：设备证书状态，默认状态为激活
    - ACTIVE：激活状态。
    - INACTIVE：停用状态。
  certificate_pem
    string    **参数说明**：设备证书PEM格式内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_id": "75a0c144-7c3c-4dac-9fd6-8c63dd9e969d",
  "certificate_pem": "-----BEGIN CERTIFICATE-----****-----END CERTIFICATE-----",
  "common_name": "iot_device",
  "expiry_date": "20230810T070547Z",
  "fingerprint": "4838A6CCBC582DC22647005FBDFB2B110632DDDA5FCFB55B3307C122EFC2D1BA",
  "status": "ACTIVE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
