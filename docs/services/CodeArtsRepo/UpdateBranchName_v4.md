# UpdateBranchName

分支重命名。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/repository/branch`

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
  --new_branch
    required    string    body    **参数解释：**
    新分支名称。
     **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
     **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    不涉及。
  --old_branch
    required    string    body    **参数解释：**
    基于分支名称。
     **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
     **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsRepo UpdateBranchName/v4 --cli-profile=profileName --repository_id=1 --new_branch=value --old_branch=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  old_branch_name
    string    **参数解释：**
    旧分支名称。
     **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
     **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    不涉及。
  old_branch_commit_id
    string    **参数解释：**
    旧分支最新提交ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  new_branch_name
    string    **参数解释：**
    新分支名称。
     **约束限制：**
    不支持以 - . refs/heads/ refs/remotes/ 开头，不支持空格 [ \ < ~ ^ : ? * ! ( ) ' " | 等特殊字符，不支持以. / .lock结尾。
     **取值范围：**
    字符串长度不少于1，不超过200。
    **默认取值：**
    不涉及。
  new_branch_commit_id
    string    **参数解释：**
    新分支最新提交ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "new_branch_commit_id": "11526aa1624f5f173b85673010b4c249bb5756a5",
  "new_branch_name": "123test",
  "old_branch_commit_id": "11526aa1624f5f173b85673010b4c249bb5756a5",
  "old_branch_name": "123"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permission and try again."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
