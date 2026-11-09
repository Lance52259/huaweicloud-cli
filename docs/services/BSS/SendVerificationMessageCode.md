# SendVerificationMessageCode

客户注册时，如果填写了手机号，可以向对应的手机发送注册验证码，校验信息的正确性。使用个人银行卡方式进行实名认证时，通过该接口向指定的手机发送验证码。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/bases/verificationcode/send`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --mobile_phone
    required    string    body    指定发送验证码的手机号。 目前系统只支持中国手机号。 示例：13XXXXXXXXX
  --receiver_type
    required    integer    body    发送验证码的类型： 1：发送短信验证码
  --customer_id
    optional    string    body    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。 当scene=18时此参数必填；除此之外此参数非必填，不携带或携带值为null时均不做处理。
  --lang
    optional    string    body    根据该参数的取值选择发送短信验证码的语言。此参数默认值为“zh-cn：中文”。 zh-cn：中文en-us：英文
  --scene
    optional    integer    body    验证码使用的场景，目前支持如下场景： 29：注册场景18：个人银行卡实名认证场景 此参数不携带或携带值为null时，默认值为“29：注册场景”。
  --timeout
    optional    integer    body    验证码超时时间。此参数不携带或携带值为null时，采用系统默认超时时间10分钟。此参数值超过60时，取值固定为5分钟。单位：分钟
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS SendVerificationMessageCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS SendVerificationMessageCode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "customer_id": "a0d736359ada40aab6502d1a828c1809",
    "lang": "zh-cn",
    "mobile_phone": "13XXXXXXXXX",
    "receiver_type": 1,
    "scene": 18,
    "timeout": 5
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS SendVerificationMessageCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
