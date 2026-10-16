# ListProjectSubgroupsAndRepositories

获取项目下的代码组和仓库列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/subgroups-and-repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
