# SendVerificationMessageCode

功能描述：客户注册时，如果填写了邮箱，可以向对应的邮箱发送注册验证码，校验信息的正确性。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/bases/verificationcode/send`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --email
    required    string    body    指定发送验证码的邮箱地址。
  --receiver_type
    required    integer    body    发送验证码的类型： 2：发送邮件验证码
  --lang
    optional    string    body    根据该参数的取值选择发送邮件验证码的语言。 zh-cn：中文en-us：英文
  --timeout
    optional    integer    body    验证码超时时间。此参数不携带或携带值为null时，采用系统默认超时时间10分钟。此参数值超过60时，取值固定为5分钟。单位：分钟
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSSINTL SendVerificationMessageCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL SendVerificationMessageCode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "email": "email@website.com",
    "lang": "zh-cn",
    "receiver_type": 1,
    "timeout": 5
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSSINTL SendVerificationMessageCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
