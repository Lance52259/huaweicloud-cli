# ShowRepoLastStatistics

获取仓库最近的提交统计信息，其中按人员统计记录最多统计按创建时间降序的前100条数据。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/stats/last-statistics`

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
  --branch_name
    required    string    query    **参数解释：**
    分支名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串长度不少于1，不超过2000。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepoLastStatistics/v4 --cli-profile=profileName --repository_id=1 --branch_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  event.id
    integer    **参数解释：**
    统计ID。
    **默认取值：**
    不涉及。
  event.user_id
    integer    **参数解释：**
    用户ID。
    **默认取值：**
    不涉及。
  event.project_id
    integer    **参数解释：**
    仓库ID。
    **默认取值：**
    不涉及。
  event.branch
    string    **参数解释：**
    分支名。
    **取值范围：**
    最小1个字节，最大200字节
    **默认取值：**
    不涉及。
  event.status
    string    **参数解释：**
    统计状态。
    **默认取值：**
    0
  event.stat_date
    string    **参数解释：**
    统计时间。
  event.created_at
    string    **参数解释：**
    统计创建时间。
  event.updated_at
    string    **参数解释：**
    统计更新时间。
  total
    integer    **参数解释：**
    统计信息数量
    **取值范围：**
    最小0
    **默认取值：**
    0
  statistics.[N].id
    integer    **参数解释：**
    统计ID。
  statistics.[N].project_id
    integer    **参数解释：**
    仓库ID。
  statistics.[N].branch
    string    **参数解释：**
    分支名。
    **取值范围：**
    最小1个字节，最大200字节
  statistics.[N].user_name
    string    用户名
  statistics.[N].add_lines
    integer    **参数解释：**
    增加行数。
  statistics.[N].delete_lines
    integer    **参数解释：**
    删除行数。
  statistics.[N].commit_count
    integer    **参数解释：**
    总的提交数量。
  statistics.[N].created_at
    string    **参数解释：**
    最早提交时间。
  statistics.[N].updated_at
    string    **参数解释：**
    最新更新时间。
  codelines.[N].additions
    integer    **参数解释：**
    增加行数。
    **取值范围：**
    最小0
    **默认取值：**
    0
  codelines.[N].deletions
    integer    **参数解释：**
    删除行数。
    **取值范围：**
    最小0
    **默认取值：**
    0
  codelines.[N].date
    string    **参数解释：**
    日期，格式'yyyyMMdd',举例：20251030。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  count
    integer    **参数解释：**
    分支提交总数。
    **取值范围：**
    最小0
    **默认取值：**
    0
  all_branch_commits_count
    integer    **参数解释：**
    仓库提交总数。
    **取值范围：**
    最小0
    **默认取值：**
    0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_branch_commits_count": 158,
  "codelines": [
    {
      "additions": 742,
      "date": "20251022",
      "deletions": 0
    },
    {
      "additions": 4,
      "date": "20251015",
      "deletions": 20
    }
  ],
  "count": 139,
  "event": {
    "branch": "master",
    "created_at": "2025-09-26T11:22:01+08:00",
    "id": 0,
    "project_id": 0,
    "stat_date": "20250926",
    "status": "finished",
    "updated_at": "2025-09-26T11:22:01+08:00",
    "user_id": 0
  },
  "statistics": [
    {
      "add_lines": 1035,
      "branch": "master",
      "commit_count": 120,
      "created_at": "2025-09-26T11:22:02+08:00",
      "delete_lines": 77,
      "id": 1,
      "project_id": 0,
      "updated_at": "2025-10-22T09:58:36+08:00",
      "user_name": "xx"
    },
    {
      "add_lines": 4,
      "branch": "master",
      "commit_count": 8,
      "created_at": "2025-09-26T11:22:02+08:00",
      "delete_lines": 23,
      "id": 2,
      "project_id": 0,
      "updated_at": "2025-10-15T14:38:33+08:00",
      "user_name": "aa"
    }
  ],
  "total": 2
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
