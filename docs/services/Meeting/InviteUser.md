# InviteUser

通过手机号码或者邮箱地址邀请用户加入企业。
* 若被邀请用户在华为云会议系统中不存在，则：
  - 华为云会议免费版和华为云会议标准版发送短信/邮件邀请用户完成注册后加入企业。用户注册成功后，加入该企业。
  - 华为云会议旗舰版在企业内直接添加该用户。用户会收到华为云会议的初始密码，用户第一次以手机号或者邮箱登录时，需要修改密码。
* 若被邀请用户在华为云会议系统中存在，则该用户会收到短信或者邮件确认。确认完成后改用户加入企业内。该用户的密码保持原来的密码不变。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/corp/member/add`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --contact
    required    string    body    后台自动识别是手机还是邮箱，若为手机号，则要求和国家码匹配。
    > * 当前中国站点企业支持使用邮箱或手机号进行邀请，手机仅支持+86开头的手机号。
    > * 当前国际站点企业仅支持使用邮箱进行邀请。
  --name
    required    string    body    企业用户名称。
  --country
    optional    string    body    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  --deptCode
    optional    string    body    部门编码，若不携带则默认根部门。
  --desc
    optional    string    body    备注。
  --sortLevel
    optional    integer    body    通讯录排序等级，序号越低优先级越高。
  --title
    optional    string    body    职位。
```

## 请求示例

1. 执行 `hcloud Meeting InviteUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting InviteUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "contact": "value",
    "country": "value",
    "deptCode": "value",
    "desc": "value",
    "name": "value",
    "sortLevel": 1,
    "title": "value"
  }
}
```

```bash
hcloud Meeting InviteUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  userExist
    boolean    用户是否存在
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "userExist": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
