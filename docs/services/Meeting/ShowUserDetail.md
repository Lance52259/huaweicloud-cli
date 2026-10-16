# ShowUserDetail

企业管理员通过该接口查询企业用户详情。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/member/{{account}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --account
    required    string    path    帐号。
    * 如果是帐号/密码鉴权方式，是指华为云会议帐号
    * 如果是App ID鉴权方式，是指第三方User ID
  --accountType
    optional    integer    query    帐号类型。默认0。
    * 0：华为云会议帐号。用于帐号/密码鉴权方式
    * 1：第三方User ID，用于App ID鉴权方式
```

## 请求示例

```bash
hcloud Meeting ShowUserDetail --cli-profile=profileName --X-Access-Token=value --account=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    用户UUID。
  userAccount
    string    华为云会议帐号。
  name
    string    名称。
  englishName
    string    英文名称。
  phone
    string    联系电话。
  country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  email
    string    邮箱地址。
  sipNum
    string    SIP号码。
  vmrList.[N].id
    string    云会议室的ID。
    > 对应[[创建会议](https://support.huaweicloud.com/api-meeting/meeting_21_0014.html)](tag:hws)[[创建会议](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0014.html)](tag:hk)接口中的vmrID。
  vmrList.[N].vmrId
    string    云会议室的固定会议ID。
    > 对应[[创建会议](https://support.huaweicloud.com/api-meeting/meeting_21_0014.html)](tag:hws)[[创建会议](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0014.html)](tag:hk)接口返回数据的vmrConferenceID。
  vmrList.[N].vmrName
    string    云会议室名称。
  vmrList.[N].vmrMode
    integer    VMR模式。
    - 0：个人会议ID
    - 1: 云会议室
    - 2: 网络研讨会
  vmrList.[N].vmrPkgId
    string    云会议室套餐包的id，仅云会议室返回。
  vmrList.[N].vmrPkgName
    string    云会议室套餐包的名称，仅云会议室返回。
  vmrList.[N].vmrPkgParties
    integer    云会议室套餐包的会议并发方数，仅云会议室返回。
  vmrList.[N].vmrPkgLength
    integer    云会议室套餐包的与会时间，若为0则代表无限时长，仅云会议室返回。
  vmrList.[N].status
    integer    云会议室状态。
    * 0：正常
    * 1：停用
    * 2：未分配
  deptCode
    string    部门编码。
  deptName
    string    部门名称。
  deptNamePath
    string    部门完整名称。
  userType
    integer    用户类型。
    - 2：企业成员账户
  adminType
    integer    管理员类型。
    - 0：默认（超级）管理员
    - 1：普通管理员
    - 2：非管理员（即为普通企业成员，UserType是2时有效）
  signature
    string    签名。
  title
    string    职位。
  desc
    string    备注。
  corp.id
    string    企业id。
  corp.name
    string    企业名称。
  corp.address
    string    企业所在地。
  corp.adminName
    string    管理员名称。
  corp.account
    string    管理员的华为云会议帐号。
  corp.phone
    string    管理员手机。
  corp.country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  corp.email
    string    管理员邮箱。
  corp.enableSMS
    boolean    是否通过短信形式发送会议通知。
  corp.enableCloudDisk
    boolean    是否开启云盘。
  corp.enablePstn
    boolean    是否具有pstn功能。
  corp.autoUserCreate
    boolean    是否支持自动开户。
  corp.corpType
    integer    企业类型。
    * 0：旗舰版
    * 5：免费版
    * 6：标准版
  function.enableRoom
    boolean    是否开启智能协同白板功能。如果开启，表示该帐号是给智能协同白板使用，占用企业智能协同白板的资源，如果资源不足，则无法开启。
    默认值：false。
    > 该参数将废弃，请勿使用。
  devType.model
    string    终端型号。
  devType.deviceSize
    string    设备终端产品尺寸。
  devType.purchaseChannel
    string    终端设备购买渠道。
  status
    integer    用户状态。
    * 0：正常
    * 1：停用
  sortLevel
    integer    通讯录排序等级，序号越低优先级越高。
  hidePhone
    boolean    是否隐藏手机号码。
  visionAccount
    string    智慧屏唯一帐号。
  thirdAccount
    string    第三方User ID。
  license
    integer    许可证。
    * 0：商用
    * 1：免费试用
  activeTime
    integer    激活时间，utc时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "activeTime": 1601221696783,
  "adminType": 2,
  "corp": null,
  "country": "chinaPR",
  "deptCode": "1",
  "deptName": "根部门",
  "deptNamePath": "根部门",
  "desc": "张三的备注信息",
  "devType": {
    "deviceSize": null,
    "model": null,
    "purchaseChannel": null
  },
  "email": "Zhangsan@huawei.com",
  "englishName": "Zhangsan",
  "function": {
    "enableRoom": true
  },
  "hidePhone": true,
  "id": "f521bebcbb27422cb3241c4cb19942c5",
  "license": 0,
  "name": "张三",
  "phone": "+86123456789",
  "signature": "张三的签名信息",
  "sipNum": "+8657198480",
  "sortLevel": 1,
  "status": 1,
  "thirdAccount": "zhangsan@huawei.com",
  "title": "Project Manager",
  "userAccount": "3e48b79b660e403cb5e0208f7be83961",
  "userType": 2,
  "visionAccount": null,
  "vmrList": [
    {
      "id": "2c908bc76f61a5f2016f61bbfdf5039b",
      "status": "0",
      "vmrId": "912992631",
      "vmrName": "张三的云会议室",
      "vmrPkgId": null,
      "vmrPkgLength": null,
      "vmrPkgName": null,
      "vmrPkgParties": null
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.201040000",
  "error_msg": "用户帐号不存在",
  "request_id": "0616ed429fd04cdbb1a0846802b58e62"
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
