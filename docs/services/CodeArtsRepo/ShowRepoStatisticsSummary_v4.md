# ShowRepoStatisticsSummary

获取仓库统计信息概览，包括仓库大小，分支数量，提交数量等。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/repository/stats/summary`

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
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowRepoStatisticsSummary/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  repo_name
    string    **参数解释：**
    仓库名称。
    **取值范围：**
    最小1个字节，最大200字节
    **默认取值：**
    不涉及。
  commit_count
    integer    **参数解释：**
    默认分支的提交数量。
    **取值范围：**
    最小0
    **默认取值：**
    0
  repo_size
    string    **参数解释：**
    仓库占用磁盘空间大小。
    **取值范围：**
    最小0
    **默认取值：**
    0
  last_commit_time
    string    **参数解释：**
    仓库最新的提交日期，格式yyyy-MM-dd'T'HH:mm:ssXXX,例：2025-10-30T08:27:43.000Z
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  code_lines
    integer    **参数解释：**
    默认分支的代码行数。
    **取值范围：**
    最小0
    **默认取值：**
    0。
  branch_count
    integer    **参数解释：**
    仓库分支数量
    **取值范围：**
    最小0
    **默认取值：**
    0
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branch_count": 74,
  "code_lines": 946,
  "commit_count": 139,
  "last_commit_time": "2025-10-22T01:58:30Z",
  "repo_name": "repo",
  "repo_size": "376 MB"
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
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
