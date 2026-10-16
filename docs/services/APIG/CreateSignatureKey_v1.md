# CreateSignatureKey

为了保护API的安全性，建议租户为API的访问提供一套保护机制，即租户开放的API，需要对请求来源进行认证，不符合认证的请求直接拒绝访问。 其中，签名密钥就是API安全保护机制的一种。 租户创建一个签名密钥，并将签名密钥与API进行绑定，则API网关在请求这个API时，就会使用绑定的签名密钥对请求参数进行数据加密，生成签名。当租户的后端服务收到请求时，可以校验这个签名，如果签名校验不通过，则该请求不是API网关发出的请求，租户可以拒绝这个请求，从而保证API的安全性，避免API被未知来源的请求攻击。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/signs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    签名密钥的名称。支持汉字，英文，数字，下划线，且只能以英文和汉字开头，3 ~ 64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --sign_key
    required    string    body    签名密钥的key。支持英文，数字，下划线，中划线，且只能以英文字母开头，8 ~ 32字符。未填写时后台自动生成。
  --sign_secret
    required    string    body    签名密钥的密钥。支持英文，数字，下划线，中划线，!，@，#，$，%，且只能以英文字母开头，16 ~ 64字符。未填写时后台自动生成。
```

## 请求示例

```bash
hcloud APIG CreateSignatureKey/v1 --cli-profile=profileName --name=value --sign_key=value --sign_secret=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  sign_secret
    string    签名密钥的密钥
  update_time
    string    更新时间
  create_time
    string    创建时间
  name
    string    签名密钥的名称
  id
    string    签名密钥的编号
  sign_key
    string    签名密钥的key
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "create_time": "2018-02-06T12:17:36.039953112Z",
  "id": "3a793b65a9034bdfae08924f149bfb4a",
  "name": "signature01",
  "sign_key": "abcd_123456789123456",
  "sign_secret": "sig******ret",
  "update_time": "2018-02-06T12:17:36.039954198Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
