# ShowCertificate

应用服务器可调用此接口在物联网平台查询CA证书

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/certificates/{{certificate_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --Stage-Auth-Token
    optional    string    header    Stage用户的Token, 仅提供给IoStage服务使用
  --certificate_id
    required    string    path    设备CA证书ID，在上传设备CA证书时由平台分配的唯一标识。
```

## 请求示例

1. 执行 `hcloud IoTDA ShowCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ShowCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA ShowCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate_id
    string    CA证书ID，在上传CA证书时由平台分配的唯一标识。
  name
    string    证书名。
  cn_name
    string    CA证书CN名称。
  owner
    string    CA证书所有者。
  status
    boolean    CA证书验证状态。true代表证书已通过验证，可进行设备证书认证接入。false代表证书未通过验证。
  verify_code
    string    CA证书验证码。
  provision_enable
    boolean    是否开启自注册能力，当为true时该功能必须配合预调配功能使用，true：是，false：否。
  template_id
    string    绑定的预调配模板ID。
  ocsp_enable
    boolean    是否开启该CA证书下的设备证书OCSP校验，当为true且设备证书信息中包含OCSP url时则平台会校验证书的状态，当证书状态为revoked时平台会拒绝设备连接，true：开启，false：关闭。
  ocsp_server_ca_id
    string    ocsp服务器端CA证书id，仅当ocsp服务器开启SSL时配置，平台使用该CA证书认证ocsp服务器。
  ocsp_ssl_enable
    boolean    ocsp服务器是否开启SSL加密，开启后必须配置OCSP服务器CA证书。
  create_date
    string    创建证书日期。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  effective_date
    string    CA证书生效日期。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  expiry_date
    string    CA证书失效日期。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
  content
    string    CA证书内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_id": "6d6d84ad4aad40e7a880848cfd229037",
  "cn_name": "localhost",
  "content": "-----BEGIN CERTIFICATE-----\nMIID8zCCAtugAwIBAgIJAPV0e5iC5R5iMA0GCSqGSIb3DQEBCwUAMIGPMQswCQYD\nVQQGEwJDSDERMA8GA1UECAwIU2hlbnpoZW4xETAPBgNVBAcMCFNoZW56aGVuMRMw\nEQYDVQQKDApIdWF3ZWlUZXN0MQwwCgYDVQQLDANJb1QxEzARBgNVBAMMClN0ZXZl\nbnplbmcxIjAgBgkqhkiG9w0BCQEWE3N0ZXZlbnplbmdAdGVzdC5jb20wHhcNMjAx\nMDIyMDM1ODIwWhcNMjMwODEyMDM1ODIwWjCBjzELMAkGA1UEBhMCQ0gxETAPBgNV\nBAgMCFNoZW56aGVuMREwDwYDVQQHDAhTaGVuemhlbjETMBEGA1UECgwKSHVhd2Vp\nVGVzdDEMMAoGA1UECwwDSW9UMRMwEQYDVQQDDApTdGV2ZW56ZW5nMSIwIAYJKoZI\nhvcNAQkBFhNzdGV2ZW56ZW5nQHRlc3QuY29tMIIBIjANBgkqhkiG9w0BAQEFAAOC\nAQ8AMIIBCgKCAQEAsatA78nO8L5eRZCnEryBe/ZMhxj/DFTuR6py1h7fTctQl3Bb\nB0AM2v5bd4wTAjtRqyA77F4+VswtuTJNNXJsO4RhRqHifx0rizFQZWkWIIMxs2eF\nCuNMovwehTn963bjcbMhKnhVjlXZzs5TtLaT8kovTofyNlxj7kwN1kD8YSc7cSpT\n2RwDHoiN5Yilalnm01eL2QHZxKySa2YlI1dUXe02KS3+6itSpOGM6p+4phf4Jlwb\n7TgY+ZjuM9qf20p4O5LyUnVjTCnb74tjGZeqIqJdYVIkW4al3IVHIzpxgVQq216g\nXT8srSiT2ewxrH4/mrf6AC8lVGjPuwTvx9GIGwIDAQABo1AwTjAdBgNVHQ4EFgQU\niTcay1Vw7AZMEKAooPaXqxRB2CUwHwYDVR0jBBgwFoAUiTcay1Vw7AZMEKAooPaX\nqxRB2CUwDAYDVR0TBAUwAwEB/zANBgkqhkiG9w0BAQsFAAOCAQEAHJFYdpRcDcSQ\n2AICoHDJW/xjOVmnHDxLmcN9Lx5CPUuFbzaIMm4ciW6NnfEKZKPvBn+ec8g+kp+J\np3a1f+uxpGlv0z/ykBezIGIF9yR3ajRM+pu3MqyCcpHajGJ6XkdWJOg5r+2gtF55\n9bhvImXhEYpWPm/GQHRTCHznxPYym6JGXOe4b+SwHx6t0dTwJpSzpKPwd8UAkuT3\nEu0slmvB16djfDUS3gcSc3e3EVEh7Fu8zQjxQWkQWDSVKTPCP0GOFIB5MOFSIt9V\n1sor7Q+c1+Ik7nyK3OEUFU85pEwbNsNu6IVuBNGP4ox2YjsyTQvZ+d5BancErQVg\nQIaGBzOr6w==\n-----END CERTIFICATE-----",
  "create_date": "20191212T121212Z",
  "effective_date": "20191212T121212Z",
  "expiry_date": "20221212T121212Z",
  "name": "test",
  "ocsp_enable": "false,",
  "ocsp_server_ca_id": "60fa667369d4840337930aec",
  "ocsp_ssl_enable": true,
  "owner": "CN=Huawei Cloud Core Network Product CA, O=Huawei, C=CN",
  "provision_enable": true,
  "state": true,
  "template_id": "61c970ce2d63eb6ee655dbf0",
  "verify_code": "bf0fcbfe-0026-4fdc-984d-53a1649bfaa8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
