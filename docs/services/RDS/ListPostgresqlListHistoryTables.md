# ListPostgresqlListHistoryTables

查询指定时间点可恢复的表(PostgreSQL)

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/{{database_name}}/instances/history/tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --database_name
    required    string    path    数据库引擎。支持的引擎如下，不区分大小写：postgresql
  --instance_ids.[N]
    required    array<string>    body    实例ID集合
  --restore_time
    required    integer    body    恢复时间点
  --database_name_like
    optional    string    body    数据库名，模糊查询
  --instance_name_like
    optional    string    body    实例名称，模糊查询
  --table_name_like
    optional    string    body    数据库表名，模糊查询
```

## 请求示例

1. 执行 `hcloud RDS ListPostgresqlListHistoryTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListPostgresqlListHistoryTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_name_like": "value",
    "instance_ids": [
      {}
    ],
    "instance_name_like": "value",
    "restore_time": 1,
    "table_name_like": "value"
  },
  "path": {
    "database_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListPostgresqlListHistoryTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "databases": [
        {
          "name": "db1",
          "schemas": [
            {
              "name": "public",
              "tables": [
                {
                  "name": "tb1"
                }
              ],
              "total_tables": 1
            },
            {
              "name": "schema1",
              "tables": [
                {
                  "name": "tb1"
                }
              ],
              "total_tables": 1
            }
          ],
          "total_tables": 2
        }
      ],
      "id": "70f639ffa8e343e1b7797c1705d4fe71in03",
      "name": "rds-e1c8",
      "total_tables": 2
    }
  ],
  "table_limit": 2000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
