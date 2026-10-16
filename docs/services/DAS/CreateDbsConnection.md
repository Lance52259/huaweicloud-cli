# CreateDbsConnection

DBS连接

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dbs-connection`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    body    数据库引擎类型，取值范围：mysql, sqlserver, postgresql, taurus, gaussdbv5, mongodb, ddm
  --instance_id
    required    string    body    实例ID，实例的唯一标识
  --is_save_password
    required    boolean    body    是否保存密码
  --network_type
    required    string    body    数据库来源类型，取值范围：rds, gaussdb, dds, ddm
  --password
    required    string    body    密码
  --username
    required    string    body    用户名
  --database_name
    optional    string    body    数据库名字
  --node_ids.[N]
    optional    array<string>    body    节点ID列表，实例节点的唯一标识
  --port
    optional    integer    body    端口，取值范围：[1,65536]
  --remarks
    optional    string    body    备注
  --sql_record_flag
    optional    boolean    body    SQL记录开关
```

## 请求示例

1. 执行 `hcloud DAS CreateDbsConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateDbsConnection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_name": "value",
    "engine_type": "value",
    "instance_id": "value",
    "is_save_password": true,
    "network_type": "value",
    "node_ids": [
      {}
    ],
    "password": "value",
    "port": 1,
    "remarks": "value",
    "sql_record_flag": true,
    "username": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateDbsConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connection_id
    string    连接ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
