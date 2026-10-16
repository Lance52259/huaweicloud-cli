# BatchRestorePostgreSqlTables

表级时间点恢复（PostgreSQL）

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/batch/restore/tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instances.[N].databases.[N].database
    optional    string    body    数据库名
  --instances.[N].databases.[N].schemas.[N].schema
    optional    string    body    模式信息
  --instances.[N].databases.[N].schemas.[N].tables.[N].new_name
    optional    string    body    恢复后表名
  --instances.[N].databases.[N].schemas.[N].tables.[N].old_name
    optional    string    body    恢复前表名
  --instances.[N].instance_id
    optional    string    body    实例ID
  --instances.[N].restore_time
    optional    integer    body    恢复时间
```

## 请求示例

1. 执行 `hcloud RDS BatchRestorePostgreSqlTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS BatchRestorePostgreSqlTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instances": [
      {
        "databases": [
          {
            "database": "value",
            "schemas": [
              {
                "schema": "value",
                "tables": [
                  {
                    "new_name": "value",
                    "old_name": "value"
                  }
                ]
              }
            ]
          }
        ],
        "instance_id": "value",
        "restore_time": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS BatchRestorePostgreSqlTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "restore_result": [
    {
      "instance_id": "df29b535eec64ee1b286bd2c62871a9cin03",
      "job_id": "749d6254-f4f0-4f72-aa32-876e220d2496"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
