# ListMergeRequestChanges

获取合并请求文件变更列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/changes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --merge_request_iid
    required    integer    path    **参数解释：**
     合并请求 iid。
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --file_path
    required    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  --force_encode
    optional    boolean    query    **参数解释：**
    是否强制将文件内容转码为utf-8
    **约束限制 **
    - true, 强制将文件内容转码为utf-8。
    - false, 不强制将文件内容转码为utf-8。
  --from_diff_id
    optional    integer    query    **参数解释：**
    文件变更对比源版本id
  --ignore_whitespace_change
    optional    boolean    query    **参数解释：**
    是否忽略空白数量更改。
    **取值范围：**
    - true，忽略空白数量的更改。
    - false，不会忽略空白数量的更改。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --to_diff_id
    optional    integer    query    **参数解释：**
    文件变更对比目标版本id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListMergeRequestChanges/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestChanges/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "file_path": "value",
    "force_encode": true,
    "from_diff_id": 1,
    "ignore_whitespace_change": true,
    "limit": 1,
    "offset": 1,
    "to_diff_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListMergeRequestChanges/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].sha
    string    当前变更对应的目标版本commitId
  [N].change_count
    integer    变更文件数量
  [N].diff_refs.base_sha
    string    目标分支以及源分支的共同祖先commitId
  [N].diff_refs.head_sha
    string    源分支的最新commitId
  [N].diff_refs.start_sha
    string    目标分支的最新commitId
  [N].added_lines
    integer    新增行
  [N].removed_lines
    integer    删除行
  [N].changes.[N].file_path
    string    文件路径
  [N].changes.[N].old_path
    string    变更文件源分支路径
  [N].changes.[N].new_path
    string    变更文件目标分支路径
  [N].changes.[N].a_mode
    string    旧文件权限
  [N].changes.[N].b_mode
    string    新文件权限
  [N].changes.[N].mode_changed
    boolean    文件权限是否变更
  [N].changes.[N].file_type
    string    文件类型
  [N].changes.[N].new_file
    boolean    是否为新增文件
  [N].changes.[N].renamed_file
    boolean    是否为重命名文件
  [N].changes.[N].deleted_file
    boolean    是否为删除文件
  [N].changes.[N].diff
    string    变更文件内容
  [N].changes.[N].binary
    boolean    是否为二进制文件
  [N].changes.[N].too_large
    boolean    是否为大文件
  [N].changes.[N].collapsed
    boolean    是否折叠文件
  [N].changes.[N].added_lines
    integer    文件新增行
  [N].changes.[N].removed_lines
    integer    文件删除行
  [N].changes.[N].content_sha
    string    文件最新commitId
  [N].changes.[N].diff_refs.base_sha
    string    目标分支以及源分支的共同祖先commitId
  [N].changes.[N].diff_refs.head_sha
    string    源分支的最新commitId
  [N].changes.[N].diff_refs.start_sha
    string    目标分支的最新commitId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "added_lines": null,
  "author": {
    "email": "e2dd5152774149298b749e245523bc78@example.com",
    "id": 10311,
    "name": "repo_xuxu",
    "name_cn": "repo_xuxu",
    "nick_name": "repo_xx",
    "state": "active",
    "tenant_name": "example_name",
    "username": "e2dd5152774149298b749e245523bc78",
    "web_url": "https://example.com/e2dd5152774149298b749e245523bc78"
  },
  "change_count": 1,
  "changes": [
    {
      "a_mode": 33188,
      "added_lines": 1,
      "b_mode": 33188,
      "binary": false,
      "collapsed": false,
      "content_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
      "deleted_file": false,
      "diff": "@@ -1,3 +1,3 @@\\n-dev1111\\n+dev11112222222333\\n",
      "diff_refs": {
        "base_sha": "ee792e378901e39008c6cbdd5bf01b056ba56e9b",
        "head_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
        "start_sha": "283ae4a61aefac2c6c559544ca2af6d1a85ee02b"
      },
      "file_path": "dev",
      "file_type": "text_type",
      "mode_changed": false,
      "new_file": false,
      "new_path": "dev",
      "old_path": "dev",
      "removed_lines": 1,
      "renamed_file": false,
      "too_large": false
    }
  ],
  "create_at": "2025-02-18T15:20:50+08:00",
  "description": "merge \\\"dev\\\" into \\\"master\\\"\\n更新 dev",
  "diff_refs": {
    "base_sha": "ee792e378901e39008c6cbdd5bf01b056ba56e9b",
    "head_sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
    "start_sha": "283ae4a61aefac2c6c559544ca2af6d1a85ee02b"
  },
  "id": 61415,
  "removed_lines": null,
  "repository_id": 2111784689,
  "sha": "7817fb2d9d65e64389ce4cebc542aa2948f45da5",
  "source_branch": "dev",
  "state": "opened",
  "target_branch": "master",
  "title": "更新 dev",
  "update_at": "2025-02-26T14:45:45+08:00",
  "web_url": "https://example.com/yx_test_repo_yangxu00001/author_approval_test/merge_requests/12"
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
