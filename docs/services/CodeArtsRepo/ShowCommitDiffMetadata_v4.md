# ShowCommitDiffMetadata

获取commit引入的文件变更元数据

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/commits/diff-metadata`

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
  --sha
    required    string    query    **参数解释：**
    分支名、tag名、提交ID。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowCommitDiffMetadata/v4 --cli-profile=profileName --repository_id=1 --sha=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  diffs.[N].old_path
    string    旧文件
  diffs.[N].new_path
    string    新文件
  diffs.[N].a_mode
    string    旧文件类型
  diffs.[N].b_mode
    string    新文件类型
  diffs.[N].file_path
    string    文件路径
  diffs.[N].new_file
    boolean    是否新增
  diffs.[N].file_type
    string    文件类型
  diffs.[N].renamed_file
    boolean    是否重命名
  diffs.[N].deleted_file
    boolean    是否删除文件
  diffs.[N].diff
    string    比较结果
  diffs.[N].binary
    boolean    是否二进制
  diffs.[N].too_large
    boolean    是否过大
  diffs.[N].collapsed
    boolean    是否折叠
  diffs.[N].line_count.[N]
    array<integer>    行数
  diffs.[N].added_lines
    integer    增加行数
  diffs.[N].removed_lines
    integer    删除行数
  diff_refs.base_sha
    string    **参数解释：**
    目标分支的基准提交哈希。
    **取值范围：**
    不涉及。
  diff_refs.head_sha
    string    **参数解释：**
    源分支的最新提交哈希。
    **取值范围：**
    不涉及。
  diff_refs.start_sha
    string    **参数解释：**
    合并请求开始时的提交哈希，通常与base_sha相同。
    **取值范围：**
    不涉及。
  added_lines
    integer    **参数解释：**
    增加行数。
  removed_lines
    integer    **参数解释：**
    删除行数。
  change_file_count
    integer    **参数解释：**
    修改文件数量。
  change_line_count
    integer    **参数解释：**
    改变行数数量。
  too_large
    boolean    **参数解释：**
    是否为大文件。
    **取值范围：**
    - true，大文件。
    - false，非大文件
  blob_id
    string    **参数解释：**
    blob文件ID。
    **约束限制：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "added_lines": 0,
  "change_file_count": 1,
  "change_line_count": 1,
  "diff_refs": null,
  "diffs": [
    {
      "a_mode": "100644",
      "added_lines": 0,
      "b_mode": "0",
      "binary": null,
      "blob_id": null,
      "collapsed": null,
      "deleted_file": false,
      "diff": null,
      "file_path": "test",
      "file_type": null,
      "line_count": null,
      "new_file": true,
      "new_path": "date2",
      "old_path": "date2",
      "removed_lines": 1,
      "renamed_file": false,
      "too_large": null
    }
  ],
  "removed_lines": 1,
  "too_large": false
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
