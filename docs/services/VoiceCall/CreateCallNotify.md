# CreateCallNotify

语音通知

- 云服务：VoiceCall（VoiceCall）
- 接口版本：v3
- 请求方式：`POST /rest/httpsessions/callnotify/v2.0`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-AKSK
    required    string    header    取值为UsernameToken Username='APP_Key的值', PasswordDigest='PasswordDigest的值', Nonce='随机数', Created='随机数生成时间'。
  --calleeNbr
    required    string    body    被叫号码
  --displayNbr
    required    string    body    固话号码，被叫终端上显示的主叫号码，需要提前在订购号码页面申请该号码
  --feeUrl
    optional    string    body    此参数请采用BASE64编码进行加密。此参数用于设置SP接收话单上报的URL。
  --playInfoList.[N].collectContentTriggerReplaying
    optional    string    body    当replayAfterCollection字段设置为true时此参数有效。
  --playInfoList.[N].collectInd
    optional    integer    body    是否进行收号。若进行收号，请在语音通知内容播放完毕后的5秒之内进行按键操作，系统会将用户输入的号码通过语音通知呼叫状态通知API发送给SP
  --playInfoList.[N].notifyVoice
    optional    string    body    通知语音的放音文件名。需要先通过放音文件管理页面上传放音文件并通过审核才能使用。
  --playInfoList.[N].replayAfterCollection
    optional    string    body    当collectInd字段设置为非0时此参数有效。true：播放,false：不播放
  --playInfoList.[N].templateId
    optional    string    body    通知语音的放音文件名。需要先通过放音文件管理页面上传放音文件并通过审核才能使用。
  --playInfoList.[N].templateParas.[N]
    optional    array<string>    body    语音通知模板的变量值列表，用于依次填充templateId参数指定的模板内容中的变量
  --returnIdlePort
    optional    string    body    指示是否需要返回平台的空闲端口数量。true：需要返回,false：不需要返回
  --statusUrl
    optional    string    body    此参数请采用BASE64编码进行加密。此字段用于设置SP接收状态上报的URL。
  --userData
    optional    string    body    用户附属信息，此标识由第三方服务器定义，会在后续的通知消息中携带此信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VoiceCall CreateCallNotify --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VoiceCall CreateCallNotify --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "calleeNbr": "134****0112",
    "displayNbr": "5435340572050112",
    "feeUrl": "https://IP:Port或域名",
    "playInfoList": [
      {
        "collectContentTriggerReplaying": "1",
        "collectInd": 1,
        "notifyVoice": "notifyvoice.wav",
        "replayAfterCollection": false,
        "templateId": "5435340572050112",
        "templateParas": [
          {}
        ]
      }
    ],
    "returnIdlePort": "false",
    "statusUrl": "https://IP:Port或域名",
    "userData": "****"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VoiceCall CreateCallNotify --cli-profile=profileName --cli-jsonInput=request.json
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
