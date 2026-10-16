# SendVerificationMessageCode

客户注册时，如果填写了手机号，可以向对应的手机发送注册验证码，校验信息的正确性。使用个人银行卡方式进行实名认证时，通过该接口向指定的手机发送验证码。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/bases/verificationcode/send`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud BSS SendVerificationMessageCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS SendVerificationMessageCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "customer_id": "value",
    "lang": "value",
    "mobile_phone": "value",
    "receiver_type": 1,
    "scene": 1,
    "timeout": 1
  }
}
```

```bash
hcloud BSS SendVerificationMessageCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
