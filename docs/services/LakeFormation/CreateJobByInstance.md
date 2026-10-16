# CreateJobByInstance

创建任务。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/lf-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --name
    required    string    body    任务名称，只能包含中文、字母、数字和下划线，且长度为4到255个字符。
  --type
    required    string    body    METADATA_MIGRATION: 元数据迁移、
    PERMISSION_MIGRATION: 数据权限迁移、
    METADATA_DISCOVERY: 元数据发现。
  --description
    optional    string    body    描述，用户可以对创建的任务进行描述，长度在0-4000个字符之间。
  --parameter.metadata_discovery_parameter.conflict_strategy
    optional    string    body    冲突解决策略，UPDATE 表示仅更新现有元数据，不删除，INSERT表示仅创建元数据，不更新，不删除，UPSERT 表示仅创建和更新现有元数据，不删除。
  --parameter.metadata_discovery_parameter.data_location
    optional    string    body    数据存储路径，由用户选择。
  --parameter.metadata_discovery_parameter.default_owner
    optional    string    body    默认用户信息，默认为创建此任务的用户。
  --parameter.metadata_discovery_parameter.escape
    optional    string    body    文件的逃逸字符，常用的逃逸字符有 \。
  --parameter.metadata_discovery_parameter.execute_day
    optional    string    body    元数据发现调度执行的日期时间点，当execute_frequency为MONLY每月执行时，该选项表示每月执行的日期，范围为1~31，注意如果当月实际不存在指定日期时则不执行，如选定了execute_frequency为MONLY且execute_day为30时，则2月不会触发元数据发现任务;当execute_frequency为WEEKLY每周执行时，该选项表示每周执行的日期，范围为1~7;当execute_frequency为DAILY每日执行时或HOURLY每小时执行时，该选项值为*，表示每天都会执行。
  --parameter.metadata_discovery_parameter.execute_frequency
    optional    string    body    元数据发现调度执行频率：可选值为MONTHLY每月执行、WEEKLY每周执行、DAILY每日执行、HOURLY每小时执行。
  --parameter.metadata_discovery_parameter.execute_hour
    optional    string    body    元数据发现调度执行的小时时间点，当execute_frequency为MONLY每月执行时或WEEKLY每周执行时或DAILY每日执行时，该选项表示选定的天内的执行时间点，范围为0~23；当execute_frequency为HOURLY每小时执行时，该选项值为*，表示每小时都会触发执行。
  --parameter.metadata_discovery_parameter.execute_minute
    optional    string    body    元数据发现调度执行的分钟时间点，范围为0~59，表示会在选定的时间点对应的分钟执行。
  --parameter.metadata_discovery_parameter.execute_strategy
    optional    string    body    元数据发现执行方式：MANNUAL手动执行、SCHEDULE调度执行、默认为MANNUAL。
  --parameter.metadata_discovery_parameter.file_discovery_type
    optional    string    body    文件发现类型， |- PARQUET open-source columnar storage format for Hadoop CSV stands for Comma Seperated Value JSON stands for Java Script Object Notation ORC stands for Optimized Row Columnar AVRO is a row-oriented remote procedure call and data serialization framework ALL means auto-detected the file types
  --parameter.metadata_discovery_parameter.file_sample_rate
    optional    integer    body    文件采样率 (%)，取值范围为 0到100，100表示百分之百全量扫描，0表示每个文件夹下只扫描一个文件。
  --parameter.metadata_discovery_parameter.give_write
    optional    boolean    body    是否赋予写权限，true为赋予，false为不赋予。默认为false， 赋予写权限后授权主体将拥有读写权限。
  --parameter.metadata_discovery_parameter.header
    optional    boolean    body    文件的第一行是否被认为是header，true为第一行是header，false为不是header。默认为false。
  --parameter.metadata_discovery_parameter.instance_id
    optional    string    body    实例ID
  --parameter.metadata_discovery_parameter.log_location
    optional    string    body    日志存放路径，由用户选择。
  --parameter.metadata_discovery_parameter.principals.[N].principal_name
    optional    string    body    主体名
  --parameter.metadata_discovery_parameter.principals.[N].principal_source
    optional    string    body    主体来源
    IAM云用户
    SAML联邦
    LDAP ld用户
    LOCAL 本地用户
  --parameter.metadata_discovery_parameter.principals.[N].principal_type
    optional    string    body    主体类型
    USER用户
    GROUP组
    ROLE角色
    SHARE共享
    OTHER其它
  --parameter.metadata_discovery_parameter.quote
    optional    string    body    文件的引号字符，常用的引号字符包括单引号，双引号，\u0000等。
  --parameter.metadata_discovery_parameter.rediscovery_policy
    optional    string    body    重新发现策略：FULL_DISCOVERY全量发现、INCREMENTAL_DISCOVERY增量发现、默认为FULL_DISCOVERY。
  --parameter.metadata_discovery_parameter.separator
    optional    string    body    文件的分隔符，常用的分隔符包括逗号，分号等。
  --parameter.metadata_discovery_parameter.table_depth
    optional    integer    body    表深度。假设有路径obs://a/b/c/d/e=1/f=99，用户设置了数据存储路径为obs://a/b，则分组层级2代表以d为分界，d为table名，e=1和f=99说明table d 是分区表，并且分区键为e和f，分区值为1和99。
  --parameter.metadata_discovery_parameter.target_catalog
    optional    string    body    目标Catalog，发现元数据后要保存至的catalog。
  --parameter.metadata_discovery_parameter.target_database
    optional    string    body    目标database，发现元数据后要保存至的database。
  --parameter.metadata_migration_parameter.accepted_vpc_id
    optional    string    body    对端rds所在的vpcid。
  --parameter.metadata_migration_parameter.conflict_strategy
    optional    string    body    冲突解决策略，UPSERT表示仅创建和更新现有元数据，不删除。
  --parameter.metadata_migration_parameter.datasource_parameter.access_key
    optional    string    body    访问钥匙，此值只在创建或更新任务时可能传入，为空值时代表没有密钥或不需要更新密钥，查询和列举时不能暴露此密钥。
  --parameter.metadata_migration_parameter.datasource_parameter.endpoint
    optional    string    body    endpoint URL。例如：xxxx.com。
  --parameter.metadata_migration_parameter.datasource_parameter.jdbc_url
    optional    string    body    JDBC URL。例如：jdbc:protocol://host:port/db_name。
  --parameter.metadata_migration_parameter.datasource_parameter.password
    optional    string    body    密码，此值只在创建或更新任务时可能传入，为空值时代表没有密码或不需要更新密码， 查询和列举时不能暴露密码。
  --parameter.metadata_migration_parameter.datasource_parameter.secret_key
    optional    string    body    密钥，此值只在创建或更新任务时可能传入，为空值时代表没有密钥或不需要更新密钥， 查询和列举时不能暴露此密钥。
  --parameter.metadata_migration_parameter.datasource_parameter.subnet_ip
    optional    string    body    rds的子网ip
  --parameter.metadata_migration_parameter.datasource_parameter.username
    optional    string    body    用户名，只能包含字母、数字，且长度不能超过255个字符。
  --parameter.metadata_migration_parameter.datasource_type
    optional    string    body    数据源类型： ALIYUN_DLF代表Data Lake Formation DLF、 MRS_RDS_FOR_MYSQL代表MRS云数据库RDS(for MySQL)、 OPEN_FOR_MYSQL代表开源HiveMetastore(for MySQL)、 MRS_RDS_FOR_PG代表MRS云数据库RDS(for PostgreSQL)、 MRS_LOCAL_GAUSSDB代表MRS本地数据库(GaussDB)。
  --parameter.metadata_migration_parameter.default_owner
    optional    string    body    默认用户信息，由用户确定。
  --parameter.metadata_migration_parameter.ignore_obs_checked
    optional    boolean    body    忽略内表建表时对Obs路径的限制。
  --parameter.metadata_migration_parameter.instance_id
    optional    string    body    实例ID。
  --parameter.metadata_migration_parameter.locations.[N].key
    optional    string    body    键，源路径。
  --parameter.metadata_migration_parameter.locations.[N].value
    optional    string    body    值，替换路径。
  --parameter.metadata_migration_parameter.log_location
    optional    string    body    日志存放路径，由用户选择。
  --parameter.metadata_migration_parameter.network_type
    optional    string    body    迁移网络类型，包括EIP，VPC_PEERING。
  --parameter.metadata_migration_parameter.source_catalog
    optional    string    body    源Catalog，要迁移出的catalog。
  --parameter.metadata_migration_parameter.sync_objects.[N]
    optional    array<string>    body    迁移元数据对象， DATABASE对应数据库，FUNCTION对应函数，TABLE对应表，PARTITION对应分区。
  --parameter.metadata_migration_parameter.target_catalog
    optional    string    body    目标Catalog，要迁移至的catalog。
  --parameter.permission_migration_parameter.catalog_id
    optional    string    body    dlf权限策略转换需要传入catalog_id字段。
  --parameter.permission_migration_parameter.file_name
    optional    string    body    权限json文件，文件名中不得包含 <, >, :, ", /, \, |, ?, * 这些特殊字符。
  --parameter.permission_migration_parameter.instance_id
    optional    string    body    实例ID。
  --parameter.permission_migration_parameter.location
    optional    string    body    用于获取权限迁移的obs文件路径。
  --parameter.permission_migration_parameter.log_location
    optional    string    body    日志存放路径，由用户选择。
  --parameter.permission_migration_parameter.policy_type
    optional    string    body    权限类型：DLF、RANGER、LAKEFORMATION。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.group_prefix
    optional    string    body    group转换后的对象名称的前缀。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.group_suffix
    optional    string    body    group转换后的对象名称的后缀。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.group_to
    optional    string    body    group转换对象，
    IAM_USER为iam用户，
    IAM_GROUP为iam群组，
    ROLE为角色。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.role_prefix
    optional    string    body    role转换后的对象名称的前缀。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.role_suffix
    optional    string    body    role转换后的对象名称的后缀。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.role_to
    optional    string    body    role转换对象，
    IAM_USER为iam用户，
    IAM_GROUP为iam群组，
    ROLE为角色。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.user_prefix
    optional    string    body    user转换后的对象名称的前缀。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.user_suffix
    optional    string    body    user转换后的对象名称的后缀。
  --parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.user_to
    optional    string    body    user转换对象，
    IAM_USER为iam用户，
    IAM_GROUP为iam群组，
    ROLE为角色。
