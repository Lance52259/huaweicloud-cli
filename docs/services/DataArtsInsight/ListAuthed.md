# ListAuthed

协同授权列表

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/authorization/cooperate-authorization/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --auth_level
    optional    string    query    授权主体级别。
    •	user：用户
    •	group：用户组
  --auth_name
    optional    string    query    授权主体名称
  --filter_authed
    optional    boolean    query    是否过滤已经授权的实体，默认true，仅显示授权用户和用户组信息。
    预留字段。
  --limit
    optional    integer    query    分页大小
  --offset
    optional    integer    query    偏移量
  --resource_id
    optional    string    query    资源ID。
  --resource_type
    optional    string    query    资源类型：
    •	datasource：数据源
    •	dataset：数据集
    •	dashboard：仪表板
    •	screen：大屏
  --sort_dir
    optional    string    query    asc: 升序， desc: 降序
```

## 请求示例

1. 执行 `hcloud DataArtsInsight ListAuthed --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight ListAuthed --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "auth_level": "value",
    "auth_name": "value",
    "filter_authed": true,
    "limit": 1,
    "offset": 1,
    "resource_id": "value",
    "resource_type": "value",
    "sort_dir": "value"
  }
}
```

```bash
hcloud DataArtsInsight ListAuthed --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_data.[N].auth_id
    string    授权主体id
  page_data.[N].auth_level
    string    授权主体级别。 user, group
  page_data.[N].auth_name
    string    授权主体名称
  page_data.[N].authed
    boolean    是否已授权
  page_data.[N].authority
    string    权限点， edit, export, use, read
  page_data.[N].create_date
    integer    创建时间
  page_data.[N].create_user
    string    创建人id
  page_data.[N].create_user_name
    string    创建人姓名
  page_data.[N].id
    string    id
  page_data.[N].is_owner
    boolean    是否是资源拥有者
  page_data.[N].resource_id
    string    资源id
  page_data.[N].resource_type
    string    资源类型，目前有datasource, dataset, dashboard, screen
  page_data.[N].sort
    integer    排序字段
  page_data.[N].update_date
    integer    修改时间
  page_data.[N].update_user
    string    修改人id
  page_data.[N].update_user_name
    string    修改人姓名
  count
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2147483647,
  "page_data": [
    {
      "auth_id": "xxxxf45cea249a2aa648a20e46xxxx",
      "auth_level": "user",
      "auth_name": "xxxxxx",
      "authed": true,
      "authority": "edit",
      "create_date": 1690593374608,
      "create_user": "xxxxxf45cea249a2aa648a20e46xxxxx",
      "create_user_name": "xxxxxx",
      "id": "73281a3b-a828-494a-bb0d-e88c688a5e81",
      "is_owner": true,
      "resource_id": "e3158b30-30bc-495a-b0d8-59e66e1xxxxx",
      "resource_type": "dashboard",
      "sort": 4,
      "update_date": 1690593374608,
      "update_user": "558def45cea249a2aa648a20e46xxxxx",
      "update_user_name": "xxxxx"
    },
    {
      "auth_id": "xxxxf45cea249a2aa648a20e46xxxx",
      "auth_level": "user",
      "auth_name": "xxxxxx",
      "authed": true,
      "authority": "edit",
      "create_date": 1690593374608,
      "create_user": "xxxxxf45cea249a2aa648a20e46xxxxx",
      "create_user_name": "xxxxxx",
      "id": "73281a3b-a828-494a-bb0d-e88c688a5e81",
      "is_owner": true,
      "resource_id": "e3158b30-30bc-495a-b0d8-59e66e1xxxxx",
      "resource_type": "dashboard",
      "sort": 4,
      "update_date": 1690593374608,
      "update_user": "558def45cea249a2aa648a20e46xxxxx",
      "update_user_name": "xxxxx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
