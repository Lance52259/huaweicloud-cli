# CreateCallVerify

语音验证码

- 云服务：VoiceCall（VoiceCall）
- 接口版本：v3
- 请求方式：`POST /rest/httpsessions/callVerify/v1.0`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-AKSK
    required    string    header    取值为UsernameToken Username='APP_Key的值', PasswordDigest='PasswordDigest的值', Nonce='随机数', Created='随机数生成时间'。
  --calleeNbr
    required    string    body    被叫号码。
  --displayNbr
    required    string    body    固话号码，被叫终端上显示的主叫号码，需要提前在订购号码页面申请该号码。
  --languageType
    required    integer    body    验证码播放的语言类型。
  --preTone
    required    string    body    播放语音验证码之前需要播放的放音文件名，放音文件需要提前通过放音文件管理页面上传并审核通过才能使用。
  --verifyCode
    required    string    body    验证码：只支持0～9的数字，最大8位
  --feeUrl
    optional    string    body    此参数请采用BASE64编码进行加密。此参数用于设置SP接收话单上报的URL。
  --posTone
    optional    string    body    播放语音验证码之后需要播放的放音文件名。
  --returnIdlePort
    optional    string    body    指示是否需要返回空闲端口数量。true：需要返回,false：不需要返回。
  --statusUrl
    optional    string    body    此参数请采用BASE64编码进行加密。此字段用于设置SP接收状态上报的URL。
  --times
    optional    integer    body    播放次数：0～9。0表示无限循环
  --userData
    optional    string    body    用户附属信息，此标识由第三方服务器定义，会在后续的通知消息中携带此信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VoiceCall CreateCallVerify --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VoiceCall CreateCallVerify --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "calleeNbr": "+86134****2222",
    "displayNbr": "+8675528****01",
    "feeUrl": "https://IP:Port或域名",
    "languageType": 2,
    "posTone": "postone.wav",
    "preTone": "pretone.wav",
    "returnIdlePort": "false",
    "statusUrl": "https://IP:Port或域名",
    "times": 1,
    "userData": "******",
    "verifyCode": "12345678"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VoiceCall CreateCallVerify --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resultcode
    string    请求返回的结果码
  resultdesc
    string    请求返回的结果描述
  sessionId
    string    请求返回的会话sessionId，用于标记一路会话。如果请求失败，则sessionId为空表示会话建立失败
  idlePort
    integer    请求参数中returnIdlePort为true时响应消息携带该参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "idlePort": "",
  "resultcode": "0",
  "resultdesc": "Success",
  "sessionId": "1202_566_0_20161228102743@callenabler.home1.com"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "resultcode": "1023006",
  "resultdesc": "Authorization not contained in the HTTP header."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "resultcode": "1010001",
  "resultdesc": "Internal system error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
