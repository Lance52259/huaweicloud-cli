# ListRepositoryWebhookLogs

获取仓库下指定Webhook的日志列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/hooks/{{hook_id}}/logs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --hook_id
    required    integer    path    **参数解释：**
     Webhook id。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --created_after
    optional    string    query    **参数解释：**
    检索执行时间段的起始时间
  --created_before
    optional    string    query    **参数解释：**
    检索执行时间段的结束时间
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --uuid
    optional    string    query    **参数解释：**
    Webhook每次发送消息时会在请求体中带上uuid字段。uuid具有唯一性，合并请求相关的Webhook事件中的uuid会包含合并请求iid。此处可以使用完整的uuid或者合并请求iid。
    **约束限制：**
    可选。
    **取值范围：**
    字符串长度不少于1，不超过100。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListRepositoryWebhookLogs/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryWebhookLogs/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "hook_id": 1,
    "repository_id": 1
  },
  "query": {
    "created_after": "value",
    "created_before": "value",
    "limit": 1,
    "offset": 1,
    "uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListRepositoryWebhookLogs/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    Webhook 日志id。
  [N].web_hook_id
    integer    **参数解释：**
    Webhook id。
  [N].trigger
    string    **参数解释：**
    触发类型。
  [N].url
    string    **参数解释：**
    请求地址。
  [N].response_status
    string    **参数解释：**
    响应状态，默认是响应码，如果webhook地址未返回或者其他异常情况，则记录为internal error
  [N].execution_duration
    number    **参数解释：**
    响应耗时，单位是秒
  [N].uuid
    string    **参数解释：**
    Webhook每次发送消息的时候，会在请求体中带上uuid字段，此处为该记录的uuid字段
  [N].created_at
    string    **参数解释：**
    创建时间。
  [N].updated_at
    string    **参数解释：**
    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": "2025-05-23T14:54:37.78+08:00",
    "execution_duration": 0.01,
    "id": 664135687,
    "response_status": "200",
    "trigger": "push_hooks",
    "updated_at": "2025-05-23T14:54:37.78+08:00",
    "url": "http://demo.com",
    "uuid": "161f36e5-fe6c-428d-9c17-1ce833f810e6",
    "web_hook_id": 990085
  }
]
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
