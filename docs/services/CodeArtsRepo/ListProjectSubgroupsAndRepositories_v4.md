# ListProjectSubgroupsAndRepositories

获取项目下的代码组和仓库列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/subgroups-and-repositories`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --archived
    optional    boolean    query    **参数解释：**
    是否归档
  --filter
    optional    integer    query    **参数解释：**
    检索条件，名称。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：**
    排序字段 id 唯一标识 name 名称 created_at 创建时间 updated_at 更新时间
  --sort
    optional    string    query    **参数解释：**
    排序顺序 asc顺序 desc逆序
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "archived": true,
    "filter": 1,
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].project_id
    string    **参数解释：**
    项目id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].project_name
    string    **参数解释：**
    项目名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].role_namecn
    string    **参数解释：**
    角色中文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].role_nameen
    string    **参数解释：**
    角色英文名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].full_name
    string    **参数解释：**
    全名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].full_path
    string    **参数解释：**
    全路径。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].updated_at_timestamp
    integer    **参数解释：**
    更新时间戳。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].star_time
    integer    **参数解释：**
    开始时间戳。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].starred
    boolean    **参数解释：**
    是否收藏。
  [N].develop_mode
    string    **参数解释：**
    开发模式，cr,"normal"。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].id
    integer    **参数解释：**
    仓库或者代码组id。
  [N].name
    string    **参数解释：**
    代码组或仓库名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].path
    string    **参数解释：**
    路径。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].group_level
    integer    **参数解释：**
    代码组层级。
  [N].description
    string    **参数解释：**
    代码组或仓库描述。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].subgroup_count
    integer    **参数解释：**
    子代码组数量。
  [N].project_count
    integer    **参数解释：**
    仓库数量。
  [N].group_role
    integer    **参数解释：**
    代码组角色。
  [N].group_members_count
    integer    **参数解释：**
    代码组成员数量。
  [N].descendant_type
    string    **参数解释：**
    资源类型 group,project。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].visibility_level
    integer    **参数解释：**
    可见性level 0(私有),20(公开)
  [N].visibility
    string    **参数解释：**
    可见性 private public。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].is_project_admin
    integer    **参数解释：**
    当前用户是否为项目创建者。
  [N].is_group_creator
    integer    **参数解释：**
    当前用户是否为代码组创建者。
  [N].is_repo_creator
    integer    **参数解释：**
    当前用户是否为仓库创建者。
  [N].role_show_flag
    integer    **参数解释：**
    角色展示标记。
  [N].uuid
    string    **参数解释：**
    仓库的uuid。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].forks_count
    integer    **参数解释：**
    fork数量。
  [N].is_kia
    boolean    **参数解释：**
    是否为kia。
  [N].is_owner
    boolean    **参数解释：**
    是否为所有者。
  [N].archived
    boolean    **参数解释：**
    是否为存档。
  [N].last_repository_updated_at
    string    **参数解释：**
    仓库的最后更新时间。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].open_merge_requests_count
    integer    **参数解释：**
    开启的mr数量。
  [N].all_merge_requests_count
    integer    **参数解释：**
    所有的mr数量。
  [N].project_role
    integer    **参数解释：**
    仓库角色。
  [N].project_members_count
    integer    **参数解释：**
    fork数量。
  [N].project_creator.id
    integer    **参数解释：**
    唯一标识id。
  [N].project_creator.name
    string    **参数解释：**
    名称。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].project_creator.username
    string    **参数解释：**
    iam_id。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].star_count
    integer    **参数解释：**
    fork数量。
  [N].tag_list.[N]
    array<string>    **参数解释：**
    tag列表。
  [N].http_url_to_repo
    string    **参数解释：**
    仓库的http url。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].ssh_url_to_repo
    string    **参数解释：**
    仓库的ssh url。
    **取值范围：**
    字符串长度不少于1，不超过1000。
  [N].status
    integer    **参数解释：**
    状态。
  [N].active_statistic.[N]
    array<integer>    **参数解释：**
    活跃统计。
  [N].security_tag
    string    **参数解释：**
    安全标签。
    **取值范围：**
    字符串长度不少于1，不超过1000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": "2025-06-03T22:45:31+08:00",
    "descendant_type": "Group",
    "description": null,
    "develop_mode": "normal",
    "full_name": "p_group3",
    "full_path": "p_group3",
    "group_level": 1,
    "group_members_count": 2,
    "group_role": 50,
    "id": 2111919928,
    "is_group_creator": 1,
    "is_project_admin": 1,
    "is_repo_creator": 0,
    "name": "p_group3",
    "path": "p_group3",
    "project_count": 0,
    "project_id": "c65b44ca43b04961860e728cb91acfc6",
    "project_name": "null,项目名称",
    "role_namecn": "项目管理员",
    "role_nameen": "project_admin",
    "role_show_flag": 6,
    "star_time": 1749955042000,
    "starred": false,
    "subgroup_count": 1,
    "updated_at_timestamp": 1748904331000,
    "visibility": "private",
    "visibility_level": 0
  }
]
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
