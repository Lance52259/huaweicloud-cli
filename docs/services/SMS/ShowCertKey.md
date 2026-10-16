# ShowCertKey

当迁移采用块级迁移的方式时，安装在源端服务器上的迁移Agent通过SSLSocket同目的端服务器通信，该接口用于下载迁移传输过程所需要的证书和私钥(PEM格式)。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/tasks/{{task_id}}/certkey`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    迁移任务ID
  --enable_ca_cert
    optional    boolean    query    是否生成ca证书
```

## 请求示例

```bash
hcloud SMS ShowCertKey --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cert
    string    源端证书
  private_key
    string    源端私钥
  ca
    string    ca证书
  target_mgmt_cert
    string    目的端管理层证书
  target_mgmt_private_key
    string    目的端管理层私钥
  target_data_cert
    string    目的端数据层证书
  target_data_private_key
    string    目的端数据层私钥
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ca": "-----BEGIN CERTIFICATE-----\n********************************\n-----END CERTIFICATE-----\n",
  "cert": "-----BEGIN CERTIFICATE-----\n********************************\n-----END CERTIFICATE-----\n",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----\n********************************\n-----END RSA PRIVATE KEY-----\n",
  "target_data_cert": "-----BEGIN CERTIFICATE-----\n********************************\n-----END CERTIFICATE-----\n",
  "target_data_private_key": "-----BEGIN RSA PRIVATE KEY-----\n********************************\n-----END RSA PRIVATE KEY-----\n",
  "target_mgmt_cert": "-----BEGIN CERTIFICATE-----\n********************************\n-----END CERTIFICATE-----\n",
  "target_mgmt_private_key": "-----BEGIN RSA PRIVATE KEY-----\n********************************\n-----END RSA PRIVATE KEY-----\n"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
