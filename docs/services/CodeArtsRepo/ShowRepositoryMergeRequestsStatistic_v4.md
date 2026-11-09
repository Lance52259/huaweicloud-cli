# ShowRepositoryMergeRequestsStatistic

获取仓库合并请求统计数据

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/statistic`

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
  --iids
    required    string    query    **参数解释：**
    合并请求iid。
  --fields
    optional    string    query    **参数解释：**
    统计字段。
    **约束限制 **
    - commits_count，统计提交数
    - changed_files_count，文件变更数
    - notes_count， 检视意见数
    - changed_lines_count，代码变更行数
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepositoryMergeRequestsStatistic/v4 --cli-profile=profileName --repository_id=1 --iids=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    合并请求ID
  [N].iid
    integer    合并请求序号
  [N].title
    string    合并请求标题
  [N].state
    string    合并请求状态
  [N].commits_count
    integer    合并请求提交数
  [N].changed_files_count
    string    合并请求文件变数
  [N].notes_count.notes_count
    integer    检视意见总数
  [N].notes_count.unresolved_notes_count
    integer    未解决的检视意见数量
  [N].notes_count.already_resolved_count
    integer    已解决的检视意见数量
  [N].notes_count.need_resolved_count
    integer    需要解决的检视意见总数
  [N].changed_lines_count.added_lines
    integer    合并请求新增代码行数
  [N].changed_lines_count.removed_lines
    integer    合并请求删除代码行数
  [N].merge_error
    string    合并请求合入异常信息
  [N].json_merge_error
    object    合并请求合入异常信息
  [N].votes
    integer    合并请求评分数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "changed_files_count": "3",
  "changed_lines_count": 3,
  "commits_count": 3,
  "id": 47858,
  "iid": 1,
  "json_merge_error": null,
  "merge_error": null,
  "notes_count": 3,
  "state": "closed",
  "title": "新建文件 d",
  "votes": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CH.00405011",
  "error_msg": "错误请求"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
