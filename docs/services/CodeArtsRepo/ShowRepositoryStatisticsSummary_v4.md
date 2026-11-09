# ShowRepositoryStatisticsSummary

获取仓库统计摘要

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/statistics-summary`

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
hcloud CodeArtsRepo ShowRepositoryStatisticsSummary/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  branches_count
    integer    **参数解释：**
    分支数量。
    **取值范围：**
    不涉及。
  commits_count
    integer    **参数解释：**
    提交数量。
    **取值范围：**
    不涉及。
  members_count
    integer    **参数解释：**
    成员数量。
  tags_count
    integer    **参数解释：**
    Tag数量。
    **取值范围：**
    不涉及。
  merge_request_count
    integer    **参数解释：**
    合并请求数量。
    **取值范围：**
    不涉及。
  note_count
    integer    **参数解释：**
    备注数量。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branches_count": 2,
  "commits_count": 8,
  "members_count": 8,
  "merge_request_count": 0,
  "note_count": 0,
  "tags_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
