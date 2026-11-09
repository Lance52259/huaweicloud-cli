# ShowCommitStatistics

获取仓库指定分支的提交统计信息

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/commit-statistics`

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
hcloud CodeArtsRepo ShowCommitStatistics/v4 --cli-profile=profileName --repository_id=1 --branch_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commits.[N].author_name
    string    **参数解释：**
    作者名称。
  commits.[N].date
    string    **参数解释：**
    提交日期。
  commits.[N].nick_name
    string    **参数解释：**
    昵称。
  commits.[N].tenant_name
    string    **参数解释：**
    租户名。
  commits.[N].user_name
    string    **参数解释：**
    用户名。
  commits.[N].is_merge
    boolean    **参数解释：**
    是否通过merge合入。
    **取值范围：**
    - true，通过merge合入。
    - false，非通过merge合入。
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
  total
    integer    **参数解释：**
    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commits": [
    {
      "author_name": "author_name_f4f97c9250c2",
      "date": "2025-06-04T00:00:00Z",
      "is_merge": false,
      "nick_name": "nick_name_317740f50a66",
      "tenant_name": "tenant_name_11e88aeca457",
      "user_name": "user_name_7606b467e7c4"
    }
  ],
  "statistics": [
    {
      "add_lines": 0,
      "branch": "branch_571d7c4b3fe1",
      "commit_count": 0,
      "created_at": "2025-05-28T17:45:03+08:00",
      "delete_lines": 0,
      "id": 0,
      "project_id": 0,
      "updated_at": "2025-06-04T16:37:18+08:00",
      "user_name": "user_name_37e99c1492e0"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.00401008",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
