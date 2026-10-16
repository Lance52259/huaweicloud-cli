# CreateRestoreTables

表级时间点恢复。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/backups/restore/tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --restore_tables.[N].database
    required    string    body    数据库名称。
  --restore_tables.[N].tables.[N].new_name
    required    string    body    恢复后表名。
  --restore_tables.[N].tables.[N].old_name
    required    string    body    恢复前表名。
  --restore_time
    required    string    body    备份时间点，时间戳格式。
  --last_table_info
    optional    string    body    是否是最新库表。默认为false。
    - true：是最新库表。
    - false：是恢复时间点库表。
```

## 请求示例

1. 执行 `hcloud GaussDB CreateRestoreTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateRestoreTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "last_table_info": "value",
    "restore_tables": [
      {
        "database": "value",
        "tables": [
          {
            "new_name": "value",
            "old_name": "value"
          }
        ]
      }
    ],
    "restore_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateRestoreTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "9c77973c-9332-4fbe-bb4d-b76760dbc9b2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
