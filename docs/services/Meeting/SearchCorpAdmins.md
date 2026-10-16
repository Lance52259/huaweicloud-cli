# SearchCorpAdmins

通过该接口分页查询企业管理员。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/admin`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页。
  --searchKey
    optional    string    query    搜索条件，支持名称、手机、邮箱、帐号、第三方帐号模糊搜索。
```

## 请求示例

1. 执行 `hcloud Meeting SearchCorpAdmins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchCorpAdmins --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

```bash
hcloud Meeting SearchCorpAdmins --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].account
    string    用户帐号（华为云会议帐号）。
  data.[N].name
    string    用户名称。
  data.[N].adminType
    integer    管理员类型。
    * 0：默认管理员
    * 1：普通管理员
  data.[N].email
    string    邮箱地址。
  data.[N].phone
    string    手机号。
  data.[N].country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  data.[N].dept.deptCode
    string    部门编码。
  data.[N].dept.corpId
    string    企业id。
  data.[N].dept.deptName
    string    部门名称。
  data.[N].dept.deptNamePath
    string    部门名称路径。
  data.[N].dept.parentDeptCode
    string    父部门编码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "data": [
    {
      "account": "p-53df7b9046ae410fa75f82e08bfd9181",
      "adminType": 1,
      "country": "chinaPR",
      "dept": {
        "corpId": "8374",
        "deptCode": "1",
        "deptName": "8eb1c2acd96346938a6b6d10e7d29e06",
        "deptNamePath": "8eb1c2acd96346938a6b6d10e7d29e06",
        "parentDeptCode": null
      },
      "email": "email@huawei.com",
      "id": "3276627b02c044aea9ed9955655fa3a6",
      "name": "pZKK1eI4I1JXXeYMaENF7swEGJSUfADY",
      "phone": "+86123456789"
    },
    {
      "account": "df6b0ef1a53344f4afaeed86b800bfad",
      "adminType": 1,
      "country": "chinaPR",
      "dept": {
        "corpId": "8374",
        "deptCode": "1",
        "deptName": "8eb1c2acd96346938a6b6d10e7d29e06",
        "deptNamePath": "8eb1c2acd96346938a6b6d10e7d29e06",
        "parentDeptCode": null
      },
      "email": "email@huawei.com",
      "id": "e1e50f4194f44cc985f143c9f48769cf",
      "name": "pZKK1eI4I1JXXeYMaENF7swEGJSUfADY",
      "phone": "+86123456789"
    }
  ],
  "limit": 10,
  "offset": 0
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
