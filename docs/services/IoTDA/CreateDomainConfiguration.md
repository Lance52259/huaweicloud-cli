# CreateDomainConfiguration

应用服务器可调用此接口在物联网平台上添加域配置，域配置配额上限为：1个。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/domain-configurations`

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
  --access_protocol
    required    string    body    **参数说明**：接入协议，当前仅支持Device-MQTTS：设备接入MQTTS场景
  --domain_name
    required    string    body    **参数说明**：自定义域名
  --server_certificate_id
    required    string    body    **参数说明**：自定义服务端证书ID
  --server_certificate_config.ocsp_server_ca_id
    optional    string    body    ocsp服务器端CA证书id，仅当ocsp服务器为https协议时支持配置。
  --server_certificate_config.ocsp_ssl_enable
    optional    boolean    body    访问ocsp服务器是否开启SSL
  --server_certificate_config.ocsp_stapling_enable
    optional    boolean    body    是否开启服务端OCSP装订
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateDomainConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateDomainConfiguration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_protocol": "Device-MQTTS",
    "domain_name": "iotda-device.cn-north-4.myhuaweicloud.com",
    "server_certificate_config": {
      "ocsp_server_ca_id": "5c90fa7d3c4e4405e8525079",
      "ocsp_ssl_enable": true,
      "ocsp_stapling_enable": true
    },
    "server_certificate_id": "5c90fa7d3c4e4405e8525079"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateDomainConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  configuration_id
    string    域配置唯一标识ID
  domain_name
    string    **参数说明**：自定义域名
  access_protocol
    string    **参数说明**：应用协议场景，当前仅支持Device-MQTTS：设备接入MQTTS场景
  server_certificate_id
    string    **参数说明**：自定义服务端证书ID
  server_certificate_config.ocsp_stapling_enable
    boolean    是否开启服务端OCSP装订
  server_certificate_config.ocsp_server_ca_id
    string    ocsp服务器端CA证书id，仅当ocsp服务器为https协议时支持配置。
  server_certificate_config.ocsp_ssl_enable
    boolean    访问ocsp服务器是否开启SSL
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_protocol": "Device-MQTTS",
  "configuration_id": "5c90fa7d3c4e4405e8525079",
  "domain_name": "iotda-device.cn-north-4.myhuaweicloud.com",
  "server_certificate_config": {
    "ocsp_server_ca_id": "5c90fa7d3c4e4405e8525079",
    "ocsp_ssl_enable": true,
    "ocsp_stapling_enable": false
  },
  "server_certificate_id": "5c90fa7d3c4e4405e8525079"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
