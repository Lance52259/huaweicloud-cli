# CreateReplicationJob

该接口主要用于三种常见场景下备份迁移任务的配置。
备份迁移支持如下的常见场景：
- 通过OBS桶备份文件进行全量数据迁移。
- 通过OBS桶备份文件进行全量+增量数据迁移。
- 通过RDS全量备份进行全量数据迁移。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/backup-migration-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --backup_info.file_source
    required    string    body    备份文件来源：（全部大写）
    -	OBS：存放在OBS中的备份文件。
    -	RDS：RDS实例的备份文件。
  --backup_info.files.[N].name
    required    string    body    备份文件名称。
  --base_info.engine_type
    required    string    body    数据库引擎。
    	- sqlserver：RDS for SQL Server引擎
  --base_info.name
    required    string    body    任务名称。 约束：任务名称在4位到50位之间，不区分大小写，可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。 
    	- 最小长度：4
        - 最大长度：50
  --options.is_last_backup
    required    boolean    body    一次典型的增量恢复过程，会涉及多次恢复增量备份。每个增量备份恢复均会使目标数据库保持还原中状态，此时数据库不可读写，直至最后一个增量备份恢复完成后，数据库才能变成可用状态。此后数据库将无法继续进行增量恢复，所以确定为最后一个备份的场景有：
    	一次性全量迁移，后续将不再进行增量恢复时，设置该字段值为“true”。
    	增量恢复流程中，确定为最后割接阶段的最后一个增量备份时，设置该字段值为“false”。
  --options.is_precheck
    required    boolean    body    是否执行预校验。
    true：执行。
    false：不执行。
  --options.recovery_mode
    required    string    body    恢复模式：
    	“full”表示全量迁移。
    	“incre”表示增量迁移 。
  --target_db_info.target_instance_id
    required    string    body    备份迁移任务恢复目标RDS for SQL Server实例ID。
  --backup_info.bucket_name
    optional    string    body    OBS桶名称，使用OBS桶备份文件恢复时必填。
    约束：长度范围为3～63个字符，仅支持小写字母、数字、中划线（-）、点（.），且只能以字母或数字开头和结尾，禁止使用IP地址。
    如果选择从OBS桶获取备份文件必填，参考登录[客户端登录](https://support.huaweicloud.com/clientogw-obs/zh-cn_topic_0045829058.html)OBS Browser客户端，首页为OBS桶列表，可以获取到备份文件所在桶的名称。
  --backup_info.files.[N].obs_path
    optional    string    body    OBS桶中文件路径。
    	OBS场景：必选
    	RDS场景：缺省
  --backup_info.files.[N].rds_source_instance_id
    optional    string    body    bak文件所属实例。
    	OBS场景：缺省
    	RDS场景：必选
  --backup_info.files.[N].rds_version
    optional    string    body    bak文件数据库版本。
    	OBS场景：缺省
    	RDS场景：必选
  --base_info.description
    optional    string    body    任务描述。
  --base_info.enterprise_project_id
    optional    string    body    企业项目ID。
  --base_info.tags.[N].key
    optional    string    body    标签键。
    约束：最大长度36，只能包含字母、数字、下划线、中划线和中文。
  --base_info.tags.[N].value
    optional    string    body    标签值。标签的值可以包含任意语种字母、数字、空格和_ . : / = + - @。
  --options.consistency_check_mode
    optional    string    body    DBCC一致性校验模式。
    - sync 同步
    - async 异步
  --options.db_names.[N]
    optional    array<string>    body    数据库名称。
  --options.is_cover
    optional    boolean    body    是否覆盖目标数据库，不填默认为false。
    	值为“true”表示覆盖。
    	值为“false”表示不覆盖。
  --options.is_default_restore
    optional    boolean    body    是否默认恢复，默认恢复所有数据库。
    	“true”是代表默认恢复还原备份文件中的全部数据库。
    	“false”代表需要在db_names这个字段中指定需要恢复的数据库名。
  --options.is_delete_backup_file
    optional    boolean    body    该参数控制使用OBS桶中备份文件恢复时，当任务结束时是否删除下载到RDS for SQL server磁盘中的OBS备份文件，默认删除。
    - true 删除
    - false 不删除
  --options.reset_db_name_map.{*}
    optional    string    body    该字段为一个map，目前使用格式key是""，value是新数据库名字。
    该功能将忽略备份文件中原有的数据库名，通过DRS将其恢复为指定的新数据库名。
    使用条件：
    - 备份文件中只有一个数据库。
    - 备份文件是全量备份类型（待恢复备份类型选择：全量备份），且是一次性恢复（最后一个备份选择：是）。
  --target_db_info.file_id
    optional    string    body    RDS for SQL Server备份文件的文件ID，通过RDS全量恢复时必填。可通过云数据库RDS备份管理页面获取。
  --target_db_info.ms_file_stream_status
    optional    string    body    目标实例是否开启FileStream模式。可通过RDS for SQL Server详情接口获取。
```

## 请求示例

1. 执行 `hcloud DRS CreateReplicationJob/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CreateReplicationJob/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "backup_info": {
      "bucket_name": "value",
      "file_source": "value",
      "files": [
        {
          "name": "value",
          "obs_path": "value",
          "rds_source_instance_id": "value",
          "rds_version": "value"
        }
      ]
    },
    "base_info": {
      "description": "value",
      "engine_type": "value",
      "enterprise_project_id": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    },
    "options": {
      "consistency_check_mode": "value",
      "db_names": [
        {}
      ],
      "is_cover": true,
      "is_default_restore": true,
      "is_delete_backup_file": true,
      "is_last_backup": true,
      "is_precheck": true,
      "recovery_mode": "value",
      "reset_db_name_map": {
        "{*}": "value"
      }
    },
    "target_db_info": {
      "file_id": "value",
      "ms_file_stream_status": "value",
      "target_instance_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS CreateReplicationJob/v5 --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "0667845a-6291-4e2a-95b0-190c0abjb703"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
