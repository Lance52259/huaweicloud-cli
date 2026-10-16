# ListProgramProjects

查询项目空间下项目列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --limit
    optional    integer    query    条数，最小1条，最大100条,
  --offset
    optional    integer    query    偏移量，从0 开始
  --project_type
    optional    string    query    查询项目类型  scrum或xboard（看板）
  --search
    optional    string    query    模糊查询项目名称或者描述
```

## 请求示例

1. 执行 `hcloud ProjectMan ListProgramProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListProgramProjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "program_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "project_type": "value",
    "search": "value"
  }
}
```

```bash
hcloud ProjectMan ListProgramProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  projects.[N].project_num_id
    integer    devcloud项目的数字id
  projects.[N].project_id
    string    devcloud项目的32位id
  projects.[N].name
    string    项目名称
  projects.[N].description
    string    项目描述
  projects.[N].created_time
    integer    项目创建时间
  projects.[N].updated_time
    integer    项目更新时间
  projects.[N].project_code
    string    项目代号
  projects.[N].region
    string    区域region
  projects.[N].is_archived
    boolean    是否归档
  projects.[N].type
    string    项目类型
  projects.[N].creator.gender
    string    性别
  projects.[N].creator.user_id
    string    用户uuid
  projects.[N].creator.user_name
    string    用户名
  projects.[N].creator.nick_name
    string    昵称
  projects.[N].creator.domain_id
    string    租户uuid
  projects.[N].creator.domain_name
    string    租户名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
