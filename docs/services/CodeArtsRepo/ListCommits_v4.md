# ListCommits

查看提交列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/commit-list`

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
  --author
    optional    string    query    代码作者名称
  --follow
    optional    boolean    query    为true时可以追踪文件移动、改名前后的提交记录
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --message
    optional    string    query    提交信息或者commit id
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by_date
    optional    boolean    query    是否按照时间降序排序
  --path
    optional    string    query    The file path
  --ref_name
    optional    string    query    分支/tag名
  --since
    optional    string    query    起始时间（不包含）
  --until
    optional    string    query    结束时间（不包含）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListCommits/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListCommits/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "author": "value",
    "follow": true,
    "limit": 1,
    "message": "value",
    "offset": 1,
    "order_by_date": true,
    "path": "value",
    "ref_name": "value",
    "since": "value",
    "until": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListCommits/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commits.[N]
    array<object>    commit相关信息
  date_title.[N].day
    string    时间（天）
  date_title.[N].commits_count
    integer    提交数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commits": [
    {
      "author_avatar_url": null,
      "author_email": null,
      "author_name": "****",
      "authored_date": "2025-06-27T01:52:33Z",
      "committed_date": "2025-06-27T01:52:33Z",
      "committer_avatar_url": null,
      "committer_email": null,
      "committer_name": "****",
      "created_at": "2025-06-27T01:52:33Z",
      "gpg_nick_name": null,
      "gpg_primary_key_id": "****",
      "gpg_tenant_name": null,
      "gpg_user_name": null,
      "id": "97b70c9e6e****ba981d19feaad61135",
      "message": "xx",
      "name": "****",
      "nick_name": null,
      "open_gpg_verified": true,
      "parent_ids": [
        "assdf"
      ],
      "relate_url": [
        {
          "related_id": "related_id_e8a2e829628e",
          "related_url": "related_url_cadb457b1b14"
        }
      ],
      "short_id": "97b70c9e",
      "tenant_name": null,
      "title": "****",
      "user_name": null,
      "verification_status": 1
    }
  ],
  "date_title": [
    {
      "commits_count": 2,
      "day": "2025-06-27T00:00:00Z"
    },
    {
      "commits_count": 1,
      "day": "2025-06-25T00:00:00Z"
    },
    {
      "commits_count": 2,
      "day": "2025-06-24T00:00:00Z"
    },
    {
      "commits_count": 4,
      "day": "2025-06-23T00:00:00Z"
    },
    {
      "commits_count": 2,
      "day": "2025-06-21T00:00:00Z"
    },
    {
      "commits_count": 2,
      "day": "2025-06-09T00:00:00Z"
    }
  ]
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
