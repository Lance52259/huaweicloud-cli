# SendVeriCodeForChangePwd

该接口提供发送验证码，服务器收到请求，发送验证码到邮箱或者短信并返回结果。用户在前台界面通过滑块验证后，再进行发送验证码操作。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/acs/verifycode/send`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user
    required    string    body    用户身份信息（手机号码或邮箱帐号或用户真实帐号）。
    > 必须和发送滑块验证码时带的用户身份信息相同。
  --sendMethod
    optional    string    body    验证码发送方式。
    user类型是用户真实帐号时必选；如果没有选择的话，优先短信方式。
    * sms：短信方式
    * email：邮件方式
  --token
    optional    string    body    访问Token字符串。通过[[校验滑块验证码](https://support.huaweicloud.com/api-meeting/meeting_21_0101.html)](tag:hws)[[校验滑块验证码](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0101.html)](tag:hk) 接口获取。
```

## 请求示例

```bash
hcloud Meeting SendVeriCodeForChangePwd --cli-profile=profileName --user=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  expire
    integer    过期时间，单位：秒。
  bindPhone
    string    如果通过手机发送验证码，则该字段携带该用户绑定的手机号（手机号经过处理，屏蔽中间几位，如+8618****12345）。
  bindEmail
    string    如果通过邮箱发送验证码，则该字段携带用户绑定的邮箱帐号（邮箱帐号经过处理，屏蔽中间几位，如tes****ount@huawei.com）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bindEmail": null,
  "bindPhone": "+8618157****1327",
  "expire": 180
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
