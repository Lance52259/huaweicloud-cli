# ShowRefCompare

分支、tags、提交对比

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/compare`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsRepo ShowRefCompare/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowRefCompare/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsRepo ShowRefCompare/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
