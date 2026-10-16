# ShowVoiceRecord

获取录音文件URL

- 云服务：VoiceCall（VoiceCall）
- 接口版本：v3
- 请求方式：`GET /rest/provision/voice/record/v1.0`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-AKSK
    required    string    header    取值为UsernameToken Username='APP_Key的值', PasswordDigest='PasswordDigest的值', Nonce='随机数', Created='随机数生成时间'。
  --fileName
    required    string    query    录音文件名。通过'呼叫状态和话单通知API'的recordObjectName参数获取。
  --recordDomain
    required    string    query    录音文件存储的服务器域名，通过'呼叫状态和话单通知API'的recordDomain参数获取
```

## 请求示例

```bash
hcloud VoiceCall ShowVoiceRecord --cli-profile=profileName --X-AKSK=value --fileName=value --recordDomain=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resultcode
    string    错误码
  resultdesc
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultcode": "0",
  "resultdesc": "Success"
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
