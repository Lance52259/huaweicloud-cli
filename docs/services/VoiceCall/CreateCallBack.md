# CreateCallBack

语音回呼

- 云服务：VoiceCall（VoiceCall）
- 接口版本：v3
- 请求方式：`POST /rest/httpsessions/click2Call/v2.0`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-AKSK
    required    string    header    取值为UsernameToken Username='APP_Key的值', PasswordDigest='PasswordDigest的值', Nonce='随机数', Created='随机数生成时间'。
  --calleeNbr
    required    string    body    此字段定义终端用户在SP开发的应用中通过语音回呼业务发起呼叫时所拨打的被叫号码
  --callerNbr
    required    string    body    此字段定义用户在SP开发的应用中，通过语音回呼功能发起呼叫时所使用的主叫号码
  --displayCalleeNbr
    required    string    body    此字段定义被叫用户收到语音通话平台的呼叫时，被叫用户终端的来电显示号码。需提前在订购号码页面申请该号码。
  --displayNbr
    required    string    body    号码格式（固话）：国家码+区号+固话，与号码管理页面的“固话号码”保持一致。
  --calleeMedia
    optional    string    body    该参数用于指定被叫的媒体音播放方式
  --feeUrl
    optional    string    body    此参数请采用BASE64编码进行加密。此参数用于设置SP接收话单上报的URL。
  --lastMinToUE
    optional    string    body    当maxDuration字段设置为非0时此参数有效。此字段用于设置最后一分钟放音的播放对象。
  --lastMinVoice
    optional    string    body    当maxDuration字段设置为非0时此参数有效。此参数用于设置最后一分钟放音提示音，此值填写SP定制的放音文件名
  --maxDuration
    optional    integer    body    此字段用于设置允许单次通话进行的最长时间，通话时间从被叫接通的时刻开始计算
  --partyTypeRequiredInDisconnect
    optional    string    body    该参数用于指定语音通话平台给开发者发送disconnect的呼叫状态时，通知消息是否需要携带通话主动挂机的用户类型。
  --playPreVoice
    optional    string    body    此字段用于设置主叫（callerNbr）应答语音回呼后，呼叫被叫（calleeNbr）前，是否向主叫（callerNbr）播放提示音。
  --preVoice
    optional    string    body    当playPreVoice字段设置为true时此参数有效。此字段用于设置主叫（callerNbr）应答语音回呼后，呼叫被叫（calleeNbr）前向主叫播放的提示音，此值填写放音文件名
  --recordFlag
    optional    string    body    此字段设置语音回呼通话过程是否录音。
  --recordHintTone
    optional    string    body    此字段在recordFlag为true时才有效。此字段用于设置使用录音功能的提示音，参数传值为指定的放音文件名。
  --returnIdlePort
    optional    string    body    指示是否需要返回平台空闲呼叫端口数量。
  --statusUrl
    optional    string    body    此参数请采用BASE64编码进行加密。此字段用于设置SP接收状态上报的URL。
  --userData
    optional    string    body    此字段用于SP开发者自定义呼叫发起时，设置用户的附属信息，应用场景可以是当开发者想要对每一次呼叫的用户进行跟踪时，该参数可以携带用于标识用户的信息
  --waitVoice
    optional    string    body    此字段用于设置主叫应答语音回呼后的等待音，此值填写放音文件名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VoiceCall CreateCallBack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VoiceCall CreateCallBack --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "calleeMedia": "all",
    "calleeNbr": "+86135***0002",
    "callerNbr": "+86135***0002",
    "displayCalleeNbr": "+86135***0002",
    "displayNbr": "5435340572050112",
    "feeUrl": "https://IP:Port",
    "lastMinToUE": "toa",
    "lastMinVoice": "lastmin_voice1.wav",
    "maxDuration": 0,
    "partyTypeRequiredInDisconnect": "false",
    "playPreVoice": "false",
    "preVoice": "pre_voice1.wav",
    "recordFlag": "false",
    "recordHintTone": "recordhint_voice1.wav",
    "returnIdlePort": "true",
    "statusUrl": "https://IP:Port",
    "userData": "customerId123",
    "waitVoice": "wait_voice1.wav"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VoiceCall CreateCallBack --cli-profile=profileName --cli-jsonInput=request.json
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
  "idlePort": "",
  "resultcode": "1023006",
  "resultdesc": "Authorization not contained in the HTTP header.",
  "sessionId": ""
}
```
### 错误响应示例（HTTP 500）

```json
{
  "idlePort": "",
  "resultcode": "1010001",
  "resultdesc": "Internal system error.",
  "sessionId": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
