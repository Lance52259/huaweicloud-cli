# SearchUsers

企业管理员通过该接口分页查询企业用户。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/member`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --adminType
    optional    integer    query    根据管理员类型查询。
    * 1：普通管理员
    * 2：非管理员
  --containsUnActive
    optional    boolean    query    是否查询未激活的终端。
    默认值: false
  --deptCode
    optional    string    query    部门编码，不带则查询所有。
  --enableRoom
    optional    boolean    query    是否开启智能协同白板功能功能位，不带则搜索所有。
    > 该参数将废弃，请勿使用。
  --enableSubDept
    optional    boolean    query    是否查询子部门。
    默认值: true
  --isAsc
    optional    boolean    query    是否按升序排序。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页。
  --searchKey
    optional    string    query    搜索条件，支持名称、手机、邮箱、帐号、第三方帐号模糊搜索。
  --sortField
    optional    string    query    排序字段名称
    支持的取值：
    - userType
    - adminType
    - ldapAccount
    - deptCode
    - status
    - sortLevel
  --status
    optional    integer    query    用户状态。不带则查询所有。
    * 0：正常
    * 1：停用。
  --userType
    optional    array<integer>    query    用户类型。默认2。
    * 2：普通用户
    * 12：智慧屏用户
    * 13：ideaHub用户
    * 14: SmartRooms用户
```

## 请求示例

1. 执行 `hcloud Meeting SearchUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "adminType": 1,
    "containsUnActive": true,
    "deptCode": "value",
    "enableRoom": true,
    "enableSubDept": true,
    "isAsc": true,
    "limit": 1,
    "offset": 1,
    "searchKey": "value",
    "sortField": "value",
    "status": 1,
    "userType": [
      "value1"
    ]
  }
}
```

```bash
hcloud Meeting SearchUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    页面起始页，从0开始。
  limit
    integer    每页显示的条目数量。
    默认值：10。
  count
    integer    总数量。
  data.[N].id
    string    用户UUID。
  data.[N].userAccount
    string    华为云会议帐号。
  data.[N].name
    string    名称。
  data.[N].englishName
    string    英文名称。
  data.[N].phone
    string    联系电话。
  data.[N].country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  data.[N].email
    string    邮箱地址。
  data.[N].vmrId
    string    个人会议ID。
  data.[N].deptCode
    string    部门编码。
  data.[N].deptNamePath
    string    部门完整名称。
  data.[N].userType
    integer    用户类型。
    * 2：普通用户
    * 12：智慧屏用户
    * 13：IdeaHub用户
    * 14：SmartRooms用户
  data.[N].adminType
    integer    管理员类型。
    - 0：默认（超级）管理员
    - 1：普通管理员
    - 2：非管理员（即为普通企业成员，UserType是2时有效）
  data.[N].signature
    string    签名。
  data.[N].title
    string    职位。
  data.[N].desc
    string    备注。
  data.[N].status
    integer    用户状态。
    * 0：正常
    * 1：停用
  data.[N].sortLevel
    integer    通讯录排序等级，序号越低优先级越高。
  data.[N].hidePhone
    boolean    是否隐藏手机号码。
  data.[N].thirdAccount
    string    第三方User ID。
  data.[N].visionAccount
    string    智慧屏帐号。
  data.[N].license
    integer    许可证。
    * 0：商用
    * 1：免费试用
  data.[N].activeTime
    integer    激活时间，utc时间戳。
  data.[N].activeCodeExpireTime
    integer    激活码到期时间,utc时间戳。
  data.[N].expireTime
    integer    已激活的终端到期时间,utc时间戳。
  data.[N].activeCode
    string    激活码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "activeCode": null,
      "activeCodeExpireTime": null,
      "activeTime": 1601221696783,
      "adminType": 2,
      "country": "chinaPR",
      "deptCode": "1",
      "deptNamePath": "根部门",
      "desc": "desc",
      "email": "email@huawei.com",
      "englishName": "Zhangsan",
      "expireTime": null,
      "hidePhone": false,
      "id": "a7f78791553d4ec6b3a4b721f0946286",
      "license": 0,
      "name": "name",
      "phone": "+86123456789",
      "signature": "张三的签名信息",
      "sortLevel": 10000,
      "status": 0,
      "thirdAccount": "thirdAccount",
      "title": "Project Manager",
      "userAccount": "4036ca5e54d144d9b9e3ed25b9368d3a",
      "userType": 2,
      "visionAccount": null,
      "vmrId": "911150978"
    }
  ],
  "limit": 10,
  "offset": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.000000003 ",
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
