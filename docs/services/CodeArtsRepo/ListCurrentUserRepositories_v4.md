# ListCurrentUserRepositories

获取当前登录用户仓库

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/user/repositories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --archived
    optional    boolean    query    **参数解释：**
    是否归档。
    **取值范围：**
    - true，归档。
    - false，未归档。
    **约束限制：**
    不涉及。
    **默认取值：**
    false。
  --include_abnormal
    optional    boolean    query    **参数解释：**
    包含异常状态的仓库。
    **取值范围：**
    - true，筛选包含异常状态的仓库。
    - false，不筛选。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --membership
    optional    boolean    query    **参数解释：**
    参与的仓库（有仓库成员身份）。
    **取值范围：**
    - true，筛选我参与的仓库。
    - false，不筛选。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序字段。
    **取值范围：**
    - created_at，创建时间。
    - updated_at，更新时间。
    **约束限制：**
    不涉及。
    **默认取值：**
    created_at。
  --search
    optional    string    query    **参数解释：**
    仓库搜索。
    **取值范围：**
    1-512。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --sort
    optional    string    query    **参数解释：**
    排序字段。
    **取值范围：**
    - asc，升序。
    - desc，逆序。
    **约束限制：**
    不涉及。
    **默认取值：**
    desc。
  --starred
    optional    boolean    query    **参数解释：**
    关注的仓库。
    **取值范围：**
    - true，关注。
    - false，未关注。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --user_created
    optional    boolean    query    **参数解释：**
    创建的仓库。
    **取值范围：**
    - true，筛选我创建的仓库。
    - false，不筛选。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "archived": true,
    "include_abnormal": true,
    "limit": 1,
    "membership": true,
    "offset": 1,
    "order_by": "value",
    "search": "value",
    "sort": "value",
    "starred": true,
    "user_created": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    仓库ID
    **约束限制：**
    不涉及。
  [N].name
    string    **参数解释：**
    仓库名称。
    **约束限制：**
    不涉及。
  [N].namespace
    string    **参数解释：**
    命名空间。
    **约束限制：**
    不涉及。
  [N].path
    string    **参数解释：**
    仓库路径。
    **约束限制：**
    不涉及。
  [N].develop_mode
    string    **参数解释：**
    开发模式。
    **约束限制：**
    不涉及。
  [N].visibility
    string    **参数解释：**
    可见性。
    **约束限制：**
    不涉及。
  [N].security
    string    **参数解释：**
    安全级别。
    **约束限制：**
    不涉及。
  [N].star_count
    integer    **参数解释：**
    关注数。
    **约束限制：**
    不涉及。
  [N].forks_count
    integer    **参数解释：**
    Fork数。
    **约束限制：**
    不涉及。
  [N].open_issues_count
    integer    **参数解释：**
    开放的问题数。
    **约束限制：**
    不涉及。
  [N].open_merge_requests_count
    integer    **参数解释：**
    开放的合并请求数。
    **约束限制：**
    不涉及。
  [N].starred
    boolean    **参数解释：**
    是否已关注。
    **约束限制：**
    不涉及。
  [N].name_with_namespace
    string    **参数解释：**
    包含命名空间的仓库名称。
    **约束限制：**
    不涉及。
  [N].last_activity_at
    string    **参数解释：**
    最后活跃时间。
    **约束限制：**
    不涉及。
  [N].forked_from_repository.name_with_namespace
    string    **参数解释：**
    带命名空间的仓库名称。
    **约束限制：**
    不涉及。
  [N].forked_from_repository.path_with_namespace
    string    **参数解释：**
    带命名空间的仓库路径。
    **约束限制：**
    不涉及。
  [N].forked_from_repository.name
    string    **参数解释：**
    仓库名称。
    **约束限制：**
    不涉及。
  [N].forked_from_repository.namespace
    string    **参数解释：**
    命名空间。
    **约束限制：**
    不涉及。
  [N].forked_from_repository.id
    integer    **参数解释：**
    仓库ID
    **约束限制：**
    不涉及。
  [N].forked_from_repository.project_id
    string    **参数解释：**
    产品ID。
    **约束限制：**
    不涉及。
  [N].forked_from_repository.project_name
    string    **参数解释：**
    产品名称。
    **约束限制：**
    不涉及。
  [N].permissions
    integer    **参数解释：**
    权限。
    **约束限制：**
    不涉及。
  [N].archived
    boolean    **参数解释：**
    是否归档。
    **约束限制：**
    不涉及。
  [N].member_count
    integer    **参数解释：**
    成员数。
    **约束限制：**
    不涉及。
  [N].uuid
    string    **参数解释：**
    仓库唯一标识符。
    **约束限制：**
    不涉及。
  [N].description
    string    **参数解释：**
    仓库描述。
    **约束限制：**
    不涉及。
  [N].last_repository_updated_at
    string    **参数解释：**
    最后更新时间。
    **约束限制：**
    不涉及。
  [N].ssh_url_to_repo
    string    **参数解释：**
    SSH仓库URL。
    **约束限制：**
    不涉及。
  [N].http_url_to_repo
    string    **参数解释：**
    HTTP仓库URL。
    **约束限制：**
    不涉及。
  [N].status
    string    **参数解释：**
    仓库状态。
    **约束限制：**
    不涉及。
  [N].active_statistic.[N]
    array<integer>    **参数解释：**
    活跃统计。
    **约束限制：**
    不涉及。
  [N].project_name
    string    **参数解释：**
    项目名称。
    **约束限制：**
    不涉及。
  [N].project_id
    string    **参数解释：**
    项目ID。
    **约束限制：**
    不涉及。
  [N].project_is_delete
    boolean    **参数解释：**
    项目是否删除。
    **约束限制：**
    不涉及。
  [N].creator_id
    integer    **参数解释：**
    创建者ID
    **约束限制：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "active_statistic": [
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      2,
      0
    ],
    "archived": false,
    "creator_id": 1,
    "description": "",
    "develop_mode": "normal",
    "forked_from_repository": {},
    "forks_count": 0,
    "http_url_to_repo": "https://repo.com/80ffa3ec7a6d4ba9ba33aaddce828d26/G001/GPublic01.git",
    "id": 2112036156,
    "last_activity_at": "2025-06-19T19:30:41+08:00",
    "last_repository_updated_at": "2025-06-19T19:30:41+08:00",
    "member_count": 4,
    "name": "GPublic01",
    "name_with_namespace": "80ffa3ec7a6d4ba9ba33aaddce828d26 / G001 / GPublic01",
    "namespace": "80ffa3ec7a6d4ba9ba33aaddce828d26/G001/GPublic01",
    "open_merge_requests_count": 0,
    "path": "GPublic01",
    "permissions": 50,
    "project_id": "80ffa3ec7a6d4ba9ba33aaddce828d26",
    "project_is_delete": false,
    "project_name": "sec_cz_test",
    "security": "internal",
    "ssh_url_to_repo": "git@repo.com:80ffa3ec7a6d4ba9ba33aaddce828d26/G001/GPublic01.git",
    "star_count": 0,
    "starred": false,
    "status": "0",
    "uuid": "589234dcfd5f4dbfa3dd365c80dd035f",
    "visibility": "private"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
