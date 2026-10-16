# RestoreExistInstance

恢复到已有实例。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3.1/{{project_id}}/instances/recovery`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --source.instance_id
    required    string    body    实例ID。
  --target.instance_id
    required    string    body    实例ID
  --source.backup_id
    optional    string    body    用于恢复的备份ID。当使用备份文件恢复时需要指定该参数。
  --source.database_name.{*}
    optional    string    body    仅适用于SQL Server引擎，当有此参数时表示支持局部恢复和重命名恢复，恢复数据以局部恢复为主。不填写该字段时，默认恢复全部数据库。
    - 新数据库名称不可与源实例或目标实例数据库名称重名，新数据库名称为空，默认按照原数据库名进行恢复。
    - 新数据库名不能包含rdsadmin、master、msdb、tempdb、model或resource字段（不区分大小写）。
    - 数据库名称长度在1~64个字符之间，包含字母、数字、下划线或中划线，不能包含其他特殊字符。
  --source.restore_all_database
    optional    boolean    body    该字段仅适用于SQL Server引擎。是否恢复所有数据库，不填写该字段默认为false，不会恢复所有数据库到目标实例。
    - 须知： 如果您想恢复所有数据库到已有实例，必须设置restore_all_database为true。
  --source.restore_time
    optional    integer    body    恢复数据的时间点，格式为UNIX时间戳，单位是毫秒，时区为UTC。
  --source.type
    optional    string    body    表示恢复方式，枚举值：
    
    - “backup”，表示使用备份文件恢复，按照此方式恢复时，“type”字段为非必选，“backup_id”必选。
    - “timestamp”，表示按时间点恢复，按照此方式恢复时，“type”字段必选，“restore_time”必选。
```

## 请求示例

1. 执行 `hcloud RDS RestoreExistInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS RestoreExistInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "source": {
      "backup_id": "value",
      "database_name": {
        "{*}": "value"
      },
      "instance_id": "value",
      "restore_all_database": true,
      "restore_time": 1,
      "type": "value"
    },
    "target": {
      "instance_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS RestoreExistInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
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
