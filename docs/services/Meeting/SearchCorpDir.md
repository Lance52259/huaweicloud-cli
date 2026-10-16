# SearchCorpDir

企业用户（含管理员）通过该接口查询该企业的通讯录。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/abs/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --deptCode
    optional    string    query    部门编码。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --querySubDept
    optional    boolean    query    是否查询子部门下的用户。
    默认值：true。
  --searchKey
    optional    string    query    搜索条件。支持帐号、SIP号码、名称、手机、邮箱模糊搜索。
  --searchScope
    optional    string    query    搜索范围。默认值为ALL。
    * NORMAL_USER - 查询普通用户。返回普通用户（响应中isHardTerminal=false，type=NORMAL_USER）
    * HARD_TERMINAL - 查询硬终端用户。返回大屏用户（响应中isHardTerminal=false，type=WHITE_BOARD）和硬终端用户（响应中isHardTerminal=true，type=HARD_TERMINAL）
    * ALL - 查询所有用户。
```

## 请求示例

1. 执行 `hcloud Meeting SearchCorpDir --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchCorpDir --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "deptCode": "value",
    "limit": 1,
    "offset": 1,
    "querySubDept": true,
    "searchKey": "value",
    "searchScope": "value"
  }
}
```

```bash
hcloud Meeting SearchCorpDir --cli-profile=profileName --cli-jsonInput=request.json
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
    string    用户ID。
  data.[N].statusCode
    integer    查询用户详情时, 根据不同情况，响应不同。
    * 0： 查询成功且用户信息有变化， 响应会把新的信息都返回回去
    * 1 ：查询成功且用户信息没有变化，响应只会返回用户ID
    * 2 ：用户不存在
    * 3 ：无权限查询这个用户
  data.[N].account
    string    用户帐号。
  data.[N].name
    string    用户名。
  data.[N].englishName
    string    英文名。
  data.[N].email
    string    邮箱地址。
  data.[N].phone
    string    用户手机。
  data.[N].deptName
    string    用户部门。
  data.[N].number
    string    用户SIP号码。
  data.[N].updateTime
    integer    用户信息最后更新时间。
  data.[N].isHardTerminal
    boolean    是否为硬终端。
    > 该参数将被废弃，请勿使用。
  data.[N].vmrId
    string    用户虚拟会议室ID。
  data.[N].signature
    string    用户签名。
  data.[N].title
    string    职位。
  data.[N].description
    string    描述信息。
  data.[N].hidePhone
    boolean    是否隐藏手机号（如果为true，其他人查询该用户时，不会返回该用户的手机号。自己查自己是可见的）
  data.[N].type
    string    类型：
    * NORMAL_USER=普通用户
    * HARD_TERMINAL=硬终端用户
    * WHITE_BOARD=第三方白板
    * HW_VISION_MEMBER=智慧屏
  data.[N].deptCodes.[N]
    array<string>    部门编码列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "account": "Zhangsan@example.com",
      "deptCodes": [
        "1"
      ],
      "deptName": "cloudcore",
      "description": "张三的备注信息",
      "email": "zhangshan@example.com",
      "englishName": "Zhangsan",
      "isHardTerminal": false,
      "name": "张三",
      "number": "+99111283523475338",
      "phone": "177****0476",
      "signature": "张三的签名信息",
      "title": "Project Manager",
      "type": "NORMAL_USER",
      "updateTime": 1554268817303,
      "vmrId": "912992631"
    }
  ],
  "limit": 5,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