```

## 请求示例

1. 执行 `hcloud LakeFormation CreateJobByInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation CreateJobByInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "parameter": {
      "metadata_discovery_parameter": {
        "conflict_strategy": "value",
        "data_location": "value",
        "default_owner": "value",
        "escape": "value",
        "execute_day": "value",
        "execute_frequency": "value",
        "execute_hour": "value",
        "execute_minute": "value",
        "execute_strategy": "value",
        "file_discovery_type": "value",
        "file_sample_rate": 1,
        "give_write": true,
        "header": true,
        "instance_id": "value",
        "log_location": "value",
        "principals": [
          {
            "principal_name": "value",
            "principal_source": "value",
            "principal_type": "value"
          }
        ],
        "quote": "value",
        "rediscovery_policy": "value",
        "separator": "value",
        "table_depth": 1,
        "target_catalog": "value",
        "target_database": "value"
      },
      "metadata_migration_parameter": {
        "accepted_vpc_id": "value",
        "conflict_strategy": "value",
        "datasource_parameter": {
          "access_key": "value",
          "endpoint": "value",
          "jdbc_url": "value",
          "password": "value",
          "secret_key": "value",
          "subnet_ip": "value",
          "username": "value"
        },
        "datasource_type": "value",
        "default_owner": "value",
        "ignore_obs_checked": true,
        "instance_id": "value",
        "locations": [
          {
            "key": "value",
            "value": "value"
          }
        ],
        "log_location": "value",
        "network_type": "value",
        "source_catalog": "value",
        "sync_objects": [
          {}
        ],
        "target_catalog": "value"
      },
      "permission_migration_parameter": {
        "catalog_id": "value",
        "file_name": "value",
        "instance_id": "value",
        "location": "value",
        "log_location": "value",
        "policy_type": "value",
        "ranger_permission_migration_principal_relas": {
          "group_prefix": "value",
          "group_suffix": "value",
          "group_to": "value",
          "role_prefix": "value",
          "role_suffix": "value",
          "role_to": "value",
          "user_prefix": "value",
          "user_suffix": "value",
          "user_to": "value"
        }
      }
    },
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LakeFormation CreateJobByInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    任务ID，创建任务时自动生成。例如：03141229-84cd-4b1b-9733-dd124320c125。
  name
    string    任务名称，只能包含中文、字母、数字和下划线，且长度为4到255个字符。
  description
    string    用户创建任务时写的描述信息。
  type
    string    METADATA_MIGRATION：元数据迁移、
    PERMISSION_MIGRATION：数据权限迁移、
    METADATA_DISCOVERY：元数据发现。
  parameter.metadata_migration_parameter.datasource_type
    string    数据源类型： ALIYUN_DLF代表Data Lake Formation DLF、 MRS_RDS_FOR_MYSQL代表MRS云数据库RDS(for MySQL)、 OPEN_FOR_MYSQL代表开源HiveMetastore(for MySQL)、 MRS_RDS_FOR_PG代表MRS云数据库RDS(for PostgreSQL)、 MRS_LOCAL_GAUSSDB代表MRS本地数据库(GaussDB)。
  parameter.metadata_migration_parameter.datasource_parameter.jdbc_url
    string    JDBC URL。例如：jdbc:protocol://host:port/db_name。
  parameter.metadata_migration_parameter.datasource_parameter.username
    string    用户名，只能包含字母、数字，且长度不能超过255个字符。
  parameter.metadata_migration_parameter.datasource_parameter.password
    string    密码，此值只在创建或更新任务时可能传入，为空值时代表没有密码或不需要更新密码， 查询和列举时不能暴露密码。
  parameter.metadata_migration_parameter.datasource_parameter.endpoint
    string    endpoint URL。例如：xxxx.com。
  parameter.metadata_migration_parameter.datasource_parameter.access_key
    string    访问钥匙，此值只在创建或更新任务时可能传入，为空值时代表没有密钥或不需要更新密钥，查询和列举时不能暴露此密钥。
  parameter.metadata_migration_parameter.datasource_parameter.secret_key
    string    密钥，此值只在创建或更新任务时可能传入，为空值时代表没有密钥或不需要更新密钥， 查询和列举时不能暴露此密钥。
  parameter.metadata_migration_parameter.datasource_parameter.subnet_ip
    string    rds的子网ip
  parameter.metadata_migration_parameter.source_catalog
    string    源Catalog，要迁移出的catalog。
  parameter.metadata_migration_parameter.target_catalog
    string    目标Catalog，要迁移至的catalog。
  parameter.metadata_migration_parameter.conflict_strategy
    string    冲突解决策略，UPSERT表示仅创建和更新现有元数据，不删除。
  parameter.metadata_migration_parameter.log_location
    string    日志存放路径，由用户选择。
  parameter.metadata_migration_parameter.sync_objects.[N]
    array<string>    迁移元数据对象， DATABASE对应数据库，FUNCTION对应函数，TABLE对应表，PARTITION对应分区。
  parameter.metadata_migration_parameter.default_owner
    string    默认用户信息，由用户确定。
  parameter.metadata_migration_parameter.locations.[N].key
    string    键，源路径。
  parameter.metadata_migration_parameter.locations.[N].value
    string    值，替换路径。
  parameter.metadata_migration_parameter.instance_id
    string    实例ID。
  parameter.metadata_migration_parameter.ignore_obs_checked
    boolean    忽略内表建表时对Obs路径的限制。
  parameter.metadata_migration_parameter.network_type
    string    迁移网络类型，包括EIP，VPC_PEERING。
  parameter.metadata_migration_parameter.accepted_vpc_id
    string    对端rds所在的vpcid。
  parameter.permission_migration_parameter.location
    string    用于获取权限迁移的obs文件路径。
  parameter.permission_migration_parameter.file_name
    string    权限json文件，文件名中不得包含 <, >, :, ", /, \, |, ?, * 这些特殊字符。
  parameter.permission_migration_parameter.log_location
    string    日志存放路径，由用户选择。
  parameter.permission_migration_parameter.policy_type
    string    权限类型：DLF、RANGER、LAKEFORMATION。
  parameter.permission_migration_parameter.catalog_id
    string    dlf权限策略转换需要传入catalog_id字段。
  parameter.permission_migration_parameter.instance_id
    string    实例ID。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.user_to
    string    user转换对象，
    IAM_USER为iam用户，
    IAM_GROUP为iam群组，
    ROLE为角色。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.user_prefix
    string    user转换后的对象名称的前缀。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.user_suffix
    string    user转换后的对象名称的后缀。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.group_to
    string    group转换对象，
    IAM_USER为iam用户，
    IAM_GROUP为iam群组，
    ROLE为角色。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.group_prefix
    string    group转换后的对象名称的前缀。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.group_suffix
    string    group转换后的对象名称的后缀。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.role_to
    string    role转换对象，
    IAM_USER为iam用户，
    IAM_GROUP为iam群组，
    ROLE为角色。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.role_prefix
    string    role转换后的对象名称的前缀。
  parameter.permission_migration_parameter.ranger_permission_migration_principal_relas.role_suffix
    string    role转换后的对象名称的后缀。
  parameter.metadata_discovery_parameter.data_location
    string    数据存储路径，由用户选择。
  parameter.metadata_discovery_parameter.target_catalog
    string    目标Catalog，发现元数据后要保存至的catalog。
  parameter.metadata_discovery_parameter.target_database
    string    目标database，发现元数据后要保存至的database。
  parameter.metadata_discovery_parameter.conflict_strategy
    string    冲突解决策略，UPDATE 表示仅更新现有元数据，不删除，INSERT表示仅创建元数据，不更新，不删除，UPSERT 表示仅创建和更新现有元数据，不删除。
  parameter.metadata_discovery_parameter.file_discovery_type
    string    文件发现类型， |- PARQUET open-source columnar storage format for Hadoop CSV stands for Comma Seperated Value JSON stands for Java Script Object Notation ORC stands for Optimized Row Columnar AVRO is a row-oriented remote procedure call and data serialization framework ALL means auto-detected the file types
  parameter.metadata_discovery_parameter.separator
    string    文件的分隔符，常用的分隔符包括逗号，分号等。
  parameter.metadata_discovery_parameter.quote
    string    文件的引号字符，常用的引号字符包括单引号，双引号，\u0000等。
  parameter.metadata_discovery_parameter.escape
    string    文件的逃逸字符，常用的逃逸字符有 \。
  parameter.metadata_discovery_parameter.header
    boolean    文件的第一行是否被认为是header，true为第一行是header，false为不是header。默认为false。
  parameter.metadata_discovery_parameter.file_sample_rate
    integer    文件采样率 (%)，取值范围为 0到100，100表示百分之百全量扫描，0表示每个文件夹下只扫描一个文件。
  parameter.metadata_discovery_parameter.table_depth
    integer    表深度。假设有路径obs://a/b/c/d/e=1/f=99，用户设置了数据存储路径为obs://a/b，则分组层级2代表以d为分界，d为table名，e=1和f=99说明table d 是分区表，并且分区键为e和f，分区值为1和99。
  parameter.metadata_discovery_parameter.log_location
    string    日志存放路径，由用户选择。
  parameter.metadata_discovery_parameter.default_owner
    string    默认用户信息，默认为创建此任务的用户。
  parameter.metadata_discovery_parameter.principals.[N].principal_type
    string    主体类型
    USER用户
    GROUP组
    ROLE角色
    SHARE共享
    OTHER其它
  parameter.metadata_discovery_parameter.principals.[N].principal_source
    string    主体来源
    IAM云用户
    SAML联邦
    LDAP ld用户
    LOCAL 本地用户
  parameter.metadata_discovery_parameter.principals.[N].principal_name
    string    主体名
  parameter.metadata_discovery_parameter.give_write
    boolean    是否赋予写权限，true为赋予，false为不赋予。默认为false， 赋予写权限后授权主体将拥有读写权限。
  parameter.metadata_discovery_parameter.instance_id
    string    实例ID
  parameter.metadata_discovery_parameter.rediscovery_policy
    string    重新发现策略：FULL_DISCOVERY全量发现、INCREMENTAL_DISCOVERY增量发现、默认为FULL_DISCOVERY。
  parameter.metadata_discovery_parameter.execute_strategy
    string    元数据发现执行方式：MANNUAL手动执行、SCHEDULE调度执行、默认为MANNUAL。
  parameter.metadata_discovery_parameter.execute_frequency
    string    元数据发现调度执行频率：可选值为MONTHLY每月执行、WEEKLY每周执行、DAILY每日执行、HOURLY每小时执行。
  parameter.metadata_discovery_parameter.execute_day
    string    元数据发现调度执行的日期时间点，当execute_frequency为MONLY每月执行时，该选项表示每月执行的日期，范围为1~31，注意如果当月实际不存在指定日期时则不执行，如选定了execute_frequency为MONLY且execute_day为30时，则2月不会触发元数据发现任务;当execute_frequency为WEEKLY每周执行时，该选项表示每周执行的日期，范围为1~7;当execute_frequency为DAILY每日执行时或HOURLY每小时执行时，该选项值为*，表示每天都会执行。
  parameter.metadata_discovery_parameter.execute_hour
    string    元数据发现调度执行的小时时间点，当execute_frequency为MONLY每月执行时或WEEKLY每周执行时或DAILY每日执行时，该选项表示选定的天内的执行时间点，范围为0~23；当execute_frequency为HOURLY每小时执行时，该选项值为*，表示每小时都会触发执行。
  parameter.metadata_discovery_parameter.execute_minute
    string    元数据发现调度执行的分钟时间点，范围为0~59，表示会在选定的时间点对应的分钟执行。
  create_time
    string    任务创建时间戳，根据创建任务时间生成。
  last_success_run_time
    string    任务上一次成功运行时间戳，任务运行成功后根据上次执行时间生成。
  start_time
    string    上次任务执行时间戳，根据上次任务执行时间生成。
  status
    string    当前状态及含义
    - CREATED：已创建
    - SUBMITTED：已提交
    - RUNNING：运行中
    - SUCCESS：成功
    - FAILED：失败
    - STOPPED：已停止
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "description": "testJob",
  "id": "03141229-84cd-4b1b-9733-dd124320c125",
  "name": "testjob",
  "parameter": {
    "metadata_migration_parameter": {
      "conflict_strategy": "UPDATE",
      "datasource_parameter": {
        "endpoint": "protocol://xxxx.xxxx.com"
      },
      "datasource_type": "ALIYUN_DLF",
      "locations": [
        {
          "key": "test/test1",
          "value": "test2/db"
        }
      ],
      "log_location": "obs://logStore/2023",
      "source_catalog": "sourceCatalog1",
      "sync_objects": [
        "DATABASE"
      ],
      "target_catalog": "targetCatalog1"
    }
  },
  "status": {
    "status": "SUCCESS"
  },
  "type": "METADATA_MIGRATION"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "error_code": null,
    "error_msg": null,
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
