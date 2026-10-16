# CreateToken

该接口使用华为云会议帐号和密码鉴权，鉴权通过后生成一个Access Token。
> * 当clientType取值为72时，同一个account，同时最多能创建64个Token。比如已经创建了64个Token，并且Token都在有效期内，再用同一个account创建一个Token，前64个Token中最早创建的Token将失效。
> * 当clientType取值为非72时，同一个account，同时最多能创建1个Token。
> * Token有效期是12~24小时。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/acs/auth/account`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --account
    required    string    body    用户帐号（华为云会议帐号）。
    * 样例：zhangsan@huawei
    业务帐号请提前申请，具体申请方法请参见[[开发流程](https://support.huaweicloud.com/devg-meeting/meeting_20_0002.html)](tag:hws)[[开发流程](https://support.huaweicloud.com/intl/zh-cn/devg-meeting/meeting_20_0002.html)](tag:hk) 。
    > account最少1个字符，最多255个字符。
  --clientType
    required    integer    body    登录客户端类型。
    * 72：API调用类型；
  --HA2
    optional    string    body    验证码信息，用于验证码场景携带服务端返回的验证码信息。
  --createTokenType
    optional    integer    body    是否生成Token，默认值为0。
    * 0：生成，用于登录鉴权
    * 1：不生成
```

## 请求示例

1. 执行 `hcloud Meeting CreateToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CreateToken --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "HA2": "value",
    "account": "value",
    "clientType": 1,
    "createTokenType": 1
  }
}
```

```bash
hcloud Meeting CreateToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  accessToken
    string    Access Token字符串。
  tokenIp
    string    用户IP。
  validPeriod
    integer    Access Token有效时长，单位：秒。
  expireTime
    integer    Access Token的失效时间戳，单位：秒。
  createTime
    integer    Access Token的创建时间戳，单位：毫秒。
  user.userId
    string    用户UUID。
  user.ucloginAccount
    string    华为云会议帐号。
  user.serviceAccount
    string    用户关联的SIP号码。
  user.numberHA1
    string    号码对应的HA1。
  user.alias1
    string    用户别名。
  user.companyId
    string    用户归属的企业ID。
  user.spId
    string    用户所在企业归属的SP ID。
  user.companyDomain
    string    企业域名。
  user.realm
    string    本地鉴权。
  user.userType
    integer    用户类型。
    * 1：SP管理用户
    * 2：企业用户
    * 3：免费注册用户
    * 10：企业设备用户
    * 11：匿名用户
    * 12：智慧屏用户
    * 13：IdeaHub用户
    * 14：电子白板（SmartRooms）用户
  user.adminType
    integer    管理员类型。
    * 0：默认管理员
    * 1：普通管理员
    * 2：非管理员，即普通企业成员，userType为2时有效
  user.name
    string    用户名称。
  user.nameEn
    string    用户英文名称。
  user.isBindPhone
    boolean    标识是否绑定手机。
  user.freeUser
    boolean    标识是否是免费试用用户。
  user.thirdAccount
    string    第三方的用户帐号。
  user.visionAccount
    string    智慧屏设备ID。
  user.headPictureUrl
    string    头像链接。
  user.password
    string    机机密码，用于智慧屏登录。
  user.status
    integer    用户状态。
    * 0：正常
    * 1：停用
  user.paidAccount
    string    付费用户机机帐号，用于智慧屏登录。
  user.paidPassword
    string    付费用户机机密码，用于智慧屏登录。
  user.weLinkUser
    boolean    标识是否是WeLink用户。
  user.appId
    string    应用ID。
  user.tr069Account
    string    tr069帐号。
  user.corpType
    integer    企业类型。
    * 0：旗舰版
    * 5：免费版
    * 6：标准版
  user.cloudUserId
    string    华为云帐号ID。
  user.grayUser
    boolean    标识是否是灰度用户。
  clientType
    integer    登录帐号类型。
    * 72：API调用类型
  forceLoginInd
    integer    抢占登录标识。
    * 0： 非抢占
    * 1： 抢占
  firstLogin
    boolean    是否首次登录。
    > 首次登录表示尚未修改过密码。首次登录时，系统会提醒用户需要修改密码。
    默认值：false。
  pwdExpired
    boolean    密码是否过期，默认值：false。
  daysPwdAvailable
    integer    密码有效天数。
  proxyToken.accessToken
    string    代理鉴权服务器的短token字符串。
  proxyToken.longAccessToken
    string    代理鉴权服务器的长token字符串。
  proxyToken.validPeriod
    integer    Token有效时长，单位：秒。
  proxyToken.middleEndUrl
    string    中台地址。
  proxyToken.middleEndInnerUrl
    string    中台内网地址。
  proxyToken.enableRerouting
    boolean    是否开启二次路由。
  delayDelete
    boolean    是否延时删除状态。
  tokenType
    integer    Token类型。
    * 0：用户Access Token
    * 1：会控TOKEN
    * 2：一次性TOKEN
  refreshToken
    string    Refresh Token字符串。
  refreshValidPeriod
    integer    Refresh Token有效时长，单位：秒。
  refreshExpireTime
    integer    Refresh Token的失效时间戳，单位：秒。
  refreshCreateTime
    integer    Refresh Token的创建时间戳，单位：毫秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accessToken": "cnr1810Ukd9iiytRVdcrK3LiSj0KrGHl6IbtGIgz",
  "clientType": 72,
  "createTime": 1663576164818,
  "daysPwdAvailable": -18172,
  "delayDelete": false,
  "expireTime": 1663657182,
  "firstLogin": false,
  "forceLoginInd": null,
  "proxyToken": null,
  "pwdExpired": false,
  "refreshCreateTime": 1663576164818,
  "refreshExpireTime": 1666168164,
  "refreshToken": "cnr1810GCy8II2HIuNitisGTsl7FELztZ3PvQf9D",
  "refreshValidPeriod": 2592000,
  "tokenIp": "49.4.112.61",
  "tokenType": 0,
  "user": {
    "adminType": 2,
    "alias1": null,
    "appId": null,
    "cloudUserId": null,
    "companyDomain": null,
    "companyId": "972897387",
    "corpType": 0,
    "freeUser": false,
    "grayUser": false,
    "headPictureUrl": null,
    "isBindPhone": null,
    "name": "张三",
    "nameEn": null,
    "numberHA1": "6d5277237d6d07d92dec37cdab173d13",
    "paidAccount": null,
    "paidPassword": null,
    "password": null,
    "realm": "huaweicloud.com",
    "serviceAccount": "sip:+99111217192335617@huaweicloud.com",
    "spId": "666bd8558e4646e1a7e1a0c99cf898e8",
    "status": 0,
    "thirdAccount": "zhangsan@huawei.com",
    "tr069Account": "",
    "ucloginAccount": "zhangsan@huawei.com",
    "userId": "d2bee87b30544ee68562912fb08b1074",
    "userType": 2,
    "visionAccount": null,
    "weLinkUser": false
  },
  "validPeriod": 81018
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
