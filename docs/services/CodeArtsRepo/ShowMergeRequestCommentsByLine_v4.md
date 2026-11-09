# ShowMergeRequestCommentsByLine

获取合并请求文件变更页单个文件下的检视意见

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/comments-by-line`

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
  --base_sha
    optional    string    query    **参数解释：**
    合并请求中原分支与目标分支的共同基准点。
    **取值范围：**
    长度为40的sha1字符串。
  --head_sha
    optional    string    query    **参数解释：**
    合并请求中原分支指向的提交点。
    **取值范围：**
    长度为40的sha1字符串。
  --line
    optional    integer    query    **参数解释：**
    获取特定行的检视意见列表(新增、不变行使用右侧行号；删除行使用左侧行号)。
  --path
    optional    string    query    **参数解释：**
    文件路径。
    **取值范围：**
    字符串长度不少于1，不超过100000。
  --start_sha
    optional    string    query    **参数解释：**
    合并请求中，从共同基准点开始到原分支方向的第一个提交点。
    **取值范围：**
    长度为40的sha1字符串。
  --view
    optional    string    query    **参数解释：**
    是否只返回基础信息。
    **取值范围：**
    - basic，返回基础信息(建议)。
    - sample，额外返回代码片段等信息。
  --with_commit_comments
    optional    boolean    query    **参数解释：**
    是否返回在代码页签下加的评论。
    **取值范围：**
    - true，补充代码页签下的评论并返回。
    - false，不处理。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ShowMergeRequestCommentsByLine/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ShowMergeRequestCommentsByLine/v4 --skeleton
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
    "base_sha": "value",
    "head_sha": "value",
    "line": 1,
    "path": "value",
    "start_sha": "value",
    "view": "value",
    "with_commit_comments": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ShowMergeRequestCommentsByLine/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].new.[N].discussions.[N]
    array<object>    合并请求检视意见返回体
  [N].new.[N].line
    integer    **参数解释：**
    所在的行号。
  [N].new.[N].type
    string    **参数解释：**
    所在的行的类型。
    **取值范围：**
    old: 左侧删除行。
    new: 右侧新增行。
    unchanged-l: 左侧不变行。
    unchanged-r: 右侧不变行。
  [N].old.[N].discussions.[N]
    array<object>    合并请求检视意见返回体
  [N].old.[N].line
    integer    **参数解释：**
    所在的行号。
  [N].old.[N].type
    string    **参数解释：**
    所在的行的类型。
    **取值范围：**
    old: 左侧删除行。
    new: 右侧新增行。
    unchanged-l: 左侧不变行。
    unchanged-r: 右侧不变行。
  [N].path
    string    **参数解释：**
    文件名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"success"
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
