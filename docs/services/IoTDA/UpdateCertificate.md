# UpdateCertificate

应用服务器可调用此接口在物联网平台上更新CA证书。仅标准版实例、企业版实例支持该接口调用，基础版不支持。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`PUT /v5/iot/{{project_id}}/certificates/{{certificate_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    Sp用户Token。通过调用IoBPS服务获取SP用户Token
  --certificate_id
    required    string    path    CA证书ID，在上传CA证书时由平台分配的唯一标识。
  --ocsp_enable
    optional    boolean    body    是否开启该CA证书下的设备证书OCSP校验，当为true且设备证书信息中包含OCSP url时则平台会校验证书的状态，当证书状态为revoked时平台会拒绝设备连接，true：开启，false：关闭。
  --ocsp_server_ca_id
    optional    string    body    ocsp服务器端CA证书id，当ocsp服务器为https协议时需要配置，否则认证失败。
  --ocsp_ssl_enable
    optional    boolean    body    访问ocsp服务器是否开启SSL，开启后必须配置服务器CA证书校验。
  --provision_enable
    optional    boolean    body    是否开启自注册能力，当为true时该功能必须配合预调配功能使用，true：是，false：否。
  --template_id
    optional    string    body    预调配模板ID，该CA证书绑定的预调配模板id，当该字段传null时表示解除绑定关系。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA UpdateCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA UpdateCertificate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ocsp_enable": true,
    "ocsp_server_ca_id": "b8bcc4e2f8594d2ba59c7fc28ef8d547",
    "ocsp_ssl_enable": true,
    "provision_enable": true,
    "template_id": "61c970ce2d63eb6ee655dbf0"
  },
  "path": {
    "certificate_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA UpdateCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificate_id
    string    CA证书ID，在上传CA证书时由平台分配的唯一标识。
  cn_name
    string    CA证书CN名称。
  owner
    string    CA证书所有者。
  status
    boolean    CA证书验证状态。true代表证书已通过验证，可进行设备证书认证接入。false代表证书未通过验证。
  verify_code
    string    CA证书验证码。
  provision_enable
    boolean    是否开启自注册能力，当为true时该功能必须配合自注册模板使用，true：是，false：否。
  template_id
    string    绑定的自注册模板ID。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate_id": "string",
  "cn_name": "string",
  "create_date": "20191212T121212Z",
  "effective_date": "20191212T121212Z",
  "expiry_date": "20221212T121212Z",
  "owner": "string",
  "provision_enable": true,
  "status": true,
  "template_id": "61c970ce2d63eb6ee655dbf0",
  "verify_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
