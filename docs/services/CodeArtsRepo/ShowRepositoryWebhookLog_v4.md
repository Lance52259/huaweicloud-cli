# ShowRepositoryWebhookLog

获取仓库下指定Webhook的指定日志详情

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/hooks/{{hook_id}}/logs/{{log_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --hook_id
    required    integer    path    **参数解释：**
     Webhook id。
  --log_id
    required    integer    path    **参数解释：**
     Webhook 日志id。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryWebhookLog/v4 --cli-profile=profileName --hook_id=1 --log_id=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    Webhook 日志id。
  web_hook_id
    integer    **参数解释：**
    Webhook id。
  trigger
    string    **参数解释：**
    触发类型。
  url
    string    **参数解释：**
    请求地址。
  response_status
    string    **参数解释：**
    响应状态，默认是响应码，如果webhook地址未返回或者其他异常情况，则记录为internal error
  execution_duration
    number    **参数解释：**
    响应耗时，单位是秒
  uuid
    string    **参数解释：**
    Webhook每次发送消息的时候，会在请求体中带上uuid字段，此处为该记录的uuid字段
  created_at
    string    **参数解释：**
    创建时间。
  updated_at
    string    **参数解释：**
    更新时间。
  request_headers
    object    **参数解释：**
    请求头，此处会将敏感信息如传递的token隐藏
  request_data
    object    **参数解释：**
    请求体，此处会将用户邮箱隐藏
  response_headers
    object    **参数解释：**
    响应头
  response_body
    object    **参数解释：**
    响应体
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2025-05-23T14:54:37.78+08:00",
  "execution_duration": 0.01,
  "id": 664135687,
  "request_data": {
    "object_kind": "push"
  },
  "request_headers": {
    "Content-Type": "application/json"
  },
  "response_body": "{\"result\": \"success\"}",
  "response_headers": {
    "Content-Length": 0
  },
  "response_status": "200",
  "trigger": "push_hooks",
  "updated_at": "2025-05-23T14:54:37.78+08:00",
  "url": "http://demo.com",
  "uuid": "161f36e5-fe6c-428d-9c17-1ce833f810e6",
  "web_hook_id": 990085
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
