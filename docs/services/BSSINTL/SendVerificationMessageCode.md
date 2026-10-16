# SendVerificationMessageCode

功能描述：客户注册时，如果填写了邮箱，可以向对应的邮箱发送注册验证码，校验信息的正确性。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/bases/verificationcode/send`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud BSSINTL SendVerificationMessageCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL SendVerificationMessageCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "email": "value",
    "lang": "value",
    "receiver_type": 1,
    "timeout": 1
  }
}
```

```bash
hcloud BSSINTL SendVerificationMessageCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
