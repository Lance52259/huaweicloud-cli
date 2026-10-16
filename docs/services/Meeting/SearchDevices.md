# SearchDevices

企业管理员通过该接口分页查询专业会议终端信息。
> 如果需要查询Ideahub、SmartRooms、智慧屏TV请使用[[分页查询用户](https://support.huaweicloud.com/api-meeting/meeting_21_0071.html)](tag:hws)[[分页查询用户](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0071.html)](tag:hk)接口。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/device`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --deptCode
    optional    string    query    部门编码，默认为根部门。
    默认值：1。
  --enableSubDept
    optional    boolean    query    是否查询子部门。
    默认值：true。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --model
    optional    string    query    终端型号，枚举类型。当前支持TE系列硬件终端，具体的终端类型可以通过获取所有终端类型接口查询。
  --offset
    optional    integer    query    查询偏移量，若超过最大数量，则返回最后一页。
  --searchKey
    optional    string    query    搜索条件。支持名称、SN模糊查询。
```

## 请求示例

1. 执行 `hcloud Meeting SearchDevices --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchDevices --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "deptCode": "value",
    "enableSubDept": true,
    "limit": 1,
    "model": "value",
    "offset": 1,
    "searchKey": "value"
  }
}
```

```bash
hcloud Meeting SearchDevices --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].name
    string    终端名称。
  data.[N].type
    string    终端类型，区分自研和第三方终端。
  data.[N].model
    string    终端型号，枚举类型。当前支持TE系列和部分第三方硬件终端，具体的终端类型可以通过[[获取所有终端类型](https://support.huaweicloud.com/api-meeting/meeting_21_0092.html)](tag:hws)[[获取所有终端类型](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0092.html)](tag:hk)接口查询。
  data.[N].sn
    string    终端SN号，仅可包含数字、字母和下划线。
  data.[N].account
    string    硬终端对应的内置帐号。
  data.[N].number
    string    终端绑定的号码。
  data.[N].prjCodeMode
    integer    投影码生成模式。
    * 0：自动(该模式下根据消息上报的IP地址内部控制复杂度：私网地址配置成简单模式；公网地址配置成复杂模式)
    * 1：简单
    * 2：复杂
  data.[N].deptCode
    string    部门编码。
  data.[N].deptName
    string    部门名称。
  data.[N].deptNamePath
    string    部门名称路径。
  data.[N].phone
    string    手机号。
  data.[N].country
    string    [[手机号所属的国家](https://support.huaweicloud.com/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hws)[[手机号所属的国家](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)](tag:hk) 。
  data.[N].email
    string    邮箱地址。
  data.[N].description
    string    终端描述。
  data.[N].status
    integer    终端状态。
    * 0、正常
    * 1、停用"
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "data": [
    {
      "account": "e27ea4d4b75d4769822fa0978cce99eb",
      "country": "chinaPR",
      "deptCode": "1",
      "deptName": "根部门",
      "deptNamePath": "根部门",
      "description": "description",
      "email": "email@huawei.com",
      "model": "TE10",
      "name": "938e581b45814d03bd9916753bccd4f9",
      "number": "+8657174147",
      "phone": "+86123456789",
      "prjCodeMode": 0,
      "sn": "lEDFM1aPsmVv0pOw82HzM8wGN6So4a",
      "status": 0,
      "type": "TE"
    },
    {
      "account": "4e983bf2d90d4cd5830b2a6cff975c21",
      "country": "chinaPR",
      "deptCode": "1",
      "deptName": "根部门",
      "deptNamePath": "根部门",
      "description": "description",
      "email": "email@huawei.com",
      "model": "TE10",
      "name": "1ce50758dbfe4e3aa3681ee7b3aea00d",
      "number": "+8657100155",
      "phone": "+86123456789",
      "prjCodeMode": 0,
      "sn": "iOQUx5licRyeaZt8l7NDNcbUgRayzf",
      "status": 0,
      "type": "TE"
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
