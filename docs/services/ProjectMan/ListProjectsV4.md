# ListProjectsV4

查询项目列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    query    条数 最小1条,最大1000
  --offset
    required    integer    query    偏移量 从0开始
  --archive
    optional    string    query    是否归档 true已归档|false未归档
  --project_type
    optional    string    query    项目类型 scrum|xboard
  --query_type
    optional    string    query    默认返回当前用户参与的项目列表,domain_projects租户下的所有项目列表,absent返回当前用户未参与的租户项目列表
  --search
    optional    string    query    模糊查询项目名称或描述,不支持通配符等高级查询
  --sort
    optional    string    query    排序条件 默认创建时间降序(name|created_on)(asc|desc)
```

## 请求示例

1. 执行 `hcloud ProjectMan ListProjectsV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListProjectsV4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "archive": "value",
    "limit": 1,
    "offset": 1,
    "project_type": "value",
    "query_type": "value",
    "search": "value",
    "sort": "value"
  }
}
```

```bash
hcloud ProjectMan ListProjectsV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  projects.[N].project_num_id
    integer    项目numId
  projects.[N].project_id
    string    项目uuid
  projects.[N].project_name
    string    项目名称
  projects.[N].description
    string    项目描述
  projects.[N].created_time
    integer    项目创建时间
  projects.[N].updated_time
    integer    项目更新时间
  projects.[N].project_type
    string    项目类型
  projects.[N].creator.user_num_id
    integer    创建人numId
  projects.[N].creator.user_id
    string    创建人id
  projects.[N].creator.user_name
    string    创建人姓名
  projects.[N].creator.domain_id
    string    创建人租户id
  projects.[N].creator.domain_name
    string    创建人租户名称
  projects.[N].creator.nick_name
    string    创建人租户昵称
  total
    integer    项目总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"projects\": [\n    {\n      \"project_num_id\": 3183801,\n      \"project_id\": \"41bd3eab86544863b8fc92ffcd35e3c8\",\n      \"project_name\": \"aaa\",\n      \"description\": \"demo\",\n      \"created_time\": 1576114296000,\n      \"updated_time\": 1576114296000,\n      \"project_type\": \"xboard\",\n      \"creator\": {\n        \"user_num_id\": 4097,\n        \"user_id\": \"c4bd39f0573a436589714bedbcca8536\",\n        \"user_name\": \"mobile_user\",\n        \"domain_id\": \"2489d8cbba804db8bcd35384685ff3ac\",\n        \"domain_name\": \"mobile_user\",\n        \"nick_name\": \"Tom.M.Riddle\"\n      }\n    }\n  ],\n  \"total\": 10\n}"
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
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
