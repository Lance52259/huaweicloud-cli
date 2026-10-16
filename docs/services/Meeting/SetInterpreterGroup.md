# SetInterpreterGroup

主持人通过该接口设置传译组，每个传译组支持两种语言，传译组内支持多个传译员。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/interpreterGroup`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Meeting SetInterpreterGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetInterpreterGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "interpreterGroups": [
      {
        "firstLanguage": "value",
        "groupID": "value",
        "groupName": "value",
        "groupType": "value",
        "interpreters": [
          {
            "aiDigitalInfo": {
              "digitalAccount": "value",
              "digitalName": "value",
              "localAuthAppId": "value",
              "localAuthInfo": "value",
              "localAuthUrl": "value",
              "localConfAddr": "value",
              "localConfId": "value",
              "localNeedProxy": true,
              "presenterAccount": "value",
              "presenterName": "value",
              "presenterRealNameAccount": "value",
              "presenterUserID": "value",
              "type": "value"
            },
            "callNumber": "value",
            "interpreterId": "value",
            "interpreterType": "value",
            "loginAccount": "value",
            "name": "value",
            "userID": "value"
          }
        ],
        "secondLanguage": "value"
      }
    ]
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting SetInterpreterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
