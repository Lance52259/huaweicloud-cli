# ShowReplicationJob

获取指定备份迁移任务详细信息。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/backup-migration-jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
    en-us：英文
    zh-cn：中文
  --job_id
    required    string    path    备份迁移任务ID。
```

## 请求示例

```bash
hcloud DRS ShowReplicationJob/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务ID。
  status
    string    任务状态。取值：success，failed
  create_time
    string    任务创建时间。
  finish_time
    string    任务完成时间。
  backup_info.file_source
    string    备份文件来源，包括OBS和RDS两种。
  backup_info.bucket_name
    string    OBS桶名称。
  backup_info.file_info.[N].file_name
    string    文件名称。
  backup_info.file_info.[N].file_size
    string    备份文件大小。
  backup_info.file_info.[N].file_last_modify
    string    备份文件最近修改时间。
  base_info.name
    string    任务名称。 约束：任务名称在4位到50位之间，不区分大小写，可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。 
    	- 最小长度：4
        - 最大长度：50
  base_info.engine_type
    string    数据库引擎。
    	- sqlserver：RDS for SQL Server引擎
  base_info.description
    string    任务描述。
  base_info.tags.[N].key
    string    标签键。
    约束：最大长度36，只能包含字母、数字、下划线、中划线和中文。
  base_info.tags.[N].value
    string    标签值。标签的值可以包含任意语种字母、数字、空格和_ . : / = + - @。
  base_info.enterprise_project_id
    string    企业项目ID。
  target_db_info.target_instance_id
    string    备份迁移任务恢复目标RDS for SQL Server实例ID。
  target_db_info.ms_file_stream_status
    string    目标实例是否开启FileStream模式。可通过RDS for SQL Server详情接口获取。
  target_db_info.file_id
    string    RDS for SQL Server备份文件的文件ID，通过RDS全量恢复时必填。可通过云数据库RDS备份管理页面获取。
  options.is_cover
    boolean    是否覆盖目标数据库，不填默认为false。
    	值为“true”表示覆盖。
    	值为“false”表示不覆盖。
  options.is_default_restore
    boolean    是否默认恢复，默认恢复所有数据库。
    	“true”是代表默认恢复还原备份文件中的全部数据库。
    	“false”代表需要在db_names这个字段中指定需要恢复的数据库名。
  options.is_last_backup
    boolean    一次典型的增量恢复过程，会涉及多次恢复增量备份。每个增量备份恢复均会使目标数据库保持还原中状态，此时数据库不可读写，直至最后一个增量备份恢复完成后，数据库才能变成可用状态。此后数据库将无法继续进行增量恢复，所以确定为最后一个备份的场景有：
    	一次性全量迁移，后续将不再进行增量恢复时，设置该字段值为“true”。
    	增量恢复流程中，确定为最后割接阶段的最后一个增量备份时，设置该字段值为“false”。
  options.is_precheck
    boolean    是否执行预校验。
    true：执行。
    false：不执行。
  options.recovery_mode
    string    恢复模式：
    	“full”表示全量迁移。
    	“incre”表示增量迁移 。
  options.db_names.[N]
    array<string>    数据库名称。
  options.reset_db_name_map.{*}
    string    该字段为一个map，目前使用格式key是""，value是新数据库名字。
    该功能将忽略备份文件中原有的数据库名，通过DRS将其恢复为指定的新数据库名。
    使用条件：
    - 备份文件中只有一个数据库。
    - 备份文件是全量备份类型（待恢复备份类型选择：全量备份），且是一次性恢复（最后一个备份选择：是）。
  options.is_delete_backup_file
    boolean    该参数控制使用OBS桶中备份文件恢复时，当任务结束时是否删除下载到RDS for SQL server磁盘中的OBS备份文件，默认删除。
    - true 删除
    - false 不删除
  options.consistency_check_mode
    string    DBCC一致性校验模式。
    - sync 同步
    - async 异步
  new_db_names
    string    备份恢复数据库映射新名称。
  instance_name
    string    RDS实例名称。
  error_log
    string    迁移过程中失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_info": {
    "bucket_name": "zyy-obs",
    "file_info": [
      {
        "file_last_modify": "1706511360000",
        "file_name": "1706510914000_1_Test_Database.bak",
        "file_size": "704KB"
      }
    ],
    "file_source": "OBS"
  },
  "base_info": {
    "description": "目标RDS实例名称：rds-sqlserver2022-stand",
    "engine_type": "sqlserver",
    "enterprise_project_id": "0",
    "name": "DRS-6813"
  },
  "create_time": "2024-08-19T02:27:15Z",
  "finish_time": "2024-08-19T02:29:03Z",
  "id": "0667845a-6291-4e2a-95b0-190c0abjb703",
  "instance_name": "",
  "new_db_names": "[]",
  "options": {
    "db_names": [],
    "is_cover": true,
    "is_default_restore": true,
    "is_delete_backup_file": false,
    "is_last_backup": false,
    "is_precheck": true,
    "recovery_mode": "full"
  },
  "status": "SUCCESS",
  "target_db_info": {
    "target_instance_id": "0a3182607bc549bcb46cc9a8755761a6in04"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
