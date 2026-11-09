# ShowRefCompare

分支、tags、提交对比

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/compare`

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
  --from
    required    string    query    **参数解释：**
    要开始比较的分支名称、标签名称或者commitid。
    **取值范围：**
    字符串长度不少于1，不超过100000。
  --to
    required    string    query    **参数解释：**
    要停止比较的分支名称、标签名称或者commitid。
    **取值范围：**
    字符串长度不少于1，不超过100000。
  --additional_fields
    optional    string    query    **参数解释：**
    根据给定的参数返回不同的结果。
    **取值范围：**
    - change_lines，变更行数。
  --compare_type
    optional    string    query    **参数解释：**
    对比类型。
    **取值范围：**
    - branch，分支。
    - commit，提交。
    - tag，标签。
  --file_path
    optional    string    query    **参数解释：**
    根据给定的文件路径返回不同的结果。如果文件已重命名，则file_path应包括old_path和new_path，如“file_path=old_path,new_path”。
    **取值范围：**
    字符串长度不少于1，不超过100000。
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
  --only_count
    optional    boolean    query    **参数解释：**
    是否仅返回带有提交计数和diffs计数的结果。
    **取值范围：**
    - true，仅返回带有提交计数和diffs计数的结果。
    - false，按照compare_view参数返回结果信息。
  --straight
    optional    boolean    query    **参数解释：**
    比较方法。
    **取值范围：**
    - true，用于`from`和`to`之间的直接比较(`from`..`to`)。
    - false，使用merge base进行比较(`from`...`to`)。
  --target_id
    optional    integer    query    **参数解释：**
    合并请求的目标仓库，默认为仓库ID。
  --view
    optional    string    query    **参数解释：**
    是否忽略空白数量更改。
    **取值范围：**
    - count，数量。
    - commits，提交信息。
    - diffs，差异信息。
    - files，文件信息。
    - commits,diffs，提交信息和差异信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ShowRefCompare/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowRefCompare/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "additional_fields": "value",
    "compare_type": "value",
    "file_path": "value",
    "from": "value",
    "ignore_whitespace_change": true,
    "limit": 1,
    "offset": 1,
    "only_count": true,
    "straight": true,
    "target_id": 1,
    "to": "value",
    "view": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ShowRefCompare/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  commit.id
    string    id
  commit.message
    string    消息
  commit.parent_ids.[N]
    array<string>    父节点提交ID
  commit.authored_date
    string    创建该分支的时间
  commit.author_name
    string    创建者名称
  commit.author_email
    string    创建者邮箱
  commit.committed_date
    string    代码提交的日期和时间
  commit.committer_name
    string    提交者名称
  commit.committer_email
    string    提交者邮箱
  commit.open_gpg_verified
    boolean    是否打开gpg校验
  commit.verification_status
    integer    验证状态
  commit.gpg_primary_key_id
    string    GPG公钥的标识符
  commit.name
    string    用户名
  commit.gpg_nick_name
    string    昵称
  commit.gpg_tenant_name
    string    租户名
  commit.gpg_user_name
    string    特定GPG用户相关的信息
  commit.short_id
    string    短id
  commit.created_at
    string    创建时间
  commit.title
    string    标题
  commit.author_avatar_url
    string    author_avatar_url
  commit.committer_avatar_url
    string    committer_avatar_url
  commit.relate_url.[N].related_id
    string    关联工作项ID
  commit.relate_url.[N].related_url
    string    关联工作URL
  commit.nick_name
    string    标题
  commit.tenant_name
    string    tenant_name
  commit.user_name
    string    用户名
  commit.author_id
    integer    作者id
  commits.[N]
    array<object>    commit相关信息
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
  diffs_files.[N].old_path
    string    旧文件
  diffs_files.[N].new_path
    string    新文件
  diffs_files.[N].a_mode
    string    旧文件类型
  diffs_files.[N].b_mode
    string    新文件类型
  diffs_files.[N].file_path
    string    文件路径
  diffs_files.[N].new_file
    boolean    是否新增
  diffs_files.[N].file_type
    string    文件类型
  diffs_files.[N].renamed_file
    boolean    是否重命名
  diffs_files.[N].deleted_file
    boolean    是否删除文件
  diffs_files.[N].diff
    string    比较结果
  diffs_files.[N].binary
    boolean    是否二进制
  diffs_files.[N].too_large
    boolean    是否过大
  diffs_files.[N].collapsed
    boolean    是否折叠
  diffs_files.[N].line_count.[N]
    array<integer>    行数
  diffs_files.[N].added_lines
    integer    增加行数
  diffs_files.[N].removed_lines
    integer    删除行数
  compare_timeout
    boolean    是否超时
  compare_same_ref
    boolean    是否相同
  conflict_files.[N].old_path
    string    旧文件
  conflict_files.[N].new_path
    string    新文件
  added_lines
    integer    增加行数
  removed_lines
    integer    删除行数
  commits_count
    integer    提交数量
  diffs_count
    integer    文件变更数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "added_lines": 2,
  "commit": {
    "author_avatar_url": "https://test",
    "author_email": "test@example.com",
    "author_name": "test",
    "authored_date": "2024-10-25T09:28:10Z",
    "committed_date": "2024-10-25T09:28:10Z",
    "committer_avatar_url": "https://test",
    "committer_email": "test@example.com",
    "committer_name": "test_name",
    "created_at": "2024-10-25T09:28:10Z",
    "gpg_primary_key_id": "",
    "id": "1690246aeae929d672740fc4951db94ae635e493",
    "message": "mysql连接\\n\\nChange-Id: I06d0995d1362beff8ed530",
    "open_gpg_verified": null,
    "parent_ids": "[test01,test02]",
    "relate_url": null,
    "short_id": "123",
    "title": "test测试",
    "verification_status": 0
  },
  "commits": null,
  "commits_count": 2,
  "compare_same_ref": null,
  "compare_timeout": null,
  "conflict_files": null,
  "diffs": null,
  "diffs_count": 2,
  "diffs_files": null,
  "removed_lines": 2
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
