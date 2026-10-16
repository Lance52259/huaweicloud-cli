# ListDbUsers

查询注册在DAS里的数据库用户列表，后续调用其他接口时(如查询实例会话列表接口)需要用到此接口返回的db_user_id。此接口不会返回数据库实例上的数据库用户对象。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/db-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --db_user_id
    optional    string    query    数据库用户ID。用户使用数据库账号与数据库建立的连接ID（数据库用户ID由注册数据库用户接口创建）。
  --db_username
    optional    string    query    数据库用户名称
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud DAS ListDbUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListDbUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_user_id": "value",
    "db_username": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DAS ListDbUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  db_users.[N].db_user_id
    string    数据库用户ID
  db_users.[N].db_username
    string    数据库用户名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_users": [
    {
      "db_user_id": "24c0c455-1f0e-448b-acb2-6e184b4ffcfa",
      "db_username": "root"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
