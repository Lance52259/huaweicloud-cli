# ShowCorpBasicInfo

企业管理员通过该接口查询企业注册信息。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
```

## 请求示例

```bash
hcloud Meeting ShowCorpBasicInfo --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    企业id。
  name
    string    企业名称。
  address
    string    企业所在地。
  adminName
    string    管理员名称。
  account
    string    管理员的华为云会议帐号。
  phone
    string    管理员手机。
  country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  email
    string    管理员邮箱。
  enableSMS
    boolean    是否通过短信形式发送会议通知。
  enableCloudDisk
    boolean    是否开启云盘。
  enablePstn
    boolean    是否具有pstn功能。
  autoUserCreate
    boolean    是否支持自动开户。
  corpType
    integer    企业类型。
    * 0：旗舰版
    * 5：免费版
    * 6：标准版
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account": "p-53df7b9046ae410fa75f82e08bfd9181",
  "address": "Zhejiang,Hangzhou",
  "adminName": "ZhangSan",
  "corpType": 0,
  "country": "chinaPR",
  "email": "email@huawei.com",
  "enableCouldDisk": false,
  "enablePstn": true,
  "enableSMS": true,
  "enableUserCreate": false,
  "id": "41692",
  "name": "华为技术有限公司",
  "phone": "+8617357118621"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.000000003",
  "error_msg": "请检查参数是否合法",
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
