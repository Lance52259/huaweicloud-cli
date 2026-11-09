# SetInterpreterGroup

主持人通过该接口设置传译组，每个传译组支持两种语言，传译组内支持多个传译员。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/interpreterGroup`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --interpreterGroups.[N].firstLanguage
    required    string    body    传译组支持的第一种语言。
  --interpreterGroups.[N].groupID
    required    string    body    传译组序号。
  --interpreterGroups.[N].secondLanguage
    required    string    body    传译组支持的第二种语言。
  --interpreterGroups.[N].groupName
    optional    string    body    传译组名称。
  --interpreterGroups.[N].groupType
    optional    string    body    传译组类型，MANUAL：人工传译，AI：AI传译。默认MANUAL。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.digitalAccount
    optional    string    body    AI传译员场景下绑定使用的数字资产ID（数字人或TTS音色）。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.digitalName
    optional    string    body    数字资产名称。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.localAuthAppId
    optional    string    body    本地会议鉴权AppId。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.localAuthInfo
    optional    string    body    本地会议对接鉴权信息。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.localAuthUrl
    optional    string    body    本地会议获取动态鉴权信息Url。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.localConfAddr
    optional    string    body    本地会议对接地址或域名。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.localConfId
    optional    string    body    本地会议的会议id（第三方对接参数），数字资产为LOCAL时必填。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.localNeedProxy
    optional    boolean    body    true：需要代理 false：不需要代理。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.presenterAccount
    optional    string    body    专用数字资产绑定的发言人登录账号，翻译对象非匿名必填。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.presenterName
    optional    string    body    专用数字资产绑定的发言人名称。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.presenterRealNameAccount
    optional    string    body    专用数字资产绑定的发言人登录账号（匿名时），翻译对象匿名必填。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.presenterUserID
    optional    string    body    发言人用户的userUUID。
  --interpreterGroups.[N].interpreters.[N].aiDigitalInfo.type
    optional    string    body    数字资产类型：PUBLIC（系统公共）、PRIVATE（企业专用账号绑定）、LOCAL（企业本地通用）。
  --interpreterGroups.[N].interpreters.[N].callNumber
    optional    string    body    呼叫号码。
  --interpreterGroups.[N].interpreters.[N].interpreterId
    optional    string    body    传译员序号，AI传译组下传译员唯一标识。
  --interpreterGroups.[N].interpreters.[N].interpreterType
    optional    string    body    传译员类型，MANUAL：人工传译，AI：AI传译。默认MANUAL。
  --interpreterGroups.[N].interpreters.[N].loginAccount
    optional    string    body    用户登录账号，可以是账号、手机、邮箱其中一个,loginAccount和userID必须二选一。
  --interpreterGroups.[N].interpreters.[N].name
    optional    string    body    用户名。
  --interpreterGroups.[N].interpreters.[N].userID
    optional    string    body    用户的userUUID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting SetInterpreterGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetInterpreterGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "interpreterGroups": [
      {
        "firstLanguage": "string",
        "groupID": "string",
        "groupName": "string",
        "groupType": "string",
        "interpreters": [
          {
            "aiDigitalInfo": {
              "digitalAccount": "string",
              "digitalName": "string",
              "localAuthAppId": "string",
              "localAuthInfo": "string",
              "localAuthUrl": "string",
              "localConfAddr": "string",
              "localConfId": "string",
              "localNeedProxy": true,
              "presenterAccount": "string",
              "presenterName": "string",
              "presenterRealNameAccount": "string",
              "presenterUserID": "string",
              "type": "string"
            },
            "callNumber": "string",
            "interpreterId": "string",
            "interpreterType": "string",
            "loginAccount": "string",
            "name": "string",
            "userID": "string"
          }
        ],
        "secondLanguage": "string"
      }
    ]
  },
  "query": {
    "conferenceID": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting SetInterpreterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
