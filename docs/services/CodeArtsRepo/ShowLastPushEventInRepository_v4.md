# ShowLastPushEventInRepository

获取仓库最近推送事件

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/last-push-event`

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
hcloud CodeArtsRepo ShowLastPushEventInRepository/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ref
    string    **参数解释：**
    分支或者tag名称。
    **取值范围：**
    不涉及。
  created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  repository.id
    integer    **参数解释：**
    仓库ID。
    **取值范围：**
    不涉及。
  repository.name
    string    **参数解释：**
    仓库名称。
    **取值范围：**
    不涉及。
  repository.path
    string    **参数解释：**
    仓库路径。
    **取值范围：**
    不涉及。
  repository.path_with_namespace
    string    **参数解释：**
    仓库完整路径。
    **取值范围：**
    不涉及。
  repository.project_name
    string    **参数解释：**
    仓库所属项目名称。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2025-06-19T21:27:31+08:00",
  "ref": "master",
  "repository": {
    "id": 2112036131,
    "name": "ddddddddddd",
    "path": "ddddddddddd",
    "path_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f/test",
    "project_name": "kanban"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
