# ShowCommitFileDiff

获取commit引入的指定文件的变更内容

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/commits/file-diff`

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
  --old_path
    optional    string    query    **参数解释：**
    改名之前的文件路径。
    **取值范围：**
    字符串长度不少于1，不超过100000。
  --path
    optional    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过100000。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ShowCommitFileDiff/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowCommitFileDiff/v4 --skeleton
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
    "old_path": "value",
    "path": "value",
    "sha": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ShowCommitFileDiff/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].old_path
    string    **参数解释：**
    旧文件名称。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  [N].new_path
    string    **参数解释：**
    新文件名称。
    **取值范围：**
    字符串长度不少于1，不超过10000。
  [N].a_mode
    string    **参数解释：**
    旧文件权限。
  [N].b_mode
    string    **参数解释：**
    新文件权限。
  [N].new_file
    boolean    **参数解释：**
    是否为新文件。
    **取值范围：**
    - true，新文件。
    - false，非新文件
  [N].renamed_file
    boolean    **参数解释：**
    是否为重命名文件。
    **取值范围：**
    - true，重命名文件。
    - false，非重命名文件
  [N].deleted_file
    boolean    **参数解释：**
    是否为被删除文件。
    **取值范围：**
    - true，被删除文件。
    - false，非被删除文件
  [N].diff
    string    **参数解释：**
    差异信息。
  [N].too_large
    boolean    **参数解释：**
    是否为大文件。
    **取值范围：**
    - true，大文件。
    - false，非大文件
  [N].added_lines
    integer    **参数解释：**
    增加行数。
  [N].removed_lines
    integer    **参数解释：**
    删除行数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "a_mode": "100644",
  "added_lines": 0,
  "b_mode": "0",
  "deleted_file": true,
  "diff": "@@ -1 +0,0 @@\\n-11\\n\\\\ No newline at end of file",
  "new_file": false,
  "new_path": "date2",
  "old_path": "date2",
  "removed_lines": 1,
  "renamed_file": false,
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
