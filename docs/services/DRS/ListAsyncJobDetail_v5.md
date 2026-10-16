# ListAsyncJobDetail

查询租户指定ID批量异步任务详情，默认为任务的“create_time”降序排序获取结果，支持分页查询。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/batch-async-jobs/{{async_job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文
    - zh-cn：中文
    
    **默认取值**：
    
    en-us
  --async_job_id
    required    string    path    批量异步创建的任务ID，由创建批量异步任务接口返回。
  --limit
    optional    integer    query    查询返回记录的数量限制。
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录。
```

## 请求示例

1. 执行 `hcloud DRS ListAsyncJobDetail/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListAsyncJobDetail/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "async_job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DRS ListAsyncJobDetail/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释**：
    
    列表中的项目总数，与分页无关。表示满足查询条件的记录总数量，用于分页计算。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].id
    string    **参数解释**：
    
    任务ID，用于唯一标识一个数据复制任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    UUID格式字符串。
    
    **默认取值**：
    
    不涉及
  jobs.[N].status
    string    **参数解释**：
    
    任务当前运行状态。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATING：创建中
    - CREATE_FAILED：创建失败
    - CONFIGURATION：配置中
    - STARTJOBING：启动中
    - WAITING_FOR_START：等待启动中
    - START_JOB_FAILED：启动失败
    - PAUSING：已暂停
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常
    - RELEASE_RESOURCE_STARTED：结束任务中
    - RELEASE_RESOURCE_FAILED：结束任务失败
    - RELEASE_RESOURCE_COMPLETE：已结束
    - REBUILD_NODE_STARTED：故障恢复中
    - REBUILD_NODE_FAILED：故障恢复失败
    - CHANGE_JOB_STARTED：任务变更中
    - CHANGE_JOB_FAILED：任务变更失败
    - DELETED：已删除
    - CHILD_TRANSFER_STARTING：再编辑子任务启动中
    - CHILD_TRANSFER_STARTED：再编辑子任务迁移中
    - CHILD_TRANSFER_COMPLETE：再编辑子任务迁移完成
    - CHILD_TRANSFER_FAILED：再编辑子任务迁移失败
    - RELEASE_CHILD_TRANSFER_STARTED：再编辑子任务结束中
    - RELEASE_CHILD_TRANSFER_COMPLETE：再编辑子任务已结束
    - NODE_UPGRADE_START：升级开始
    - NODE_UPGRADE_COMPLETE：升级完成
    - NODE_UPGRADE_FAILED：升级失败
    
    **默认取值**：
    
    不涉及
  jobs.[N].create_time
    string    **参数解释**：
    
    任务的创建时间，表示任务首次被创建的时间戳。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].total_count
    integer    **参数解释**：
    
    列表中的项目总数，与分页无关。表示满足查询条件的记录总数量，用于分页计算。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].master_job_id
    string    **参数解释**：
    
    多任务主节点的任务ID，在多对一同步场景中标识主任务。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.name
    string    **参数解释**：
    
    任务名称，用于标识和区分不同的数据复制任务。
    
    **约束限制**：
    
    - 长度在4到50位之间，不区分大小写。
    - 可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.job_type
    string    **参数解释**：
    
    DRS任务场景类型，用于区分不同的数据复制场景。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.multi_write
    boolean    **参数解释**：
    
    灾备类型是否双主灾备，指定灾备场景下是否启用双向写入功能。
    
    **约束限制**：
    
    - job_type为cloudDataGuard时必填。
    
    **取值范围**：
    
    - true：双主灾备
    - false：非双主灾备
    
    **默认取值**：
    
    false
  jobs.[N].base_info.engine_type
    string    **参数解释**：
    
    DRS任务引擎类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle-to-gaussdbv5：Oracle同步到GaussDB分布式版，实时同步场景使用
    - redis-to-gaussredis：Redis同步到GeminiDB Redis，实时迁移场景使用
    - rediscluster-to-gaussredis：Redis集群同步到GeminiDB Redis，实时迁移场景使用
    - mysql-to-mysql：MySQL同步到MySQL，实时同步场景使用
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.job_direction
    string    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.task_type
    string    **参数解释**：
    
    任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量
    - INCR_TRANS：增量迁移，仅同步数据变更
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.net_type
    string    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    - 灾备场景不支持选择VPC网络。
    
    **取值范围**：
    
    - eip：公网网络
    - vpc：VPC网络
    - vpn：VPN、专线网络
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.charging_mode
    string    **参数解释**：
    
    任务的计费模式，指定数据复制任务的付费方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - period：包周期
    - on_demand：按需
    
    **默认取值**：
    
    on_demand
  jobs.[N].base_info.enterprise_project_id
    string    **参数解释**：
    
    企业项目ID，用于按企业项目过滤查询结果。
    
    **约束限制**：
    
    - 不传值时设置为null，不能设置为空字符串。
    - 当企业项目开关打开时，可以传值。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    "0"，表示default企业项目
  jobs.[N].base_info.description
    string    **参数解释**：
    
    任务描述，用于对数据复制任务添加补充说明信息。
    
    **约束限制**：
    
    - 长度不能超过256位。
    - 不能包含!<>&'"\特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.start_time
    string    **参数解释**：
    
    任务定时启动时间，设置后任务将在指定时间自动启动。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].base_info.expired_days
    string    任务处于异常状态一段时间后，将会自动结束。单位为天。(范围14-100)，不传默认为14天。
  jobs.[N].base_info.tags.[N].key
    string    标签键。
    约束：最大长度36，只能包含字母、数字、下划线、中划线和中文。
  jobs.[N].base_info.tags.[N].value
    string    标签值。标签的值可以包含任意语种字母、数字、空格和_ . : / = + - @。
  jobs.[N].base_info.is_open_fast_clean
    boolean    **参数解释**：
    
    是否开启云数据库RDS for MySQL/MariaDB的binlog快速清理，开启后可自动清理已同步的binlog以释放磁盘空间。
    
    **约束限制**：
    
    - 仅MySQL/MariaDB引擎类型适用。
    
    **取值范围**：
    
    - true：开启binlog快速清理
    - false：不开启binlog快速清理
    
    **默认取值**：
    
    false
  jobs.[N].source_endpoint.[N].db_type
    string    **参数解释**：
    
    数据库类型，标识源库或目标库的数据库引擎种类。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle：Oracle
    - gaussdbv5：GaussDB分布式版
    - redis：Redis
    - rediscluster：Redis集群版
    - gaussredis：GeminiDB Redis
    - mysql：MySQL
    
    **默认取值**：
    
    不涉及
  jobs.[N].source_endpoint.[N].endpoint_type
    string    **参数解释**：
    
    数据库实例类型，标识数据库的部署方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - offline：自建数据库
    - ecs：华为云ECS自建数据库
    - cloud：华为云数据库
    
    **默认取值**：
    
    不涉及
  jobs.[N].source_endpoint.[N].endpoint_role
    string    **参数解释**：
    
    数据库实例角色，标识该数据库在数据复制任务中是源端还是目标端。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - so：源库
    - ta：目标库
    
    **默认取值**：
    
    不涉及
  jobs.[N].source_endpoint.[N].endpoint.id
    string    数据库信息ID。
  jobs.[N].source_endpoint.[N].endpoint.endpoint_name
    string    数据库场景类型。取值：
    - oracle：云下自建Oracle数据库。
    - ecs_oracle：华为云ECS自建Oracle数据库。
    - cloud_gaussdbv5：华为云数据库GaussDB分布式。
    - mysql：他云/本地自建MySQL数据库。
    - ecs_mysql：华为云ECS自建MySQL数据库。
    - cloud_mysql：华为云数据库RDS for MySQL。
    - redis：云下自建Redis数据。
    - ecs_redis：华为云ECS自建Redis数据。
    - rediscluster：云下自建Redis集群数据库。
    - ecs_rediscluster：华为云ECS自建Redis集群数据库。
    - cloud_gaussdb_redis：华为云数据库GeminiDB Redis。
    - postgresql: 云下自建PostgreSQL数据库。
    - ecs_postgresql: 华为云ECS自建PostgreSQL数据库。
    - cloud_postgresql: 华为云数据库RDS for PostgreSQL。
    - mongodb: 云下自建MongoDB数据库。
    - ecs_mongodb: 华为云ECS自建MongoDB数据库。
    - cloud_mongodb: 华为云文档数据库服务DDS。
  jobs.[N].source_endpoint.[N].endpoint.ip
    string    数据库IP。
    约束：
    - 数据库为自建MongoDB时，数据库IP与端口之间用“:”英文冒号拼接，多个值之间请用“,”英文逗号隔开，最多支持填写3个IP地址或域名。
    - 数据库为DDS实例时，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔。
    - 数据库为Redis集群时，请填写源端Redis集群所有分片的IP地址和对应端口，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔，并且推荐填写集群分片的Slave节点的IP地址。最多支持填写32个IP地址或域名，多个值之间请用英文逗号隔开。
    示例：
    - MySQL：ip
    - MongoDB：ip:port,ip:port,ip:port
    - DDS：ip:port,ip:port
     - Redis集群：ip:port,ip:port
  jobs.[N].source_endpoint.[N].endpoint.db_port
    string    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  jobs.[N].source_endpoint.[N].endpoint.db_user
    string    数据库用户名。
  jobs.[N].source_endpoint.[N].endpoint.db_password
    string    数据库密码。
  jobs.[N].source_endpoint.[N].endpoint.instance_id
    string    华为云数据库实例ID。
  jobs.[N].source_endpoint.[N].endpoint.instance_name
    string    华为云数据库实例名称。
  jobs.[N].source_endpoint.[N].endpoint.db_name
    string    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  jobs.[N].source_endpoint.[N].cloud.region
    string    区域ID，当数据库实例类型为ecs（华为云ECS自建数据库），cloud（华为云数据库）时为必填项。获取方法请参见地区和终端节点。
    注意：当该Region下存在子项目时，Region ID为区域项目ID与子项目ID，由“_”下划线拼接，例如：cn-north-4_abc。
  jobs.[N].source_endpoint.[N].cloud.project_id
    string    租户在某一Region下的Project ID。 获取方法请参见获取项目ID。
  jobs.[N].source_endpoint.[N].cloud.az_code
    string    数据库所在可用分区（AZ）名称。
  jobs.[N].source_endpoint.[N].vpc.vpc_id
    string    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
  jobs.[N].source_endpoint.[N].vpc.subnet_id
    string    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  jobs.[N].source_endpoint.[N].vpc.security_group_id
    string    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  jobs.[N].source_endpoint.[N].config.is_target_readonly
    boolean    目标实例是否设置为为只读。
    - MySQL迁移和灾备，且job_direction为up时设置有效。（灾备场景下，单主灾备且本云为备为必填且为true，不填默认设置为true）。
  jobs.[N].source_endpoint.[N].config.node_num
    integer    Redis集群到GeminiDB Redis迁移场景填写，连接源端Redis集群的子任务个数，输入值在1到16之间，且输入值不能大于源端Redis集群的分片个数，请根据源端Redis集群的规模合理选择。建议集群的每4个分片设置1个源端分片个数，即每1个子任务连接源端集群的4个分片。
  jobs.[N].source_endpoint.[N].ssl.ssl_link
    boolean    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  jobs.[N].source_endpoint.[N].ssl.ssl_cert_name
    string    SSL证书名字。
  jobs.[N].source_endpoint.[N].ssl.ssl_cert_key
    string    SSL证书内容，用base64加密。
  jobs.[N].source_endpoint.[N].ssl.ssl_cert_check_sum
    string    SSL证书内容checksum值，后端校验，源库安全连接必选。
  jobs.[N].source_endpoint.[N].ssl.ssl_cert_password
    string    SSL证书密码，证书文件后缀为.p12时必填。
  jobs.[N].source_endpoint.[N].customized_dns.is_set_dns
    boolean    是否设置客户自定义DNS。
  jobs.[N].source_endpoint.[N].customized_dns.set_dns_action
    string    设置客户自定义DNS的行为。
    - add：新增客户自定义DNS IP。
    - keep：保持客户自定义DNS IP。
    - update：更新客户自定义DNS IP（当DNS IP变化时更新生效）。
    - recover：还原系统默认DNS IP（还原时可能会导致域名解析失败，请谨慎操作）。
  jobs.[N].source_endpoint.[N].customized_dns.dns_ip
    string    设置客户自定义DNS IP。
  jobs.[N].target_endpoint.[N].db_type
    string    **参数解释**：
    
    数据库类型，标识源库或目标库的数据库引擎种类。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - oracle：Oracle
    - gaussdbv5：GaussDB分布式版
    - redis：Redis
    - rediscluster：Redis集群版
    - gaussredis：GeminiDB Redis
    - mysql：MySQL
    
    **默认取值**：
    
    不涉及
  jobs.[N].target_endpoint.[N].endpoint_type
    string    **参数解释**：
    
    数据库实例类型，标识数据库的部署方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - offline：自建数据库
    - ecs：华为云ECS自建数据库
    - cloud：华为云数据库
    
    **默认取值**：
    
    不涉及
  jobs.[N].target_endpoint.[N].endpoint_role
    string    **参数解释**：
    
    数据库实例角色，标识该数据库在数据复制任务中是源端还是目标端。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - so：源库
    - ta：目标库
    
    **默认取值**：
    
    不涉及
  jobs.[N].target_endpoint.[N].endpoint.id
    string    数据库信息ID。
  jobs.[N].target_endpoint.[N].endpoint.endpoint_name
    string    数据库场景类型。取值：
    - oracle：云下自建Oracle数据库。
    - ecs_oracle：华为云ECS自建Oracle数据库。
    - cloud_gaussdbv5：华为云数据库GaussDB分布式。
    - mysql：他云/本地自建MySQL数据库。
    - ecs_mysql：华为云ECS自建MySQL数据库。
    - cloud_mysql：华为云数据库RDS for MySQL。
    - redis：云下自建Redis数据。
    - ecs_redis：华为云ECS自建Redis数据。
    - rediscluster：云下自建Redis集群数据库。
    - ecs_rediscluster：华为云ECS自建Redis集群数据库。
    - cloud_gaussdb_redis：华为云数据库GeminiDB Redis。
    - postgresql: 云下自建PostgreSQL数据库。
    - ecs_postgresql: 华为云ECS自建PostgreSQL数据库。
    - cloud_postgresql: 华为云数据库RDS for PostgreSQL。
    - mongodb: 云下自建MongoDB数据库。
    - ecs_mongodb: 华为云ECS自建MongoDB数据库。
    - cloud_mongodb: 华为云文档数据库服务DDS。
  jobs.[N].target_endpoint.[N].endpoint.ip
    string    数据库IP。
    约束：
    - 数据库为自建MongoDB时，数据库IP与端口之间用“:”英文冒号拼接，多个值之间请用“,”英文逗号隔开，最多支持填写3个IP地址或域名。
    - 数据库为DDS实例时，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔。
    - 数据库为Redis集群时，请填写源端Redis集群所有分片的IP地址和对应端口，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔，并且推荐填写集群分片的Slave节点的IP地址。最多支持填写32个IP地址或域名，多个值之间请用英文逗号隔开。
    示例：
    - MySQL：ip
    - MongoDB：ip:port,ip:port,ip:port
    - DDS：ip:port,ip:port
     - Redis集群：ip:port,ip:port
  jobs.[N].target_endpoint.[N].endpoint.db_port
    string    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  jobs.[N].target_endpoint.[N].endpoint.db_user
    string    数据库用户名。
  jobs.[N].target_endpoint.[N].endpoint.db_password
    string    数据库密码。
  jobs.[N].target_endpoint.[N].endpoint.instance_id
    string    华为云数据库实例ID。
  jobs.[N].target_endpoint.[N].endpoint.instance_name
    string    华为云数据库实例名称。
  jobs.[N].target_endpoint.[N].endpoint.db_name
    string    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  jobs.[N].target_endpoint.[N].cloud.region
    string    区域ID，当数据库实例类型为ecs（华为云ECS自建数据库），cloud（华为云数据库）时为必填项。获取方法请参见地区和终端节点。
    注意：当该Region下存在子项目时，Region ID为区域项目ID与子项目ID，由“_”下划线拼接，例如：cn-north-4_abc。
  jobs.[N].target_endpoint.[N].cloud.project_id
    string    租户在某一Region下的Project ID。 获取方法请参见获取项目ID。
  jobs.[N].target_endpoint.[N].cloud.az_code
    string    数据库所在可用分区（AZ）名称。
  jobs.[N].target_endpoint.[N].vpc.vpc_id
    string    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
  jobs.[N].target_endpoint.[N].vpc.subnet_id
    string    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  jobs.[N].target_endpoint.[N].vpc.security_group_id
    string    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  jobs.[N].target_endpoint.[N].config.is_target_readonly
    boolean    目标实例是否设置为为只读。
    - MySQL迁移和灾备，且job_direction为up时设置有效。（灾备场景下，单主灾备且本云为备为必填且为true，不填默认设置为true）。
  jobs.[N].target_endpoint.[N].config.node_num
    integer    Redis集群到GeminiDB Redis迁移场景填写，连接源端Redis集群的子任务个数，输入值在1到16之间，且输入值不能大于源端Redis集群的分片个数，请根据源端Redis集群的规模合理选择。建议集群的每4个分片设置1个源端分片个数，即每1个子任务连接源端集群的4个分片。
  jobs.[N].target_endpoint.[N].ssl.ssl_link
    boolean    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  jobs.[N].target_endpoint.[N].ssl.ssl_cert_name
    string    SSL证书名字。
  jobs.[N].target_endpoint.[N].ssl.ssl_cert_key
    string    SSL证书内容，用base64加密。
  jobs.[N].target_endpoint.[N].ssl.ssl_cert_check_sum
    string    SSL证书内容checksum值，后端校验，源库安全连接必选。
  jobs.[N].target_endpoint.[N].ssl.ssl_cert_password
    string    SSL证书密码，证书文件后缀为.p12时必填。
  jobs.[N].target_endpoint.[N].customized_dns.is_set_dns
    boolean    是否设置客户自定义DNS。
  jobs.[N].target_endpoint.[N].customized_dns.set_dns_action
    string    设置客户自定义DNS的行为。
    - add：新增客户自定义DNS IP。
    - keep：保持客户自定义DNS IP。
    - update：更新客户自定义DNS IP（当DNS IP变化时更新生效）。
    - recover：还原系统默认DNS IP（还原时可能会导致域名解析失败，请谨慎操作）。
  jobs.[N].target_endpoint.[N].customized_dns.dns_ip
    string    设置客户自定义DNS IP。
  jobs.[N].alarm_notify.alarm_to_user
    boolean    **参数解释**：
    
    异常告警是否通知用户，指定当任务状态异常时是否向用户发送告警通知。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：异常告警通知用户
    - false：异常告警不通知用户
    
    **默认取值**：
    
    false
  jobs.[N].alarm_notify.topic_urn
    string    **参数解释**：
    
    SMN主题URN，指定异常告警通知发送的目标SMN主题。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].alarm_notify.delay_time
    integer    时延阈值(单位为s)。取值：
    - 最小值：1
    - 最大值：3600
    - 缺省值：0
    - 说明：
    1.源数据库和目标数据库之间的同步有时会存在一个时间差，称为时延，单位为秒。
    2.时延阈值设置是指时延超过一定的值并持续6分钟后，DRS可以发送通知给指定收件人。（初次进入增量迁移阶段，会有较多数据等待同步，存在较大的时延，属于正常情况，不在此功能的监控范围之内。）
    3.只有全量+增量的任务支持此选项。
  jobs.[N].alarm_notify.rpo_delay
    integer    RPO时延阈值(单位为s)。取值：
    - 最小值：1
    - 最大值：3600
    - 缺省值：0
    - 说明：
    RPO时延阈值设置是业务数据库与DRS实例间同步的时延超过一定的值并持续6分钟后，DRS可以发送通知给指定收件人。（初次进入增量灾备阶段，会有较多数据等待同步，存在较大的时延，属于正常情况，不在此功能的监控范围之内。）
  jobs.[N].alarm_notify.rto_delay
    integer    RTO时延阈值(s)。取值：
    - 最小值：1
    - 最大值：3600
    - 缺省值：0
    - 说明：
    RTO时延阈值设置是DRS实例与灾备数据库间同步的时延超过一定的值并持续6分钟后，DRS可以发送通知给指定收件人。
  jobs.[N].speed_limit.[N].begin
    string    开始限速时间，此时间为UTC时间，开始时间为整时，若有分钟，则会忽略，格式为hh:mm，小时数为两位，例如：01:00。
  jobs.[N].speed_limit.[N].end
    string    结束时间，此时间为UTC时间，输入必须为59分结尾，格式为hh:mm，例如：15:59。
  jobs.[N].speed_limit.[N].speed
    string    限速值，取值范围为1~9999，单位为MB/s。
  jobs.[N].user_migration.is_migrate_user
    boolean    是否迁移用户。
  jobs.[N].user_migration.is_set_password
    boolean    是否统一重置密码。取值：
    - true：重置密码为统一密码。
    - false：不统一重置密码。
    当前支持的场景： 
    - 实时迁移场景：MySQL迁移。
  jobs.[N].user_migration.password
    string    重置后的统一密码。统一重置密码为true时必填。
    约束：密码不能为空。
  jobs.[N].user_migration.user_list.[N].id
    string    用户ID。
  jobs.[N].user_migration.user_list.[N].account
    string    用户。
  jobs.[N].user_migration.user_list.[N].is_set_password
    boolean    是否重置该用户密码。当前支持的场景：
    - 实时迁移场景：MySQL迁移。
  jobs.[N].user_migration.user_list.[N].password
    string    重置后的密码。统一重置密码或单个用户重置密码为true时必填，约束：密码不能为空。
  jobs.[N].user_migration.role_list.[N].role
    string    角色。
  jobs.[N].policy_config.filter_ddl_policy
    string    **参数解释**：
    
    过滤DDL策略，指定增量同步阶段需要过滤的DDL操作类型。
    
    **约束限制**：
    
    - 实时迁移场景：MySQL迁移可填空，表示不过滤DROP DATABASE。
    - 实时同步场景：MySQL同步只能填drop_database。
    
    **取值范围**：
    
    - drop_database：过滤DROP DATABASE操作
    
    **默认取值**：
    
    不涉及
  jobs.[N].policy_config.conflict_policy
    string    **参数解释**：
    
    增量阶段冲突策略，指定当目标库已存在相同数据时的处理方式。该冲突策略特指增量同步中的冲突处理策略，全量阶段的冲突默认忽略。
    
    **约束限制**：
    
    - 实时迁移场景：不支持。
    - 实时同步场景：支持。
    
    **取值范围**：
    
    - ignore：忽略，保留目标库中的冲突数据，继续进行后续同步
    - stop：报错，同步任务将失败并立即中止
    - overwrite：覆盖，用源库数据覆盖目标库已有数据
    
    **默认取值**：
    
    不涉及
  jobs.[N].policy_config.index_trans
    boolean    对象同步范围：是否同步普通索引。DRS将默认同步主键/唯一索引，普通索引是指除主键/唯一索引以外的其他类型索引。取值：
    - true：将会同步全部的索引。
    - false：仅同步主键/唯一索引，普通索引不会同步。
  jobs.[N].policy_config.ddl_trans
    boolean    对象同步范围：同步增量阶段是否同步DDL。取值：
    - true：增量阶段同步DDL。
    - false：增量阶段不同步DDL。
  jobs.[N].policy_config.data_sync_topology_type
    string    数据同步拓扑。数据同步功能支持多种同步拓扑，您可以根据业务需求规划您的同步实例。参考链接。取值：
    - one2one：一对一。
    - one2many：一对多。
    - many2one：多对一。
  jobs.[N].policy_config.support_ddl_info
    string    **参数解释**：
    
    增量支持的DDL，指定增量同步阶段允许同步的DDL操作类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - CREATE_TABLE：创建表
    - ADD_COLUMN：加列
    - MODIFY_COLUMN：改列属性
    - CHANGE_COLUMN：改列属性
    - DROP_INDEX：删除索引
    - ADD_INDEX：加索引
    - CREATE_INDEX：创建索引
    - RENAME_INDEX：重命名索引
    
    **默认取值**：
    
    不涉及
  jobs.[N].policy_config.sync_type_policy
    string    **参数解释**：
    
    同步数据类型，指定增量同步阶段需要同步的数据类型范围。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - supportAllType：同步所有类型
    - tableData：同步数据
    - tableStructure：同步表结构
    - constraintData：索引同步
    
    **默认取值**：
    
    不涉及
  jobs.[N].policy_config.increment_read_mode
    string    **参数解释**：
    
    Oracle-GaussDB增量读取方式，指定Oracle同步到GaussDB时增量数据的读取模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - logminer：Logminer方式
    - xstream：Xstream方式
    
    **默认取值**：
    
    不涉及
  jobs.[N].policy_config.dml_types
    string    **参数解释**：
    
    DML同步类型，指定增量同步阶段需要同步的数据操作类型，包括插入、更新和删除操作。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].policy_config.is_create_table_with_index
    boolean    **参数解释**：
    
    索引与表结构是否同时建立，指定在同步过程中创建表时是否同时创建索引。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：索引与表结构同时建立
    - false：索引与表结构不同时建立
    
    **默认取值**：
    
    不涉及
  jobs.[N].db_param.common.[N].key
    string    数据库参数名。
    取值：binlog_cache_size，binlog_stmt_cache_size，bulk_insert_buffer_size，innodb_buffer_pool_size，key_buffer_size，long_query_time，query_cache_type，read_buffer_size，read_rnd_buffer_size，sort_buffer_size，sync_binlog，innodb_buffer_pool_instances
  jobs.[N].db_param.common.[N].target_value
    string    目标数据库参数值。
  jobs.[N].db_param.performance.[N].key
    string    数据库参数名。
    取值：binlog_cache_size，binlog_stmt_cache_size，bulk_insert_buffer_size，innodb_buffer_pool_size，key_buffer_size，long_query_time，query_cache_type，read_buffer_size，read_rnd_buffer_size，sort_buffer_size，sync_binlog，innodb_buffer_pool_instances
  jobs.[N].db_param.performance.[N].target_value
    string    目标数据库参数值。
  jobs.[N].tuning_params.full_sync.[N].param_name
    string    参数名称。
  jobs.[N].tuning_params.full_sync.[N].param_value
    string    参数取值。
  jobs.[N].tuning_params.full_sync.[N].availability
    boolean    是否可用。
  jobs.[N].tuning_params.incre_capture.[N].param_name
    string    参数名称。
  jobs.[N].tuning_params.incre_capture.[N].param_value
    string    参数取值。
  jobs.[N].tuning_params.incre_capture.[N].availability
    boolean    是否可用。
  jobs.[N].tuning_params.incre_apply.[N].param_name
    string    参数名称。
  jobs.[N].tuning_params.incre_apply.[N].param_value
    string    参数取值。
  jobs.[N].tuning_params.incre_apply.[N].availability
    boolean    是否可用。
  jobs.[N].tuning_params.incre_relay.[N].param_name
    string    参数名称。
  jobs.[N].tuning_params.incre_relay.[N].param_value
    string    参数取值。
  jobs.[N].tuning_params.incre_relay.[N].availability
    boolean    是否可用。
  jobs.[N].period_order.period_type
    integer    订购周期类型。取值：
    - 2：月。
    - 3：年。
  jobs.[N].period_order.period_num
    integer    订购周期数。根据period_type取值不同，代表不同周期数，例如：
    - 当period_type为2时，period_num为1代表1月。
    - 当period_type为3时，period_num为1代表1年。
  jobs.[N].period_order.is_auto_renew
    integer    是否自动续订。取值：
    - 0：否（默认值，需要客户手动去支付）。
    - 1：是（自动支付）。
  jobs.[N].node_info.spec.node_type
    string    **参数解释**：
    
    DRS任务实例规格编码，决定迁移实例的计算资源大小。
    
    **约束限制**：
    
    除实时同步任务以外，其他类型任务的规格只支持取high。
    
    **取值范围**：
    
    - micro：极小规格
    - small：小规格
    - medium：中规格
    - high：大规格
    
    **默认取值**：
    
    不涉及
  jobs.[N].node_info.vpc.vpc_id
    string    任务实例所在虚拟私有云ID。
  jobs.[N].node_info.vpc.subnet_id
    string    任务实例所在子网ID。
  jobs.[N].node_info.vpc.custom_node_ip
    string    指定创建任务实例IP地址，多个IP端口之间请用“,”英文逗号分隔，目前仅支持设置IPv4地址，获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找子网的网段，选择未被占用的IP 。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询私有IP列表，选择“device_owner”为空的私有IP。
  jobs.[N].node_info.vpc.security_group_id
    string    任务实例所在的安全组ID。
  jobs.[N].node_info.base_info.instance_type
    string    实例类型。取值：
    - single：单机。
    - ha：主备。
  jobs.[N].node_info.base_info.arch
    string    CPU架构。取值：
    - x86
    - arm
  jobs.[N].node_info.base_info.availability_zone
    string    可用区ID。
    约束：对于任务实例类型不是单机的实例，需要分别为实例所有节点指定可用区，并用“,”英文逗号隔开。示例：
    - 实例类型为single："cn-north-4a"
    - 实例类型为ha："cn-north-4a,cn-north-4b"
  jobs.[N].node_info.base_info.status
    string    状态。
    - CREATING：创建中。
    - CREATE_FAILED：创建失败。
    - CONFIGURATION：配置中。
    - WAITING_FOR_START：等待启动中。
    - RELEASE_RESOURCE_COMPLETE：已结束。
    - DELETED：已删除。
    - INCRE_TRANSFER_STARTED：增量迁移中。
    - INCRE_TRANSFER_FAILED：增量迁移失败。
    - FULL_TRANSFER_STARTED：全量迁移中。
    - FULL_TRANSFER_COMPLETE：全量迁移完成。
    - PAUSING：暂停中。
    - FULL_TRANSFER_FAILED：全量迁移失败。
  jobs.[N].node_info.base_info.role
    string    任务主备角色。
  jobs.[N].logs.[N].level
    string    日志级别。
  jobs.[N].logs.[N].message
    string    日志信息。
  jobs.[N].logs.[N].create_time
    string    日志时间。
  jobs.[N].network_results.[N].ip
    string    测试连接IP。
  jobs.[N].network_results.[N].success
    boolean    测试连接是否成功。
  jobs.[N].network_results.[N].result
    string    测试连接结果。
  jobs.[N].network_results.[N].status
    string    测试连接是否成功。取值：
    - success：成功。
    - failed：不成功。
  jobs.[N].network_results.[N].error_code
    string    测试连接失败错误码。
  jobs.[N].network_results.[N].error_msg
    string    测试连接失败错误内容。
  jobs.[N].precheck_result.result
    boolean    返回的预检查结果是否通过。
  jobs.[N].precheck_result.process
    string    预检查进度百分比。
  jobs.[N].precheck_result.total_passed_rate
    string    预检查通过百分比。
  jobs.[N].precheck_result.rds_instance_id
    string    数据库实例ID。
  jobs.[N].precheck_result.job_direction
    string    迁移方向。
  jobs.[N].precheck_result.precheck_results.[N].item
    string    检查项。
  jobs.[N].precheck_result.precheck_results.[N].result
    string    检查结果。取值：
    - PASSED：检查通过。
    - ALARM：检查告警项。
    - FAILED：检查失败。
  jobs.[N].precheck_result.precheck_results.[N].failed_reason
    string    失败原因。
  jobs.[N].precheck_result.precheck_results.[N].data
    string    失败数据。
  jobs.[N].precheck_result.precheck_results.[N].raw_error_msg
    string    失败详情。
  jobs.[N].precheck_result.precheck_results.[N].group
    string    检查项分组。
  jobs.[N].precheck_result.precheck_results.[N].is_support_skip
    boolean    是否支持跳过。
  jobs.[N].precheck_result.precheck_results.[N].is_skipped
    boolean    是否已跳过。
  jobs.[N].precheck_result.precheck_results.[N].failed_sub_jobs.[N].id
    string    子任务ID。
  jobs.[N].precheck_result.precheck_results.[N].failed_sub_jobs.[N].name
    string    子任务名称。
  jobs.[N].precheck_result.precheck_results.[N].failed_sub_jobs.[N].check_result
    string    子任务检查结果。
  jobs.[N].progress_info.progress
    string    迁移对比百分比。
  jobs.[N].progress_info.incr_trans_delay
    string    增量迁移时延（单位：s）。
  jobs.[N].progress_info.incr_trans_delay_millis
    string    增量迁移时延（单位：ms）。
  jobs.[N].progress_info.task_mode
    string    迁移模式。
  jobs.[N].progress_info.transfer_status
    string    迁移状态。
    - CREATING：创建中。
    - CREATE_FAILED：创建失败。
    - CONFIGURATION：配置中。
    - STARTJOBING：启动中。
    - WAITING_FOR_START：等待启动中。
    - START_JOB_FAILED：启动失败。
    - PAUSING：已暂停。
    - FULL_TRANSFER_STARTED：全量开始，灾备场景下为初始化。
    - FULL_TRANSFER_FAILED：全量失败，灾备场景下为初始化失败。
    - FULL_TRANSFER_COMPLETE：全量完成，灾备场景下为初始化完成。
    - INCRE_TRANSFER_STARTED：增量开始，灾备场景下为灾备中。
    - INCRE_TRANSFER_FAILED：增量失败，灾备场景下为灾备异常。
    - RELEASE_RESOURCE_STARTED：结束任务中。
    - RELEASE_RESOURCE_FAILED：结束任务失败。
    - RELEASE_RESOURCE_COMPLETE：已结束。
    - REBUILD_NODE_STARTED：故障恢复中。
    - REBUILD_NODE_FAILED：故障恢复失败。
    - CHANGE_JOB_STARTED：任务变更中。
    - CHANGE_JOB_FAILED：任务变更失败。
    - DELETED：已删除。
    - CHILD_TRANSFER_STARTING：再编辑子任务启动中。
    - CHILD_TRANSFER_STARTED：再编辑子任务迁移中。
    - CHILD_TRANSFER_COMPLETE：再编辑子任务迁移完成。
    - CHILD_TRANSFER_FAILED：再编辑子任务迁移失败。
    - RELEASE_CHILD_TRANSFER_STARTED：再编辑子任务结束中。
    - RELEASE_CHILD_TRANSFER_COMPLETE：再编辑子任务已结束。
    - NODE_UPGRADE_START：升级开始。
    - NODE_UPGRADE_COMPLETE：升级完成。
    - NODE_UPGRADE_FAILED：升级失败。
  jobs.[N].progress_info.process_time
    string    迁移时间。
  jobs.[N].progress_info.remaining_time
    string    预计剩余时间。
  jobs.[N].progress_info.progress_map.{*}.completed
    string    完成进度。
  jobs.[N].progress_info.progress_map.{*}.remaining_time
    string    预计剩余时间。
  jobs.[N].migration_object_progress_info.migration_object_overview.[N].type
    string    类型。
    DATABASE：数据库
    SCHEMA：SCHEMA
    PACKAGE：package
    TABLE：数据表
    COLUMN：列
    VIEW：视图
    FUNCTION：函数
    PROCEDURE：存储过程
    ROUTINE：routine
    TRIGGER：触发器
    INDEX：索引
    TABLE_INDEX：普通索引，根据表汇聚
    TABLE_RENAME_OR_COPY：表重命名或复制
    TABLE_STRUCTURE：表结构
    EVENT：事件
    SYNONYM：同义词,sqlserver特有
    TYPE：自定义类型,sqlserver特有
    RULE：规则,sqlserver特有
    DEFAULT：缺省值,sqlserver特有
    PLAN_GUIDE：执行计划,sqlserver特有
    FILE_GROUP：文件组,sqlserver特有
    PARTITION_FUNCTION：分区函数,sqlserver特有
    SHARD_KEY：mongo特有
    VALIDATOR：mongo特有
    SEQUENCE：序列
    MATVIEW：物化视图
    PARTITION_SCHEME：分区方案,sqlserver特有
    ACCOUNT：账户
    EXTENSION：PG 特有的一些对象:插件
    AGGREGATE：PG 特有的一些对象:聚合函数
    MATERIALIZED_VIEW：PG 特有的一些对象:物化视图
    TEXT_SEARCH_DICTIONARY：PG 特有的一些对象:文本搜索字典
    CONVERSION：PG 特有的一些对象:类型转换
    DATA_TYPE：PG 特有的一些对象:数据类型
    TEXT_SEARCH_CONFIGURATION：PG 特有的一些对象:文本搜索配置
    STATISTICS_EXTENSION：PG 特有的一些对象:插件统计
    MEMBERSHIP：PG 特有的一些对象:用户成员关系
    EVENT_TRIGGER：PG 特有的一些对象:事件触发器
    COLLATION：PG 特有的一些对象:排序规则
    TEXT_SEARCH_PARSER：PG 特有的一些对象:文本搜索解析器
    PRIVILEGES：PG 特有的一些对象:权限
    FOREIGN_KEY：PG 特有的一些对象:外键
    ROLE：权限
  jobs.[N].migration_object_progress_info.migration_object_overview.[N].src_count
    string    待迁移数量。
  jobs.[N].migration_object_progress_info.migration_object_overview.[N].dst_count
    string    已迁移数量。
  jobs.[N].migration_object_progress_info.migration_object_overview.[N].status
    string    状态。
    - NOT_START：未启动。
    - TRANSFERING：迁移中。
    - COMPLETED：已完成。
    - FAILED：失败。
    - TRANSFER_WHEN_END：结束后迁移。
  jobs.[N].migration_object_progress_info.migration_object_overview.[N].start_time
    string    开始时间。
  jobs.[N].migration_object_progress_info.migration_object_overview.[N].end_time
    string    结束时间。
  jobs.[N].migration_object_progress_info.create_time
    string    数据生成时间。
  jobs.[N].migration_object_progress_info.full_start_time
    string    全量开始时间。
  jobs.[N].migration_object_progress_info.full_complete_time
    string    全量完成时间。
  jobs.[N].migration_object_progress_info.incr_start_time
    string    增量开始时间。
  jobs.[N].migration_object_progress_info.end_time
    string    结束时间。
  jobs.[N].metrics.job_id
    string    任务ID。
  jobs.[N].metrics.node_id
    string    实例ID。
  jobs.[N].metrics.time_stamp
    string    上报时间。
  jobs.[N].metrics.cpu_util
    string    CPU使用率。
  jobs.[N].metrics.mem_util
    string    内存使用率。
  jobs.[N].metrics.network_incoming_bytes_rate
    string    网络输入吞吐量。
  jobs.[N].metrics.network_outgoing_bytes_rate
    string    网络输出吞吐量。
  jobs.[N].metrics.disk_read_bytes_rate
    string    磁盘读吞吐量。
  jobs.[N].metrics.disk_write_bytes_rate
    string    磁盘写吞吐量。
  jobs.[N].metrics.apply_rows_rate
    string    写目标库频率。
  jobs.[N].metrics.apply_transactions_rate
    string    DML TPS。
  jobs.[N].metrics.apply_ddl_rate
    string    DDL TPS。
  jobs.[N].metrics.apply_average_execute_time
    string    事务平均执行时间。
  jobs.[N].metrics.apply_average_commit_time
    string    事务平均提交时间。
  jobs.[N].metrics.apply_current_state
    string    同步状态。
    succeed：同步成功，failed：同步失败，processing：同步中，waiting：等待中
  jobs.[N].compare_result.objects_compare_overview_info.create_time
    string    对比任务创建时间。
  jobs.[N].compare_result.objects_compare_overview_info.compare_results.[N].type
    string    对象类型。取值：
    - DB：数据库。
    - TABLE：表。
    - VIEW：视图。
    - EVENT：事件。
    - ROUTINE：存储过程和函数。
    - INDEX：索引。
    - TRIGGER：触发器。
    - SYNONYM：同义词。
    - FUNCTION：函数。
    - PROCEDURE：存储过程。
    - TYPE：自定义类型。
    - RULE：规则。
    - DEFAULT_TYPE：缺省值。
    - PLAN_GUIDE：执行计划。
    - CONSTRAINT：约束。
    - FILE_GROUP：文件组。
    - PARTITION_FUNCTION：分区函数。
    - PARTITION_SCHEME：分区方案。
    - TABLE_COLLATION：表的排序规则。
    - EXTENSIONS：插件。
  jobs.[N].compare_result.objects_compare_overview_info.compare_results.[N].source_count
    integer    源数量。
  jobs.[N].compare_result.objects_compare_overview_info.compare_results.[N].target_count
    integer    目标数量。
  jobs.[N].compare_result.objects_compare_overview_info.compare_results.[N].status
    string    对比结果。取值：
    - CONSISTENT：一致。
    - INCONSISTENT：不一致。
    - COMPARING：正在对比。
    - WAITING_FOR_COMPARISON：等待对比。
    - FAILED_TO_COMPARE：对比失败。
    - TARGET_DB_NOT_EXIST：目标库不存在。
    - CAN_NOT_COMPARE：无法对比。
  jobs.[N].compare_result.objects_compare_overview_info.start_time
    string    对比任务开始时间。
  jobs.[N].compare_result.objects_compare_overview_info.status
    string    对比任务状态。取值：
    - RUNNING：运行中。
    - WAITING_FOR_RUNNING：等待启动中。
    - SUCCESSFUL：完成。
    - FAILED：失败。
    - CANCELLED：已取消。
  jobs.[N].compare_result.objects_compare_overview_info.export_status
    string    导出比对结果状态。
  jobs.[N].compare_result.objects_compare_overview_info.report_remain_seconds
    integer    导出比对结果有效期剩余时间。
  jobs.[N].compare_result.objects_compare_overview_info.compare_job_id
    string    对比任务ID。
  jobs.[N].compare_result.objects_compare_overview_info.error_msg
    string    失败原因。
  jobs.[N].compare_result.objects_compare_detail_infos.[N].source_db_value
    string    源库对比值。
  jobs.[N].compare_result.objects_compare_detail_infos.[N].target_db_value
    string    目标库对比值。
  jobs.[N].compare_result.objects_compare_detail_infos.[N].source_db_name
    string    源库名称。
  jobs.[N].compare_result.objects_compare_detail_infos.[N].target_db_name
    string    目标库名称。
  jobs.[N].compare_result.objects_compare_detail_infos.[N].error_message
    string    失败原因。
  jobs.[N].compare_result.data_compare_task_list.[N].id
    string    对比任务ID。
  jobs.[N].compare_result.data_compare_task_list.[N].type
    string    对比类型。
    - object：对象对比。
    - lines：行对比。
    - contents：内容对比。
  jobs.[N].compare_result.data_compare_task_list.[N].start_time
    string    开始时间。
  jobs.[N].compare_result.data_compare_task_list.[N].end_time
    string    结束时间。
  jobs.[N].compare_result.data_compare_task_list.[N].status
    string    对比任务的状态。取值：
    - RUNNING：运行中。
    - WAITING_FOR_RUNNING：等待启动中。
    - SUCCESSFUL：完成。
    - FAILED：失败。
    - CANCELLED：已取消。
    - TIMEOUT_INTERRUPT：超时中断。
    - FULL_DOING：全量校验中。
    - INCRE_DOING：增量校验中。
  jobs.[N].compare_result.data_compare_task_list.[N].compute_type
    string    对比计算资源。
    - db
    - drs
  jobs.[N].compare_result.data_compare_task_list.[N].export_status
    string    导出比对结果状态。
    - INIT：初始状态。
    - EXPORTING：比对结果导出中。
    - EXPORT_COMPLETE：比对结果导出完成。
    - EXPORT_COMMON_FAILED：比对结果导出失败。
  jobs.[N].compare_result.data_compare_task_list.[N].report_remain_seconds
    integer    导出比对结果有效期剩余时间。
  jobs.[N].compare_result.data_compare_task_list.[N].compare_job_tag.{*}
    string    对比任务的标签。
  jobs.[N].compare_result.data_compare_task_list.[N].options.{*}
    string    对比任务选项。
  jobs.[N].compare_result.data_compare_task_list.[N].error_msg
    string    失败原因。
  jobs.[N].compare_result.data_compare_task_list.[N].dynamic_compare_delay
    integer    动态比对时延。
  jobs.[N].compare_result.line_compare_overview_infos.[N].source_db_name
    string    源库库名。
  jobs.[N].compare_result.line_compare_overview_infos.[N].target_db_name
    string    目标库库名。
  jobs.[N].compare_result.line_compare_overview_infos.[N].status
    string    行对比结果。取值：
    - CONSISTENT：一致。
    - INCONSISTENT：不一致。
    - COMPARING：正在对比。
    - WAITING_FOR_COMPARISON：等待对比。
    - FAILED_TO_COMPARE：对比失败。
    - TARGET_DB_NOT_EXIST：目标库不存在。
    - CAN_NOT_COMPARE：无法对比。
  jobs.[N].compare_result.line_compare_detail_infos.[N].source_table_name
    string    源库表名称。
  jobs.[N].compare_result.line_compare_detail_infos.[N].source_row_num
    string    源库表行数。
  jobs.[N].compare_result.line_compare_detail_infos.[N].target_table_name
    string    目标库表名称。
  jobs.[N].compare_result.line_compare_detail_infos.[N].target_row_num
    string    目标库表行数。
  jobs.[N].compare_result.line_compare_detail_infos.[N].difference_row_num
    string    差异值。
  jobs.[N].compare_result.line_compare_detail_infos.[N].status
    string    对比结果。取值：
    - CONSISTENT：一致。
    - INCONSISTENT：不一致。
    - COMPARING：正在对比。
    - WAITING_FOR_COMPARISON：等待对比。
    - FAILED_TO_COMPARE：对比失败。
    - TARGET_DB_NOT_EXIST：目标库不存在。
    - CAN_NOT_COMPARE：无法对比。
  jobs.[N].compare_result.line_compare_detail_infos.[N].message
    string    信息。
  jobs.[N].compare_result.content_compare_overview_infos.[N].source_db
    string    源库库名。
  jobs.[N].compare_result.content_compare_overview_infos.[N].target_db
    string    目标库库名。
  jobs.[N].compare_result.content_compare_overview_infos.[N].status
    string    对比结果。取值：
    - CONSISTENT：一致。
    - INCONSISTENT：不一致。
    - COMPARING：正在对比。
    - WAITING_FOR_COMPARISON：等待对比。
    - FAILED_TO_COMPARE：对比失败。
    - TARGET_DB_NOT_EXIST：目标库不存在。
    - CAN_NOT_COMPARE：无法对比。
    - WAIT_FOR_COMPARE：命令已下发，等待对比结果。
    - CANCELED：已取消。
  jobs.[N].compare_result.content_compare_overview_infos.[N].compare_result
    boolean    对比结果。
  jobs.[N].compare_result.content_compare_detail_infos.[N].source_db
    string    源库库名。
  jobs.[N].compare_result.content_compare_detail_infos.[N].target_db
    string    目标库库名。
  jobs.[N].compare_result.content_compare_detail_infos.[N].source_table_name
    string    源库表名。
  jobs.[N].compare_result.content_compare_detail_infos.[N].target_table_name
    string    目标库表名。
  jobs.[N].compare_result.content_compare_detail_infos.[N].source_row_num
    integer    源库表行数。
  jobs.[N].compare_result.content_compare_detail_infos.[N].target_row_num
    integer    目标库表行数。
  jobs.[N].compare_result.content_compare_detail_infos.[N].difference_row_num
    integer    对比不一致行数。
  jobs.[N].compare_result.content_compare_detail_infos.[N].line_compare_result
    boolean    行对比结果。取值：
    - true：一致。
    - false：不一致。
  jobs.[N].compare_result.content_compare_detail_infos.[N].content_compare_result
    boolean    内容对比结果。取值：
    - true：一致。
    - false：不一致。
  jobs.[N].compare_result.content_compare_detail_infos.[N].message
    string    失败原因。
  jobs.[N].compare_result.content_diff_detail_info.count
    integer    数量。
  jobs.[N].compare_result.content_diff_detail_info.target_meta_is_null
    integer    对比不一致详情：只有源库存在。
  jobs.[N].compare_result.content_diff_detail_info.source_meta_is_null
    integer    对比不一致详情：只有目标库存在。
  jobs.[N].compare_result.content_diff_detail_info.source_target_meta_not_null
    integer    对比不一致详情：源和目标端均存在。
  jobs.[N].compare_result.content_diff_detail_info.contents_infos.[N].source_key_value.[N]
    array<string>    源库KEY值。
  jobs.[N].compare_result.content_diff_detail_info.contents_infos.[N].target_key_value.[N]
    array<string>    目标库KEY值。
  jobs.[N].compare_result.content_diff_detail_info.contents_infos.[N].source_select_sql
    string    查询源库SQL。
  jobs.[N].compare_result.content_diff_detail_info.contents_infos.[N].target_select_sql
    string    查询目标库SQL。
  jobs.[N].support_import_file_resp.file_size
    string    文件导入阈值。
  jobs.[N].support_import_file_resp.previous_select
    string    上一次选择对象的方式。
  jobs.[N].instance_features.{*}
    string    **参数解释**：
    
    由开关和版本共同控制的任务级别的功能列表，格式为key/value键值对。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及
    
    **默认取值**：
    
    不涉及
  jobs.[N].task_version
    string    **参数解释**：
    
    任务版本，标识当前数据复制任务所使用的版本号。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  jobs.[N].connection_management.driver_management.driver_name
    string    驱动名称。
  jobs.[N].public_ip_list.[N].id
    string    指定公网IP的ID。
  jobs.[N].public_ip_list.[N].public_ip
    string    指定公网IP。
  jobs.[N].public_ip_list.[N].type
    string    指定公网IP绑定任务的类型：
    - 主备任务：主是master，备是slave。
    - 其他固定为master。
  jobs.[N].bind_public_ip_state
    string    **参数解释**：
    
    是否成功绑定公网IP，标识为任务绑定公网IP操作的执行结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - SUCCESS：成功
    - FAILED：失败
    
    **默认取值**：
    
    不涉及
  jobs.[N].children.[N].id
    string    子任务ID。
  jobs.[N].children.[N].name
    string    子任务名称。
  jobs.[N].is_writable
    string    **参数解释**：
    
    解除目标库只读操作后，目标库解除只读是否成功。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - pending：目标库解除操作进行中
    - success：目标库解除只读操作成功
    
    **默认取值**：
    
    不涉及
  jobs.[N].diagnoses.[N].score
    integer    得分。
  jobs.[N].diagnoses.[N].status
    string    状态。
    - INIT：初始化。
    - RUNNING：诊断中。
    - SUCCESS：诊断完成。
    - FAILED：诊断失败。
  jobs.[N].diagnoses.[N].progress
    integer    进度。
  jobs.[N].diagnoses.[N].error_msg
    string    失败原因。
  jobs.[N].diagnoses.[N].start_time
    string    开始时间。
  jobs.[N].diagnoses.[N].end_time
    string    结束时间。
  jobs.[N].diagnoses.[N].total
    integer    诊断项总数。
  jobs.[N].diagnoses.[N].normal_count
    integer    正常数量。
  jobs.[N].diagnoses.[N].abnormal_count
    integer    异常数量。
  jobs.[N].diagnoses.[N].alarm_count
    integer    告警数量。
  jobs.[N].diagnoses.[N].failure_count
    integer    失败数量。
  jobs.[N].diagnoses.[N].timeout_count
    integer    超时数量。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].item.category
    string    诊断项类别。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].item.name
    string    诊断项名称。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].item.weight
    number    诊断项权重。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].state
    string    诊断项状态。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].result_list.[N].key
    string    内容key。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].result_list.[N].value
    string    结果值。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].result_list.[N].is_multi_language
    boolean    结果值是否需要国际化。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].result_list.[N].module_name
    string    模块名称。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].result_list.[N].level
    string    等级。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].suggestion_list.[N].content
    string    诊断建议内容。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].score
    integer    诊断项得分。
  jobs.[N].diagnoses.[N].diagnosis_results.[N].time
    string    完成时间。
  jobs.[N].repair_progress_info.status
    string    修复状态。
    取值："FAILED", "SUCCEEDED", "FINISHED", "SUCCESS"
  jobs.[N].repair_progress_info.progress
    string    修复进度，百分比。
  jobs.[N].repair_progress_info.error_msg
    string    错误信息。
  jobs.[N].repair_progress_info.count
    integer    总数。
  jobs.[N].repair_progress_info.repair_progress_details.query_id
    string    对比任务ID。
  jobs.[N].repair_progress_info.repair_progress_details.db_name
    string    库名。
  jobs.[N].repair_progress_info.repair_progress_details.schema_name
    string    schema名。
  jobs.[N].repair_progress_info.repair_progress_details.table_name
    string    表名。
  jobs.[N].repair_progress_info.repair_progress_details.total_row_count
    integer    总行数。
  jobs.[N].repair_progress_info.repair_progress_details.complete_row_count
    integer    完成行数。
  jobs.[N].repair_progress_info.repair_progress_details.filter_row_count
    integer    过滤行数。
  jobs.[N].repair_progress_info.repair_progress_details.repaired_row_count
    integer    已修复行数。
  jobs.[N].repair_progress_info.repair_progress_details.failed_row_count
    integer    失败行数。
  jobs.[N].repair_progress_info.repair_progress_details.repair_status
    integer    修复状态。
  jobs.[N].repair_progress_info.repair_progress_details.start_time
    string    开始时间。
  jobs.[N].repair_progress_info.repair_progress_details.update_time
    string    更新时间。
  jobs.[N].repair_detail_info.count
    integer    总数。
  jobs.[N].repair_detail_info.repair_details.[N].source_meta
    string    源表标志列值。
  jobs.[N].repair_detail_info.repair_details.[N].target_meta
    string    目标表标志列值。
  jobs.[N].repair_detail_info.repair_details.[N].repair_sql_state
    integer    修复SQL状态。
  jobs.[N].repair_detail_info.repair_details.[N].repair_sql_info
    string    修复SQL。
  jobs.[N].repair_export_status
    string    **参数解释**：
    
    修复SQL导出状态，标识数据修复SQL文件的导出进度。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - INIT：初始状态
    - EXPORTING：比对结果导出中
    - EXPORT_COMPLETE：比对结果导出完成
    - EXPORT_COMMON_FAILED：比对结果导出失败
    
    **默认取值**：
    
    不涉及
  jobs.[N].job_kernel_direction
    string    **参数解释**：
    
    灾备内核方向，非倒换中与job_direction取值相同，倒换中与job_direction取值相反。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    
    **默认取值**：
    
    不涉及
  jobs.[N].sync_mode
    string    同步模式
    DB_LEVEL：库级
    SCHEMA_LEVEL：schema级
    TABLE_LEVEL：表级
    FILE_IMPORT：文件导入
    INSTANCE_LEVEL：实例级
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "alarm_notify": {
        "alarm_to_user": true,
        "delay_time": 60,
        "topic_urn": "urn:smn:cn-north-4:f2c2468c3ee7410c862a461ca073d2f2:test"
      },
      "base_info": {
        "charging_mode": "on_demand",
        "description": "",
        "engine_type": "oracle-to-gaussdbv5",
        "enterprise_project_id": "0",
        "expired_days": 14,
        "job_direction": "up",
        "job_type": "sync",
        "name": "DRS-1234",
        "net_type": "eip",
        "tags": [
          {
            "key": "test",
            "value": "test"
          }
        ],
        "task_type": "FULL_INCR_TRANS"
      },
      "create_time": "2022-11-07T16:15:18Z",
      "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
      "node_info": {
        "spec": {
          "node_type": "medium"
        }
      },
      "policy_config": {
        "ddl_trans": false
      },
      "source_endpoint": [
        {
          "db_type": "oracle",
          "endpoint": {
            "db_name": "serviceName.orcl",
            "db_port": "1521",
            "db_user": "ORACLE_USER",
            "endpoint_name": "oracle",
            "id": "f59e6118-da89-4fdb-9b98-65f56709928a",
            "ip": "******"
          },
          "endpoint_role": "so",
          "endpoint_type": "offline",
          "ssl": {
            "ssl_link": false
          }
        }
      ],
      "speed_limit": [
        {
          "begin": "16:00",
          "end": "15:59",
          "speed": "10"
        }
      ],
      "status": "CONFIGURATION",
      "target_endpoint": [
        {
          "cloud": {
            "az_code": "cn-north-4a,cn-north-4g,cn-north-4c",
            "project_id": "9dc8c0f3f74c4dbb23c29cf0318ee561",
            "region": "cn-north-4"
          },
          "db_type": "gaussdbv5",
          "endpoint": {
            "db_user": "root",
            "endpoint_name": "cloud_gaussdbv5",
            "id": "10deb576-8885-473b-a213-4d76e668dc0d",
            "instance_id": "c2c7579bc09c490b9d8009db715aeb0ain14"
          },
          "endpoint_role": "ta",
          "endpoint_type": "cloud",
          "vpc": {
            "security_group_id": "039a3s89-665a-43e2-9b4f-bda7d9ee148d",
            "subnet_id": "2cb54324-ae63-4fbb-85b7-7d59f4a88f8f",
            "vpc_id": "2cb5d364-ae63-4fbb-85b7-7d59f4a88f8f"
          }
        }
      ]
    },
    {
      "base_info": {
        "charging_mode": "on_demand",
        "description": "",
        "engine_type": "oracle-to-gaussdbv5",
        "enterprise_project_id": "0",
        "expired_days": 14,
        "job_direction": "up",
        "job_type": "sync",
        "name": "DRS-2345",
        "net_type": "vpn",
        "tags": [
          {
            "key": "test",
            "value": "test"
          }
        ],
        "task_type": "FULL_INCR_TRANS"
      },
      "create_time": "2022-11-05T15:32:22Z",
      "id": "dc6016cf-f3b6-4c2d-b4d7-5084b0fjb20r",
      "node_info": {
        "spec": {
          "node_type": "high"
        }
      },
      "policy_config": {
        "ddl_trans": false
      },
      "source_endpoint": [
        {
          "db_type": "oracle",
          "endpoint": {
            "db_name": "serviceName.orcl",
            "db_port": "1521",
            "db_user": "ORACLE_USER",
            "endpoint_name": "oracle",
            "id": "6a2aea81-c01d-4313-b93e-6a17f9351c51",
            "ip": "******"
          },
          "endpoint_role": "so",
          "endpoint_type": "offline",
          "ssl": {
            "ssl_link": false
          }
        }
      ],
      "status": "INCRE_TRANSFER_STARTED",
      "target_endpoint": [
        {
          "cloud": {
            "az_code": "cn-north-4a,cn-north-4g,cn-north-4c",
            "project_id": "9dc8c0f3f74c4dbb23c29cf0318ee561",
            "region": "cn-north-4"
          },
          "db_type": "gaussdbv5",
          "endpoint": {
            "db_user": "root",
            "endpoint_name": "cloud_gaussdbv5",
            "id": "f59e6118-da89-4fdb-9b98-65f56709928a",
            "instId": "c2c7579bc09c490b9d8009db715aeb0ain14"
          },
          "endpoint_role": "ta",
          "endpoint_type": "cloud",
          "ssl": {
            "ssl_link": false
          },
          "vpc": {
            "security_group_id": "039a3s89-665a-43e2-9b4f-bda7d9ee148d",
            "subnet_id": "2cb54324-ae63-4fbb-85b7-7d59f4a88f8f",
            "vpc_id": "2cb5d364-ae63-4fbb-85b7-7d59f4a88f8f"
          }
        }
      ]
    }
  ],
  "total_count": 2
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
