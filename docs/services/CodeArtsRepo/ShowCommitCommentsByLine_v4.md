# ShowCommitCommentsByLine

获取代码页单个提交下文件的检视意见

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/commits/{{sha}}/comments-by-line`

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
    required    string    path    **参数解释：**
    提交ID。
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowCommitCommentsByLine/v4 --cli-profile=profileName --repository_id=1 --sha=value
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
