# ListPostgresqlDbUserPaginated

在指定实例中查询数据库用户列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET 02 /v3/{{project_id}}/instances/{{instance_id}}/db_user/detail`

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
    required    string    path    实例ID。
  --limit
    required    integer    query    每页数据条数。取值范围[1, 100]。
  --page
    required    integer    query    分页页码，从1开始。
```

## 请求示例

1. 执行 `hcloud RDS ListPostgresqlDbUserPaginated --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListPostgresqlDbUserPaginated --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "page": 1
  }
}
```

```bash
hcloud RDS ListPostgresqlDbUserPaginated --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 2,
  "users": [
    {
      "attributes": {
        "rolbypassrls": false,
        "rolcanlogin": true,
        "rolconnlimit": -1,
        "rolcreatedb": true,
        "rolcreaterole": true,
        "rolinherit": true,
        "rolreplication": true,
        "rolsuper": false
      },
      "comment": "comment",
      "memberof": [
        "pg_monitor",
        "pg_read_all_stats",
        "pg_stat_scan_tables"
      ],
      "name": "rds"
    },
    {
      "attributes": {
        "rolbypassrls": false,
        "rolcanlogin": true,
        "rolconnlimit": -1,
        "rolcreatedb": true,
        "rolcreaterole": true,
        "rolinherit": true,
        "rolreplication": true,
        "rolsuper": false
      },
      "comment": "comment",
      "memberof": [
        "pg_monitor",
        "pg_read_all_stats",
        "pg_stat_scan_tables"
      ],
      "name": "rds001"
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
