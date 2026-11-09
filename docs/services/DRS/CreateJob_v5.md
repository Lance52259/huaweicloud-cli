# CreateJob

创建单个任务，根据请求参数不同，可以创建单个实时迁移、实时同步任务。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job.node_info.spec.node_type
    required    string    body    **参数解释**：
    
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
  --job.source_endpoint.[N].db_type
    required    string    body    **参数解释**：
    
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
  --job.source_endpoint.[N].endpoint.db_password
    required    string    body    数据库密码。
  --job.source_endpoint.[N].endpoint.db_user
    required    string    body    数据库用户名。
  --job.source_endpoint.[N].endpoint.endpoint_name
    required    string    body    数据库场景类型。取值：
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
  --job.source_endpoint.[N].endpoint_role
    required    string    body    **参数解释**：
    
    数据库实例角色，标识该数据库在数据复制任务中是源端还是目标端。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - so：源库
    - ta：目标库
    
    **默认取值**：
    
    不涉及
  --job.source_endpoint.[N].endpoint_type
    required    string    body    **参数解释**：
    
    数据库实例类型，标识数据库的部署方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - offline：自建数据库
    - ecs：华为云ECS自建数据库
    - cloud：华为云数据库
    
    **默认取值**：
    
    不涉及
  --job.target_endpoint.[N].db_type
    required    string    body    **参数解释**：
    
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
  --job.target_endpoint.[N].endpoint.db_password
    required    string    body    数据库密码。
  --job.target_endpoint.[N].endpoint.db_user
    required    string    body    数据库用户名。
  --job.target_endpoint.[N].endpoint.endpoint_name
    required    string    body    数据库场景类型。取值：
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
  --job.target_endpoint.[N].endpoint_role
    required    string    body    **参数解释**：
    
    数据库实例角色，标识该数据库在数据复制任务中是源端还是目标端。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - so：源库
    - ta：目标库
    
    **默认取值**：
    
    不涉及
  --job.target_endpoint.[N].endpoint_type
    required    string    body    **参数解释**：
    
    数据库实例类型，标识数据库的部署方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - offline：自建数据库
    - ecs：华为云ECS自建数据库
    - cloud：华为云数据库
    
    **默认取值**：
    
    不涉及
  --job.base_info.charging_mode
    optional    string    body    **参数解释**：
    
    任务的计费模式，指定数据复制任务的付费方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - period：包周期
    - on_demand：按需
    
    **默认取值**：
    
    on_demand
  --job.base_info.description
    optional    string    body    **参数解释**：
    
    任务描述，用于对数据复制任务添加补充说明信息。
    
    **约束限制**：
    
    - 长度不能超过256位。
    - 不能包含!<>&'"\特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --job.base_info.engine_type
    optional    string    body    **参数解释**：
    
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
  --job.base_info.enterprise_project_id
    optional    string    body    **参数解释**：
    
    企业项目ID，用于按企业项目过滤查询结果。
    
    **约束限制**：
    
    - 不传值时设置为null，不能设置为空字符串。
    - 当企业项目开关打开时，可以传值。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    "0"，表示default企业项目
  --job.base_info.expired_days
    optional    string    body    任务处于异常状态一段时间后，将会自动结束。单位为天。(范围14-100)，不传默认为14天。
  --job.base_info.is_open_fast_clean
    optional    boolean    body    **参数解释**：
    
    是否开启云数据库RDS for MySQL/MariaDB的binlog快速清理，开启后可自动清理已同步的binlog以释放磁盘空间。
    
    **约束限制**：
    
    - 仅MySQL/MariaDB引擎类型适用。
    
    **取值范围**：
    
    - true：开启binlog快速清理
    - false：不开启binlog快速清理
    
    **默认取值**：
    
    false
  --job.base_info.job_direction
    optional    string    body    **参数解释**：
    
    任务的迁移方向。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - up：入云，灾备场景时对应本云为备
    - down：出云，灾备场景时对应本云为主
    - non-dbs：自建
    
    **默认取值**：
    
    不涉及
  --job.base_info.job_type
    optional    string    body    **参数解释**：
    
    DRS任务场景类型，用于区分不同的数据复制场景。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - migration：实时迁移
    - sync：实时同步
    
    **默认取值**：
    
    不涉及
  --job.base_info.multi_write
    optional    boolean    body    **参数解释**：
    
    灾备类型是否双主灾备，指定灾备场景下是否启用双向写入功能。
    
    **约束限制**：
    
    - job_type为cloudDataGuard时必填。
    
    **取值范围**：
    
    - true：双主灾备
    - false：非双主灾备
    
    **默认取值**：
    
    false
  --job.base_info.name
    optional    string    body    **参数解释**：
    
    任务名称，用于标识和区分不同的数据复制任务。
    
    **约束限制**：
    
    - 长度在4到50位之间，不区分大小写。
    - 可以包含字母、数字、中划线或下划线，不能包括其他特殊字符。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --job.base_info.net_type
    optional    string    body    **参数解释**：
    
    任务使用的网络类型。
    
    **约束限制**：
    
    - 灾备场景不支持选择VPC网络。
    
    **取值范围**：
    
    - eip：公网网络
    - vpc：VPC网络
    - vpn：VPN、专线网络
    
    **默认取值**：
    
    不涉及
  --job.base_info.start_time
    optional    string    body    **参数解释**：
    
    任务定时启动时间，设置后任务将在指定时间自动启动。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
  --job.base_info.tags.[N].key
    optional    string    body    标签键。
    约束：最大长度36，只能包含字母、数字、下划线、中划线和中文。
  --job.base_info.tags.[N].value
    optional    string    body    标签值。标签的值可以包含任意语种字母、数字、空格和_ . : / = + - @。
  --job.base_info.task_type
    optional    string    body    **参数解释**：
    
    任务迁移模式，指定数据复制任务的执行方式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - FULL_TRANS：全量迁移，仅迁移历史数据
    - FULL_INCR_TRANS：全量+增量迁移，先迁移历史数据再持续同步增量
    - INCR_TRANS：增量迁移，仅同步数据变更
    
    **默认取值**：
    
    不涉及
  --job.node_info.base_info.arch
    optional    string    body    CPU架构。取值：
    - x86
    - arm
  --job.node_info.base_info.availability_zone
    optional    string    body    可用区ID。
    约束：对于任务实例类型不是单机的实例，需要分别为实例所有节点指定可用区，并用“,”英文逗号隔开。示例：
    - 实例类型为single："cn-north-4a"
    - 实例类型为ha："cn-north-4a,cn-north-4b"
  --job.node_info.base_info.instance_type
    optional    string    body    实例类型。取值：
    - single：单机。
    - ha：主备。
  --job.node_info.base_info.role
    optional    string    body    任务主备角色。
  --job.node_info.base_info.status
    optional    string    body    状态。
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
  --job.node_info.vpc.custom_node_ip
    optional    string    body    指定创建任务实例IP地址，多个IP端口之间请用“,”英文逗号分隔，目前仅支持设置IPv4地址，获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找子网的网段，选择未被占用的IP 。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询私有IP列表，选择“device_owner”为空的私有IP。
  --job.node_info.vpc.security_group_id
    optional    string    body    任务实例所在的安全组ID。
  --job.node_info.vpc.subnet_id
    optional    string    body    任务实例所在子网ID。
  --job.node_info.vpc.vpc_id
    optional    string    body    任务实例所在虚拟私有云ID。
  --job.period_order.is_auto_renew
    optional    integer    body    是否自动续订。取值：
    - 0：否（默认值，需要客户手动去支付）。
    - 1：是（自动支付）。
  --job.period_order.period_num
    optional    integer    body    订购周期数。根据period_type取值不同，代表不同周期数，例如：
    - 当period_type为2时，period_num为1代表1月。
    - 当period_type为3时，period_num为1代表1年。
  --job.period_order.period_type
    optional    integer    body    订购周期类型。取值：
    - 2：月。
    - 3：年。
  --job.public_ip_list.[N].id
    optional    string    body    指定公网IP的ID。
  --job.public_ip_list.[N].public_ip
    optional    string    body    指定公网IP。
  --job.public_ip_list.[N].type
    optional    string    body    指定公网IP绑定任务的类型：
    - 主备任务：主是master，备是slave。
    - 其他固定为master。
  --job.source_endpoint.[N].cloud.az_code
    optional    string    body    数据库所在可用分区（AZ）名称。
  --job.source_endpoint.[N].cloud.project_id
    optional    string    body    租户在某一Region下的Project ID。 获取方法请参见获取项目ID。
  --job.source_endpoint.[N].cloud.region
    optional    string    body    区域ID，当数据库实例类型为ecs（华为云ECS自建数据库），cloud（华为云数据库）时为必填项。获取方法请参见地区和终端节点。
    注意：当该Region下存在子项目时，Region ID为区域项目ID与子项目ID，由“_”下划线拼接，例如：cn-north-4_abc。
  --job.source_endpoint.[N].config.is_target_readonly
    optional    boolean    body    目标实例是否设置为为只读。
    - MySQL迁移和灾备，且job_direction为up时设置有效。（灾备场景下，单主灾备且本云为备为必填且为true，不填默认设置为true）。
  --job.source_endpoint.[N].config.node_num
    optional    integer    body    Redis集群到GeminiDB Redis迁移场景填写，连接源端Redis集群的子任务个数，输入值在1到16之间，且输入值不能大于源端Redis集群的分片个数，请根据源端Redis集群的规模合理选择。建议集群的每4个分片设置1个源端分片个数，即每1个子任务连接源端集群的4个分片。
  --job.source_endpoint.[N].customized_dns.dns_ip
    optional    string    body    设置客户自定义DNS IP。
  --job.source_endpoint.[N].customized_dns.is_set_dns
    optional    boolean    body    是否设置客户自定义DNS。
  --job.source_endpoint.[N].customized_dns.set_dns_action
    optional    string    body    设置客户自定义DNS的行为。
    - add：新增客户自定义DNS IP。
    - keep：保持客户自定义DNS IP。
    - update：更新客户自定义DNS IP（当DNS IP变化时更新生效）。
    - recover：还原系统默认DNS IP（还原时可能会导致域名解析失败，请谨慎操作）。
  --job.source_endpoint.[N].endpoint.db_name
    optional    string    body    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  --job.source_endpoint.[N].endpoint.db_port
    optional    string    body    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  --job.source_endpoint.[N].endpoint.id
    optional    string    body    数据库信息ID。
  --job.source_endpoint.[N].endpoint.instance_id
    optional    string    body    华为云数据库实例ID。
  --job.source_endpoint.[N].endpoint.instance_name
    optional    string    body    华为云数据库实例名称。
  --job.source_endpoint.[N].endpoint.ip
    optional    string    body    数据库IP。
    约束：
    - 数据库为自建MongoDB时，数据库IP与端口之间用“:”英文冒号拼接，多个值之间请用“,”英文逗号隔开，最多支持填写3个IP地址或域名。
    - 数据库为DDS实例时，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔。
    - 数据库为Redis集群时，请填写源端Redis集群所有分片的IP地址和对应端口，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔，并且推荐填写集群分片的Slave节点的IP地址。最多支持填写32个IP地址或域名，多个值之间请用英文逗号隔开。
    示例：
    - MySQL：ip
    - MongoDB：ip:port,ip:port,ip:port
    - DDS：ip:port,ip:port
     - Redis集群：ip:port,ip:port
  --job.source_endpoint.[N].ssl.ssl_cert_check_sum
    optional    string    body    SSL证书内容checksum值，后端校验，源库安全连接必选。
  --job.source_endpoint.[N].ssl.ssl_cert_key
    optional    string    body    SSL证书内容，用base64加密。
  --job.source_endpoint.[N].ssl.ssl_cert_name
    optional    string    body    SSL证书名字。
  --job.source_endpoint.[N].ssl.ssl_cert_password
    optional    string    body    SSL证书密码，证书文件后缀为.p12时必填。
  --job.source_endpoint.[N].ssl.ssl_link
    optional    boolean    body    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  --job.source_endpoint.[N].vpc.security_group_id
    optional    string    body    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  --job.source_endpoint.[N].vpc.subnet_id
    optional    string    body    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  --job.source_endpoint.[N].vpc.vpc_id
    optional    string    body    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
  --job.target_endpoint.[N].cloud.az_code
    optional    string    body    数据库所在可用分区（AZ）名称。
  --job.target_endpoint.[N].cloud.project_id
    optional    string    body    租户在某一Region下的Project ID。 获取方法请参见获取项目ID。
  --job.target_endpoint.[N].cloud.region
    optional    string    body    区域ID，当数据库实例类型为ecs（华为云ECS自建数据库），cloud（华为云数据库）时为必填项。获取方法请参见地区和终端节点。
    注意：当该Region下存在子项目时，Region ID为区域项目ID与子项目ID，由“_”下划线拼接，例如：cn-north-4_abc。
  --job.target_endpoint.[N].config.is_target_readonly
    optional    boolean    body    目标实例是否设置为为只读。
    - MySQL迁移和灾备，且job_direction为up时设置有效。（灾备场景下，单主灾备且本云为备为必填且为true，不填默认设置为true）。
  --job.target_endpoint.[N].config.node_num
    optional    integer    body    Redis集群到GeminiDB Redis迁移场景填写，连接源端Redis集群的子任务个数，输入值在1到16之间，且输入值不能大于源端Redis集群的分片个数，请根据源端Redis集群的规模合理选择。建议集群的每4个分片设置1个源端分片个数，即每1个子任务连接源端集群的4个分片。
  --job.target_endpoint.[N].customized_dns.dns_ip
    optional    string    body    设置客户自定义DNS IP。
  --job.target_endpoint.[N].customized_dns.is_set_dns
    optional    boolean    body    是否设置客户自定义DNS。
  --job.target_endpoint.[N].customized_dns.set_dns_action
    optional    string    body    设置客户自定义DNS的行为。
    - add：新增客户自定义DNS IP。
    - keep：保持客户自定义DNS IP。
    - update：更新客户自定义DNS IP（当DNS IP变化时更新生效）。
    - recover：还原系统默认DNS IP（还原时可能会导致域名解析失败，请谨慎操作）。
  --job.target_endpoint.[N].endpoint.db_name
    optional    string    body    指定数据库名称。例如：
    - oracle：serviceName.orcl。
  --job.target_endpoint.[N].endpoint.db_port
    optional    string    body    数据库端口。
    
    约束：输入范围为1-65535之间的整数。
  --job.target_endpoint.[N].endpoint.id
    optional    string    body    数据库信息ID。
  --job.target_endpoint.[N].endpoint.instance_id
    optional    string    body    华为云数据库实例ID。
  --job.target_endpoint.[N].endpoint.instance_name
    optional    string    body    华为云数据库实例名称。
  --job.target_endpoint.[N].endpoint.ip
    optional    string    body    数据库IP。
    约束：
    - 数据库为自建MongoDB时，数据库IP与端口之间用“:”英文冒号拼接，多个值之间请用“,”英文逗号隔开，最多支持填写3个IP地址或域名。
    - 数据库为DDS实例时，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔。
    - 数据库为Redis集群时，请填写源端Redis集群所有分片的IP地址和对应端口，数据库IP与端口之间用“:”英文冒号拼接，多个IP端口之间请用“,”英文逗号分隔，并且推荐填写集群分片的Slave节点的IP地址。最多支持填写32个IP地址或域名，多个值之间请用英文逗号隔开。
    示例：
    - MySQL：ip
    - MongoDB：ip:port,ip:port,ip:port
    - DDS：ip:port,ip:port
     - Redis集群：ip:port,ip:port
  --job.target_endpoint.[N].ssl.ssl_cert_check_sum
    optional    string    body    SSL证书内容checksum值，后端校验，源库安全连接必选。
  --job.target_endpoint.[N].ssl.ssl_cert_key
    optional    string    body    SSL证书内容，用base64加密。
  --job.target_endpoint.[N].ssl.ssl_cert_name
    optional    string    body    SSL证书名字。
  --job.target_endpoint.[N].ssl.ssl_cert_password
    optional    string    body    SSL证书密码，证书文件后缀为.p12时必填。
  --job.target_endpoint.[N].ssl.ssl_link
    optional    boolean    body    是否SSL安全连接。如果数据库启用了SSL安全连接，参数值为true。
  --job.target_endpoint.[N].vpc.security_group_id
    optional    string    body    数据库实例所在的安全组ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
  --job.target_endpoint.[N].vpc.subnet_id
    optional    string    body    数据库实例所在子网ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询子网列表。
  --job.target_endpoint.[N].vpc.vpc_id
    optional    string    body    数据库实例所在的虚拟私有云ID，获取方法如下：
    方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询VPC列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS CreateJob/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CreateJob/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "job": {
      "base_info": {
        "charging_mode": "period",
        "description": "string",
        "engine_type": "oracle-to-gaussdbv5",
        "enterprise_project_id": "string",
        "expired_days": "14",
        "is_open_fast_clean": true,
        "job_direction": "up",
        "job_type": "migration",
        "multi_write": "",
        "name": "DRS-0001",
        "net_type": "",
        "start_time": "string",
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "task_type": "FULL_TRANS"
      },
      "node_info": {
        "base_info": {
          "arch": "x86",
          "availability_zone": "string",
          "instance_type": "single",
          "role": "string",
          "status": "string"
        },
        "spec": {
          "node_type": "micro"
        },
        "vpc": {
          "custom_node_ip": "string",
          "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
          "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
          "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
        }
      },
      "period_order": {
        "is_auto_renew": 0,
        "period_num": 0,
        "period_type": 2
      },
      "public_ip_list": [
        {
          "id": "string",
          "public_ip": "string",
          "type": "master"
        }
      ],
      "source_endpoint": [
        {
          "cloud": {
            "az_code": "cn-north-4a：华北-北京四-可用区1",
            "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
            "region": "cn-north-4：华北-北京四，cn-east-3：华东-上海一，cn-south-1：华南-广州"
          },
          "config": {
            "is_target_readonly": true,
            "node_num": 0
          },
          "customized_dns": {
            "dns_ip": "string",
            "is_set_dns": true,
            "set_dns_action": "add"
          },
          "db_type": "oracle",
          "endpoint": {
            "db_name": "string",
            "db_password": "******",
            "db_port": "3306",
            "db_user": "root",
            "endpoint_name": "oracle",
            "id": "string",
            "instance_id": "string",
            "instance_name": "string",
            "ip": "MySQL:ip;MongoDB:ip:port,ip:port,ip:port;DDS:ip:port,ip:port;Redis集群：ip:port,ip:port;"
          },
          "endpoint_role": "so",
          "endpoint_type": "offline",
          "ssl": {
            "ssl_cert_check_sum": "string",
            "ssl_cert_key": "string",
            "ssl_cert_name": "string",
            "ssl_cert_password": "string",
            "ssl_link": true
          },
          "vpc": {
            "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
            "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
            "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
          }
        }
      ],
      "target_endpoint": [
        {
          "cloud": {
            "az_code": "cn-north-4a：华北-北京四-可用区1",
            "project_id": "054ba152d480d55b2f5dc0069e7ddef0",
            "region": "cn-north-4：华北-北京四，cn-east-3：华东-上海一，cn-south-1：华南-广州"
          },
          "config": {
            "is_target_readonly": true,
            "node_num": 0
          },
          "customized_dns": {
            "dns_ip": "string",
            "is_set_dns": true,
            "set_dns_action": "add"
          },
          "db_type": "oracle",
          "endpoint": {
            "db_name": "string",
            "db_password": "******",
            "db_port": "3306",
            "db_user": "root",
            "endpoint_name": "oracle",
            "id": "string",
            "instance_id": "string",
            "instance_name": "string",
            "ip": "MySQL:ip;MongoDB:ip:port,ip:port,ip:port;DDS:ip:port,ip:port;Redis集群：ip:port,ip:port;"
          },
          "endpoint_role": "so",
          "endpoint_type": "offline",
          "ssl": {
            "ssl_cert_check_sum": "string",
            "ssl_cert_key": "string",
            "ssl_cert_name": "string",
            "ssl_cert_password": "string",
            "ssl_link": true
          },
          "vpc": {
            "security_group_id": "2a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
            "subnet_id": "54886391-4bf0-443a-8145-e2bfacfdf5ca",
            "vpc_id": "ab155e40-35f2-4463-b22b-c67a56e2fbb9"
          }
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS CreateJob/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务ID。
  name
    string    任务名称。
  status
    string    任务状态。
  create_time
    string    任务创建时间。
  is_clone_job
    string    是否为克隆任务。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2022-11-07T16:15:18Z",
  "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "is_clone_job": "false",
  "name": "DRS-1234",
  "status": "CREATING"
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
