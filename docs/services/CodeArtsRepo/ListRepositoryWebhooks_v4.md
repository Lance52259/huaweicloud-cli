# ListRepositoryWebhooks

获取仓库下Webhook列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/hooks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --include_system
    optional    boolean    query    **参数解释：**
    是否包含系统webhook
    **取值范围：**
    - true，包含。
    - false，不包含。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListRepositoryWebhooks/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryWebhooks/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "include_system": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListRepositoryWebhooks/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<object>    **参数解释：**
    Webhook数据。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": "2024-10-15T22:30:24+08:00",
    "description": "代码检查",
    "id": 1,
    "merge_requests_events": false,
    "name": "代码检查",
    "note_events": false,
    "push_events": true,
    "push_events_branch_regex_filter": ".*",
    "tag_push_events": true,
    "token": "",
    "token_type": "X-Repo-Token",
    "updated_at": "2024-10-15T22:30:24+08:00",
    "url": "https://demo.com"
  },
  {
    "created_at": "2024-10-15T22:30:24+08:00",
    "description": "代码检查",
    "id": 2,
    "merge_requests_events": false,
    "name": "代码检查",
    "note_events": false,
    "push_events": true,
    "push_events_branch_regex_filter": ".*",
    "tag_push_events": true,
    "token": "************",
    "token_type": "X-Repo-Token",
    "updated_at": "2024-10-15T22:30:24+08:00",
    "url": "https://demo1.com"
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
