# ShowRestoreTables

查询表级时间点恢复可选表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups/restore/tables`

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
  --last_table_info
    required    string    query    是否是最新库表。
    - true：是最新库表。
    - false：是恢复时间点库表。
  --restore_time
    required    string    query    备份时间点，时间戳格式。
    
    通过[查询可恢复时间段](https://support.huaweicloud.com/api-taurusdb/ShowBackupRestoreTime.html)获取。
  --database_name
    optional    string    query    数据库名称，模糊匹配。
  --table_name
    optional    string    query    表名称，模糊匹配。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowRestoreTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowRestoreTables --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "last_table_info": "value",
    "restore_time": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud GaussDB ShowRestoreTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_databases
    integer    数据库总数。
  databases.[N].name
    string    数据库名称。
  databases.[N].total_tables
    integer    总表数。
  databases.[N].tables.[N].name
    string    表名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "name": "test_db_1",
      "tables": [
        {
          "name": "t3"
        }
      ],
      "total_tables": 1
    }
  ],
  "total_databases": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
