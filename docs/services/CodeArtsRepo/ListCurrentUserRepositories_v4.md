# ListCurrentUserRepositories

获取当前登录用户仓库

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/user/repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
