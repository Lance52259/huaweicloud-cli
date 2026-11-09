# ShowDiffCommit

获取提交差异

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/commits/diff`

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
  --ignore_whitespace_change
    optional    boolean    query    **参数解释：**
    是否忽略空白数量更改。
    **取值范围：**
    - true，忽略空白数量的更改。
    - false，不会忽略空白数量的更改。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --not_statistic
    optional    boolean    query    **参数解释：**
    是否返回统计数量。
    **取值范围：**
    - true，不返回统计数量。
    - false，返回统计数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ShowDiffCommit/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowDiffCommit/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "ignore_whitespace_change": true,
    "limit": 1,
    "not_statistic": true,
    "offset": 1,
    "sha": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ShowDiffCommit/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    **取值范围：**
    不涉及。
  removed_lines
    integer    **参数解释：**
    删除行数。
    **取值范围：**
    不涉及。
  change_file_count
    integer    **参数解释：**
    更改文件数目。
    **取值范围：**
    不涉及。
  change_line_count
    integer    **参数解释：**
    更改行数。
    **取值范围：**
    不涉及。
  too_large
    boolean    **参数解释：**
    是否过大。
    **取值范围：**
    - true，大文件。
    - false，非大文件
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "added_lines": 0,
  "change_file_count": 0,
  "change_line_count": 0,
  "diff_refs": {
    "base_sha": "360fc59f6ed8e90b8fa52dd4d31e65d966dc763d",
    "head_sha": "d315e5f6dc66cdc7377dc65b14a835f153b6406c",
    "start_sha": "360fc59f6ed8e90b8fa52dd4d31e65d966dc763d"
  },
  "diffs": null,
  "removed_lines": 0,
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
