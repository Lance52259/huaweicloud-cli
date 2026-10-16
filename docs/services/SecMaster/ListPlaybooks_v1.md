# ListPlaybooks

查询剧本列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --limit
    required    integer    query    分页查询参数，用于指定一次查询最多的结果数，从1开始
  --offset
    required    integer    query    分页查询参数。用于指定查询结果的起始位置，从0开始
  --dataclass_name
    optional    string    query    数据类名称
  --description
    optional    string    query    剧本描述
  --enabled
    optional    boolean    query    是否启用
  --name
    optional    string    query    剧本名称
  --search_txt
    optional    string    query    搜索关键字
```

## 请求示例

1. 执行 `hcloud SecMaster ListPlaybooks/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListPlaybooks/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "dataclass_name": "value",
    "description": "value",
    "enabled": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "search_txt": "value"
  }
}
```

```bash
hcloud SecMaster ListPlaybooks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    响应消息信息
  total
    integer    总条数
  size
    integer    分页查询数据大小
  page
    integer    当前页码
  data.[N].id
    string    剧本ID
  data.[N].name
    string    剧本名称
  data.[N].description
    string    描述信息
  data.[N].create_time
    string    剧本创建时间
  data.[N].update_time
    string    剧本更新时间
  data.[N].project_id
    string    项目ID
  data.[N].version_id
    string    剧本版本ID
  data.[N].enabled
    boolean    是否启用
  data.[N].workspace_id
    string    工作空间ID
  data.[N].approve_role
    string    审核用户角色
  data.[N].user_role
    string    用户角色
  data.[N].edit_role
    string    编辑用户角色
  data.[N].owner_id
    string    所有者ID
  data.[N].version
    string    版本号
  data.[N].dataclass_name
    string    数据类名称
  data.[N].dataclass_id
    string    数据类ID
  data.[N].unaudited_version_id
    string    待审核剧本版本ID
  data.[N].reject_version_id
    string    已驳回剧本版本ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": [
    {
      "approve_role": "approve",
      "create_time": "2021-01-30T23:00:00Z+0800",
      "dataclass_id": "string",
      "dataclass_name": "string",
      "description": "This is a description.",
      "edit_role": "editor",
      "enabled": true,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "name": "name",
      "owner_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "reject_version_id": "string",
      "unaudited_version_id": "string",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "user_role": "string",
      "version": "v1.1.1",
      "version_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "workspace_id": "string"
    }
  ],
  "page": 10,
  "total": 41
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
