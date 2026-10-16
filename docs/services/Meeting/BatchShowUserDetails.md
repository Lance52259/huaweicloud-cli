# BatchShowUserDetails

批量查询用户详情，支持指定第三方账号查询详情。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/abs/users/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --idType
    optional    string    query    查询类型。默认是USER_ID。
    * USER_ID：表示根据华为云会议用户ID查询用户详情
    * THIRD_ACCOUNT：表示根据第三方账号查询用户详情
  --[N].id
    optional    string    body    用户ID或者第三方账号
```

## 请求示例

```bash
hcloud Meeting BatchShowUserDetails --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    用户ID。
  [N].statusCode
    integer    查询用户详情时, 根据不同情况，响应不同。
    * 0： 查询成功且用户信息有变化， 响应会把新的信息都返回回去
    * 1 ：查询成功且用户信息没有变化，响应只会返回用户ID
    * 2 ：用户不存在
    * 3 ：无权限查询这个用户
  [N].account
    string    用户帐号。
  [N].name
    string    用户名。
  [N].englishName
    string    英文名。
  [N].email
    string    邮箱地址。
  [N].phone
    string    用户手机。
  [N].deptName
    string    用户部门。
  [N].number
    string    用户SIP号码。
  [N].updateTime
    integer    用户信息最后更新时间。
  [N].isHardTerminal
    boolean    是否为硬终端。
    > 该参数将被废弃，请勿使用。
  [N].vmrId
    string    用户虚拟会议室ID。
  [N].signature
    string    用户签名。
  [N].title
    string    职位。
  [N].description
    string    描述信息。
  [N].hidePhone
    boolean    是否隐藏手机号（如果为true，其他人查询该用户时，不会返回该用户的手机号。自己查自己是可见的）
  [N].type
    string    类型：
    * NORMAL_USER=普通用户
    * HARD_TERMINAL=硬终端用户
    * WHITE_BOARD=第三方白板
    * HW_VISION_MEMBER=智慧屏
  [N].deptCodes.[N]
    array<string>    部门编码列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
