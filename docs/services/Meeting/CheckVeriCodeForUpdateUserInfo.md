# CheckVeriCodeForUpdateUserInfo

企业用户通过该接口校验手机和邮箱对应的验证码，一分钟内记录尝试次数不得超过5次。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/member/verification-code/verify`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --contact
    required    string    body    后台自动识别是手机号还是邮箱。
    如果为手机号，必须加上国家码，例如中国大陆手机为“+86xxxxxxxxxxx”，当填写手机号时 “country”参数必填。
  --country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --verificationCode
    optional    string    body    验证码，在校验的场景时需要携带。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting CheckVeriCodeForUpdateUserInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CheckVeriCodeForUpdateUserInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "contact": "+86123456789",
    "country": "chinaPR",
    "verificationCode": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting CheckVeriCodeForUpdateUserInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.201040012",
  "error_msg": "验证码校验失败次数超过上限，您的帐号已被锁定，请稍后重试",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
