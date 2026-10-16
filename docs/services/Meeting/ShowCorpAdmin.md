# ShowCorpAdmin

通过该接口查询企业管理员。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/admin/{{account}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --account
    required    string    path    企业用户帐号。
    * 如果是帐号/密码鉴权方式，是指华为云会议帐号
    * 如果是App ID鉴权方式，是指第三方User ID
  --accountType
    optional    integer    query    帐号类型。默认0。
    * 0：华为云会议帐号。用于帐号/密码鉴权方式
    * 1：第三方User ID，用于App ID鉴权方式
```

## 请求示例

```bash
hcloud Meeting ShowCorpAdmin --cli-profile=profileName --X-Access-Token=value --account=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    用户UUID。
  account
    string    用户帐号（华为云会议帐号）。
  name
    string    用户名称。
  adminType
    integer    管理员类型。
    * 0：默认管理员
    * 1：普通管理员
  email
    string    邮箱地址。
  phone
    string    手机号。
  country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  dept.deptCode
    string    部门编码。
  dept.corpId
    string    企业id。
  dept.deptName
    string    部门名称。
  dept.deptNamePath
    string    部门名称路径。
  dept.parentDeptCode
    string    父部门编码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account": "p-53df7b9046ae410fa75f82e08bfd9181",
  "adminType": 1,
  "country": "chinaPR",
  "dept": {
    "corpId": "21808",
    "deptCode": "1",
    "deptName": "wangyue",
    "deptNamePath": "wangyue",
    "parentDeptCode": null
  },
  "email": "email@huawei.com",
  "id": "bbde2c9ba2f74176837619db2d0bbb0d",
  "name": "test006",
  "phone": "+86123456789"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.201040008",
  "error_msg": "该用户不是企业管理员",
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
