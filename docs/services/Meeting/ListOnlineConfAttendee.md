# ListOnlineConfAttendee

该接口用于查询指定会议的在线与会者信息

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/conferences/online/conf-attendee`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --conf_id
    required    string    query    会议ID
  --limit
    optional    integer    query    返回的与会者记录数，最大500条
  --offset
    optional    integer    query    记录数偏移
  --search_key
    optional    string    query    查询条件,支持third-account查询返回
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting ListOnlineConfAttendee --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ListOnlineConfAttendee --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "conf_id": "value",
    "limit": 1,
    "offset": 1,
    "search_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting ListOnlineConfAttendee --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].participant_id
    string    与会者标识
  data.[N].name
    string    与会者名称
  data.[N].call_number
    string    呼叫号码
  data.[N].role
    integer    会议中的角色，枚举值如下： 1：会议主席 0：普通与会者
  data.[N].third_account
    string    开放性场景标识第三方账号信息
  data.[N].account
    string    用户账号
  data.[N].user_id
    string    用户UUID
  offset
    integer    记录数偏移,第几条
  limit
    integer    每页的记录数
  count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "account": "Auto-5ee7fc8cc06d470db323f1c4ca4f914e",
      "call_number": "+86571353301597769",
      "name": "wusan",
      "participant_id": "afa4157fa71611ef8f3fc33c80df3afd",
      "role": 1,
      "third_account": "wusanliu",
      "user_id": "17486137a62f47138b01ca53e9e1de79"
    }
  ],
  "limit": 20,
  "offset": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111070005",
  "error_msg": "CONF_DATA_NOT_FOUND"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MMC.000000002",
  "error_msg": "Internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
