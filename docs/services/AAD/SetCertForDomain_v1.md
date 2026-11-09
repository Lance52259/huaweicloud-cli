# SetCertForDomain

上传/修改域名对应证书

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/aad/external/domains/certificate`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cert_name
    required    string    body    证书名称
  --domain_id
    required    string    body    域名id
  --op_type
    required    integer    body    操作类型。0 - 上传， 1 - 更换
  --cert_file
    optional    string    body    证书文件。上传新证书(op_type为0)时必填，更换为已有证书(op_type为1)时置空
  --cert_key_file
    optional    string    body    私钥文件。上传新证书(op_type为0)时必填，更换为已有证书(op_type为1)时置空
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AAD SetCertForDomain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD SetCertForDomain/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cert_file": "-----BEGIN CERTIFICATE----- xxxx -----END CERTIFICATE-----",
    "cert_key_file": "-----BEGIN RSA PRIVATE KEY----- xxxx -----END RSA PRIVATE KEY-----",
    "cert_name": "cert",
    "domain_id": "81c8xxxxxxxxxxxxxxxx11c9",
    "op_type": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD SetCertForDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
