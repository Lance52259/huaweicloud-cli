# SendSmsVerificationCode

企业主账号在自建平台发送短信验证码。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/enterprises/multi-accounts/sm-verification-code`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --mobile_phone
    required    string    body    接受短信验证码的手机号码。
  --sm_template_args.[N].key
    required    string    body    模板参数名。 目前仅支持sub_customer_name：表明企业主创建企业子的名字
  --sm_template_args.[N].value
    required    string    body    模板参数值。 key对应的取值。
  --language
    optional    string    body    发送的短信的语言。 zh-cn: 中文en-us: 英语 默认为偏好设置的默认语言。
  --timeout
    optional    integer    body    超时时间，默认值为10分钟。 单位：分钟
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS SendSmsVerificationCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS SendSmsVerificationCode --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "language": "value",
    "mobile_phone": "value",
    "sm_template_args": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "timeout": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS SendSmsVerificationCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
