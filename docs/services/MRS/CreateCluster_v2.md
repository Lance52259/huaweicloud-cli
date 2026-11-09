# CreateCluster

创建一个MRS集群。使用接口前，您需要先获取下的资源信息。
- 通过VPC创建或查询VPC、子网
- 通过ECS创建或查询密钥对
- 通过[终端节点](https://support.huaweicloud.com/api-mrs/mrs_02_0003.html)获取区域信息
- 参考[MRS服务支持的组件](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)获取MRS版本及对应版本支持的组件信息

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    body    可用分区名称，不支持多AZ集群。
    可用分区信息请参见[终端节点](https://support.huaweicloud.com/api-mrs/mrs_02_0003.html)。
  --cluster_name
    required    string    body    集群名称，不允许相同。
    
    只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
  --cluster_type
    required    string    body    集群类型，取值范围：
    - ANALYSIS：分析集群
    - STREAMING：流式集群
    - MIXED：混合集群
    - CUSTOM：自定义集群，仅MRS 3.x版本支持。
  --cluster_version
    required    string    body    集群版本。例如：MRS 3.1.0。
  --components
    required    string    body    组件名称列表，用逗号分隔。支持的组件请参见[获取MRS集群信息](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)页面的“MRS服务支持的组件”内容。
  --login_mode
    required    string    body    节点登录方式。
    - PASSWORD：密码登录，选择此项时，node_root_password不能为空。
    - KEYPAIR：密钥对登录，选择此项时，node_keypair_name不能为空。
  --manager_admin_password
    required    string    body    配置Manager管理员用户的密码。
    - 密码长度应在8～26个字符之间。
    - 至少包含四种字符组合，如大写字母，小写字母，数字，特殊字符（!@$%^-_=+[{}]:,./?），但不能包含空格。
    - 不能与用户名或者倒序用户名相同。
  --node_groups.[N].group_name
    required    string    body    节点组名称，最大长度64，支持大小写英文、数字以及“_”。节点组配置原则如下：
    - master_node_default_group：Master节点组，所有集群类型均需包含该节点组。
    - core_node_analysis_group：分析Core节点组，分析集群、混合集群均需包含该节点组。
    - core_node_streaming_group：流式Core节点组，流式集群和混合集群均需包含该节点组。
    - task_node_analysis_group：分析Task节点组，分析集群和混合集群可根据需要选择该节点组。
    - task_node_streaming_group：流式Task节点组，流式集群、混合集群可根据需要选择该节点组。
    - node_group{x}：自定义集群节点组，可根据需要添加多个，最多支持添加9个该节点组。
  --node_groups.[N].node_num
    required    integer    body    节点数量，取值范围0～500，Core与Task节点总数最大为500个。
  --node_groups.[N].node_size
    required    string    body    节点的实例规格。
    例如：c3.4xlarge.2.linux.bigdata。实例规格详细说明请参见[MRS所使用的弹性云服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9006.html)和[MRS所使用的裸金属服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9001.html)。
    该参数建议从MRS控制台的集群创建页面获取对应区域对应版本所支持的规格。
  --region
    required    string    body    集群所在区域信息，请参见[终端节点](https://support.huaweicloud.com/api-mrs/mrs_02_0003.html)。
  --safe_mode
    required    string    body    MRS集群运行模式。
    - SIMPLE：普通集群，表示Kerberos认证关闭，用户可使用集群提供的所有功能。
    - KERBEROS：安全集群，表示Kerberos认证开启，普通用户无权限使用MRS集群的“文件管理”和“作业管理”功能，并且无法查看Hadoop、Spark的作业记录以及集群资源使用情况。如果需要使用集群更多功能，需要找Manager的管理员分配权限。
  --subnet_name
    required    string    body    子网名称。
    通过VPC管理控制台获取子网名称：
    1) 登录管理控制台。
    2) 单击“虚拟私有云”，从左侧列表选择虚拟私有云。
    3) 单击对应虚拟私有云所在行的“子网个数”查看子网，获取子网名称。
    “subnet_id”和“subnet_name”必须至少填写一个，当这两个参数同时配置但是不匹配同一个子网时，集群会创建失败，请仔细填写参数。当仅填写“subnet_name”一个参数且VPC下存在同名子网时，创建集群时以VPC平台第一个名称的子网为准。推荐使用“subnet_id”。
  --vpc_name
    required    string    body    子网所在VPC名称。
    通过VPC管理控制台获取名称：
    1) 登录VPC管理控制台。
    2) 单击“虚拟私有云”，从左侧列表选择虚拟私有云。
    在“虚拟私有云”页面的列表中即可获取VPC名称。
  --add_jobs.[N].arguments
    optional    string    body    程序执行的关键参数，该参数由用户程序内的函数指定，MRS只负责参数的传入。
    最多为150000字符，不能包含;|&>'<$特殊字符，可为空。
  --add_jobs.[N].file_action
    optional    string    body    数据导入导出。
    - import
    - export
  --add_jobs.[N].hive_script_path
    optional    string    body    sql程序路径，仅Spark Script和Hive Script作业需要使用此参数。需要满足如下要求：
    - 最多为1023字符，不能包含;|&><'$特殊字符，且不可为空或全空格。
    - 文件可存储于HDFS或者OBS中，不同的文件系统对应的路径存在差异。
        - OBS：以“obs://”开头。不支持KMS加密的文件或程序。
        - HDFS：以“/”开头。
    - 需要以“.sql”结尾，sql不区分大小写。
  --add_jobs.[N].hql
    optional    string    body    HQL脚本语句。
  --add_jobs.[N].input
    optional    string    body    数据输入地址。
    文件可存储于HDFS或者OBS中，不同的文件系统对应的路径存在差异。
    - OBS：以“obs://”开头。不支持KMS加密的文件或程序。
    - HDFS：以“/”开头。
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  --add_jobs.[N].jar_path
    optional    string    body    执行程序Jar包或sql文件地址，需要满足如下要求：
    - 最多为1023字符，不能包含;|&>,<'$特殊字符，且不可为空或全空格。
    - 文件可存储于HDFS或者OBS中，不同的文件系统对应的路径存在差异。
       - OBS：以“obs://”开头。不支持KMS加密的文件或程序。
       - HDFS：以“/”开头。
    - Spark Script需要以“.sql”结尾，MapReduce和Spark Jar需要以“.jar”结尾，sql和jar不区分大小写。
  --add_jobs.[N].job_log
    optional    string    body    作业日志存储地址，该日志信息记录作业运行状态。
    文件可存储于HDFS或者OBS中，不同的文件系统对应的路径存在差异。
    - OBS：以“obs://”开头。
    - HDFS：以“/”开头。
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  --add_jobs.[N].job_name
    optional    string    body    作业名称。
    只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
    说明：
    不同作业的名称允许相同，但不建议设置相同。
  --add_jobs.[N].job_type
    optional    integer    body    作业类型码。
    - 1：MapReduce
    - 2：Spark
    - 3：Hive Script
    - 4：HiveSQL（当前不支持）
    - 5：DistCp，导入、导出数据，（当前不支持）。
    - 6：Spark Script
    - 7：Spark SQL，提交SQL语句，（当前不支持）。
  --add_jobs.[N].output
    optional    string    body    数据输出地址。
    文件可存储于HDFS或者OBS中，不同的文件系统对应的路径存在差异。
    - OBS：以“obs://”开头。
    - HDFS：以“/”开头。
    如果该路径不存在，系统会自动创建。
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  --add_jobs.[N].shutdown_cluster
    optional    boolean    body    作业执行完成后，是否删除集群。
    - true：是
    - false：否
  --add_jobs.[N].submit_job_once_cluster_run
    optional    boolean    body    - true：创建集群同时提交作业
    - false：单独提交作业
    此处应设置为true。
  --auto_create_default_security_group
    optional    boolean    body    是否要创建MRS集群默认安全组，默认为false。
    当指定该参数为true，则无论“security_groups_id”参数是否指定，都会为集群创建默认安全组。
  --bootstrap_scripts.[N].action_stages.[N]
    optional    array<string>    body    枚举值：
    - BEFORE_COMPONENT_FIRST_START: 组件首次启动前
    - AFTER_COMPONENT_FIRST_START: 组件首次启动后
    - BEFORE_SCALE_IN: 缩容前
    - AFTER_SCALE_IN: 缩容后
    - BEFORE_SCALE_OUT: 扩容前
    - AFTER_SCALE_OUT: 扩容后
  --bootstrap_scripts.[N].active_master
    optional    boolean    body    引导操作脚本是否只运行在主Master节点上。
    缺省值为false，表示引导操作脚本可运行在所有Master节点上。
  --bootstrap_scripts.[N].before_component_start
    optional    boolean    body    引导操作脚本执行的时间。目前支持“组件启动前”和“组件启动后”两种类型。
    缺省值为false，表示引导操作脚本在组件启动后执行。
  --bootstrap_scripts.[N].fail_action
    optional    string    body    引导操作脚本执行失败后，是否继续执行后续脚本和创建集群。
    缺省值为errorout,表示终止操作。
    说明：
    建议您在调试阶段设置为“继续”，无论此引导操作是否执行成功，则集群都能继续安装和启动。
    枚举值：
    - continue：继续执行后续脚本。
    - errorout：终止操作。
  --bootstrap_scripts.[N].name
    optional    string    body    引导操作脚本的名称，同一个集群的引导操作脚本名称不允许相同。
    只能由数字、英文字符、空格、中划线和下划线组成，且不能以空格开头。
    可输入的字符串长度为1～64个字符。
  --bootstrap_scripts.[N].nodes.[N]
    optional    array<string>    body    引导操作脚本所执行的节点组名称。
  --bootstrap_scripts.[N].parameters
    optional    string    body    引导操作脚本参数。
  --bootstrap_scripts.[N].start_time
    optional    integer    body    单个引导操作脚本的执行时间。
  --bootstrap_scripts.[N].state
    optional    string    body    单个引导操作脚本的运行状态。 
    - PENDING
    - IN_PROGRESS
    - SUCCESS
    - FAILURE
  --bootstrap_scripts.[N].uri
    optional    string    body    引导操作脚本的路径。设置为OBS桶的路径或虚拟机本地的路径。
    OBS桶的路径：直接手动输入脚本路径。例如输入MRS提供的公共样例脚本路径。示例：obs://bootstrap/presto/presto-install.sh，其中安装dualroles时，presto-install.sh脚本参数为dualroles, 安装worker时，presto-install.sh脚本参数为worker。根据Presto使用习惯，建议您在Active Master节点上安装dualroles，在Core节点上安装worker。
    虚拟机本地的路径：用户需要输入正确的脚本路径。脚本所在的路径必须以‘/’开头，以.sh结尾。
  --charge_info.charge_mode
    optional    string    body    计费模式。
    取值范围：
    - prePaid：预付费，即包年/包月。（创建集群接口现已支持预付费，创建集群并提交作业接口暂不支持预付费。）
    - postPaid：后付费，即按需计费。
  --charge_info.is_auto_pay
    optional    boolean    body    是否自动支付，包周期模式下使用，下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付，默认为手动支付。取值范围：
    - true：自动支付，会自动选择折扣和优惠券进行优惠，然后自动从客户账户中支付，自动支付失败后会生成订单成功、但订单状态为“待支付”，等待客户手动支付。
    - false：手动支付，需要客户手动去支付，客户可以选择折扣和优惠券。
  --charge_info.period_num
    optional    integer    body    周期数，“charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。取值范围：
    - 当“period_type”为“month”时，取值为1~9。
    - 当“period_type”为“year”时，取值为1~3。
  --charge_info.period_type
    optional    string    body    周期类型。取值范围：
    - month：包月。
    - year： 包年。
    - day：按需计费。
  --component_configs.[N].component_name
    optional    string    body    组件名称
  --component_configs.[N].configs.[N].config_file_name
    optional    string    body    配置文件名，仅支持MRS组件配置页面上所展示的文件名。
  --component_configs.[N].configs.[N].key
    optional    string    body    配置名，仅支持MRS组件配置页面上所展示的配置名。
  --component_configs.[N].configs.[N].value
    optional    string    body    配置值
  --eip_address
    optional    string    body    与MRS集群绑定的弹性公网IP，可实现使用弹性公网IP访问Manager的目的。该弹性公网IP必须已经创建且与集群在同一区域。
  --eip_id
    optional    string    body    当“eip_address”配置时，该参数必须配置，用于表示绑定的弹性公网IP的ID。可通过在VPC服务的“网络控制台 > 弹性公网IP和带宽 > 弹性公网IP”页面单击待绑定的弹性公网IP，在基本信息中获取“ID”。
  --enterprise_project_id
    optional    string    body    企业项目ID。
    创建集群时，给集群绑定企业项目ID。
    默认设置为0，表示为default企业项目。
    获取方式请参见《企业管理API参考》的“查询企业项目列表”响应消息表“enterprise_project字段数据结构说明”的“id”。
  --external_datasources.[N].cluster_id
    optional    string    body    关联集群id
  --external_datasources.[N].component_name
    optional    string    body    组件名
  --external_datasources.[N].connector_id
    optional    string    body    数据连接ID值
  --external_datasources.[N].map_id
    optional    integer    body    数据连接关联ID值
  --external_datasources.[N].role_type
    optional    string    body    组件角色类型。
    - hive_metastore：Hive Metastore角色
    - hive_data：Hive角色
    - hbase_data：Hbase角色
    - ranger_data：Ranger角色
  --external_datasources.[N].source_type
    optional    string    body    数据连接类型。
    - LOCAL_DB：本地元数据
    - RDS_POSTGRES：RDS服务PostgreSQL数据库
    - RDS_MYSQL：RDS服务MySQL数据库
    - gaussdb-mysql：云数据库GaussDB(for MySQL)
  --external_datasources.[N].status
    optional    integer    body    数据连接状态。
    - 0：代表正常状态
    - 1：代表使用中
  --is_dec_project
    optional    boolean    body    说明是否为专属云的资源，默认为false。
  --log_collection
    optional    integer    body    集群创建失败时，是否收集失败日志。
    默认设置为1，此时将创建OBS桶仅用于MRS集群创建失败时的日志收集。
    枚举值：
    - 0：不收集
    - 1：收集
  --log_uri
    optional    string    body    集群日志转储至OBS的具体路径。
    开启日志转储功能后，日志上传需要对应OBS路径的读写权限，
    请配置MRS_ECS_DEFULT_AGENCY默认委托或具有对应OBS路径读写权限的自定义委托。
    具体请参见[配置存算分离集群（委托方式）](https://support.huaweicloud.com/usermanual-mrs/mrs_01_0768.html)。
    该参数只适用于支持“集群日志转储OBS”特性的集群版本。
  --mrs_ecs_default_agency
    optional    string    body    集群节点默认绑定的委托名称，固定为MRS_ECS_DEFAULT_AGENCY。
    通过绑定委托，您可以将部分资源共享给ECS或BMS云服务来管理，例如通过配置ECS委托可自动获取AK/SK访问OBS。
    MRS_ECS_DEFAULT_AGENCY委托拥有对象存储服务的OBS OperateAccess权限和在集群所在区域拥有CES FullAccess（对开启细粒度策略的用户）、CES Administrator和KMS Administrator权限。
  --node_groups.[N].assigned_roles.[N]
    optional    array<string>    body    当集群类型为CUSTOM时，该参数必选。可以指定节点组中部署的角色，该参数是一个字符串数组，每个字符串表示一个角色表达式。
    角色表达式定义：
    - 当该角色在节点组所有节点部署时： {role name}，如“DataNode”。
    - 当该角色在节点组指定下标节点部署时：{role name}:{index1},{index2}…,{indexN}，如“NameNode:1,2”，下标从1开始计数。
    - 部分角色支持多实例部署（即在一个节点部署多个同角色的实例）：{role name}[{instance count}]，如“EsNode[9]”
    可选的角色请参考[MRS支持的角色与组件对应表](https://support.huaweicloud.com/api-mrs/mrs_02_0106.html)。
  --node_groups.[N].auto_scaling_policy.auto_scaling_enable
    optional    boolean    body    当前自动伸缩规则是否开启。
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].action_stage
    optional    string    body    脚本执行时机。
    枚举值：
    - before_scale_out：扩容前
    - before_scale_in：缩容前
    - after_scale_out：扩容后
    - after_scale_in：缩容后
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].active_master
    optional    boolean    body    自定义自动化脚本是否只运行在主Master节点上。
    缺省值为false，表示自定义自动化脚本可运行在所有Master节点上。
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].fail_action
    optional    string    body    自自定义自动化脚本执行失败后，是否继续执行后续脚本和创建集群。
    说明：
    - 建议您在调试阶段设置为“continue”，无论此自定义自动化脚本是否执行成功，则集群都能继续安装和启动。
    - 由于缩容成功无法回滚，因此缩容后执行的脚本“fail_action”必须设置为“continue”。
    枚举值：
    - continue：继续执行后续脚本。
    - errorout：终止操作。
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].name
    optional    string    body    弹性伸缩自定义自动化脚本的名称，同一个集群的自定义自动化脚本名称不允许相同。
    只能由数字、英文字符、空格、中划线和下划线组成，且不能以空格开头。
    可输入的字符串长度为1～64个字符。
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].nodes.[N]
    optional    array<string>    body    自定义自动化脚本所执行的节点组名称。
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].parameters
    optional    string    body    自定义自动化脚本参数。
    多个参数间用空格隔开。
    可以传入以下系统预定义参数：
    - ${mrs_scale_node_num}：扩缩容节点数
    - ${mrs_scale_type}：扩缩容类型，扩容为scale_out，缩容为scale_in
    - ${mrs_scale_node_hostnames}：扩缩容的节点主机名称
    - ${mrs_scale_node_ips}：扩缩容的节点IP
    - ${mrs_scale_rule_name}：触发扩缩容的规则名
    其他用户自定义参数使用方式与普通shell脚本相同，多个参数中间用空格隔开。
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].uri
    optional    string    body    自定义自动化脚本的路径。设置为OBS桶的路径或虚拟机本地的路径。
    - OBS桶的路径：直接手动输入脚本路径。示例：obs://XXX/scale.sh
    - 虚拟机本地的路径：用户需要输入正确的脚本路径。脚本所在的路径必须以‘/’开头，以.sh结尾。
  --node_groups.[N].auto_scaling_policy.max_capacity
    optional    integer    body    指定该节点组的最大节点数。
    取值范围：[0～500]
  --node_groups.[N].auto_scaling_policy.min_capacity
    optional    integer    body    指定该节点组的最小保留节点数。
    取值范围：[0～500]
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].effective_days.[N]
    optional    array<string>    body    枚举值：
    - MONDAY: 星期一
    - TUESDAY: 星期二
    - WEDNESDAY: 星期三
    - THURSDAY: 星期四
    - FRIDAY: 星期五
    - SATURDAY: 星期六
    - SUNDAY: 星期日
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].end_time
    optional    string    body    资源计划的结束时间，格式与“start_time”相同，不早于start_time表示的时间，且与start_time间隔不小于30min。
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].max_capacity
    optional    integer    body    资源计划内该节点组的最大保留节点数。
    取值范围：[0～500]
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].min_capacity
    optional    integer    body    资源计划内该节点组的最小保留节点数。
    取值范围：[0～500]
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].period_type
    optional    string    body    资源计划的周期类型，当前只允许以下类型：
    
    daily
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].start_time
    optional    string    body    资源计划的起始时间，格式为“hour:minute”，表示时间在0:00-23:59之间。
  --node_groups.[N].auto_scaling_policy.rules.[N].adjustment_type
    optional    string    body    弹性伸缩规则的调整类型，只允许以下类型：
    枚举值：
    - scale_out：扩容
    - scale_in：缩容
  --node_groups.[N].auto_scaling_policy.rules.[N].cool_down_minutes
    optional    integer    body    触发弹性伸缩规则后，该集群处于冷却状态（不再执行弹性伸缩操作）的时长，单位为分钟。
    取值范围[0～10080]，10080为一周的分钟数。
  --node_groups.[N].auto_scaling_policy.rules.[N].description
    optional    string    body    弹性伸缩规则的说明。
    最大长度为1024字符。
  --node_groups.[N].auto_scaling_policy.rules.[N].name
    optional    string    body    弹性伸缩规则的名称。
    只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
    在一个节点组范围内，不允许重名。
  --node_groups.[N].auto_scaling_policy.rules.[N].scaling_adjustment
    optional    integer    body    单次调整集群节点的个数。
    取值范围[1～100]
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.comparison_operator
    optional    string    body    指标判断逻辑运算符，包括：
    - LT：小于
    - GT：大于
    - LTOE：小于等于
    - GTOE：大于等于
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.evaluation_periods
    optional    integer    body    判断连续满足指标阈值的周期数(一个周期为5分钟)。
    取值范围[1～288]
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_name
    optional    string    body    指标名称。 该触发条件会依据该名称对应指标的值来进行判断。 最大长度为64个字符。
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    指标阈值。
    
    触发该条件的指标阈值，只允许输入整数或者带两位小数的数。
  --node_groups.[N].charge_info.charge_mode
    optional    string    body    计费模式。
    取值范围：
    - prePaid：预付费，即包年/包月。（创建集群接口现已支持预付费，创建集群并提交作业接口暂不支持预付费。）
    - postPaid：后付费，即按需计费。
  --node_groups.[N].charge_info.is_auto_pay
    optional    boolean    body    是否自动支付，包周期模式下使用，下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付，默认为手动支付。取值范围：
    - true：自动支付，会自动选择折扣和优惠券进行优惠，然后自动从客户账户中支付，自动支付失败后会生成订单成功、但订单状态为“待支付”，等待客户手动支付。
    - false：手动支付，需要客户手动去支付，客户可以选择折扣和优惠券。
  --node_groups.[N].charge_info.period_num
    optional    integer    body    周期数，“charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。取值范围：
    - 当“period_type”为“month”时，取值为1~9。
    - 当“period_type”为“year”时，取值为1~3。
  --node_groups.[N].charge_info.period_type
    optional    string    body    周期类型。取值范围：
    - month：包月。
    - year： 包年。
    - day：按需计费。
  --node_groups.[N].data_volume.size
    optional    integer    body    数据盘大小，容量单位为GB，输入大小范围为[10,32768]。
  --node_groups.[N].data_volume.type
    optional    string    body    磁盘类型。
    磁盘类型枚举值：
    - SATA：普通IO磁盘类型。
    - SAS：高IO磁盘类型。
    - SSD：超高IO磁盘类型。
    - GPSSD：通用型SSD磁盘类型
  --node_groups.[N].data_volume_count
    optional    integer    body    节点数据磁盘存储数目，取值范围：0～20。
  --node_groups.[N].root_volume.size
    optional    integer    body    数据盘大小，容量单位为GB，输入大小范围为[10,32768]。
  --node_groups.[N].root_volume.type
    optional    string    body    磁盘类型。
    磁盘类型枚举值：
    - SATA：普通IO磁盘类型。
    - SAS：高IO磁盘类型。
    - SSD：超高IO磁盘类型。
    - GPSSD：通用型SSD磁盘类型
  --node_keypair_name
    optional    string    body    密钥对名称。用户可以使用密钥对方式登录集群节点。
  --node_root_password
    optional    string    body    配置访问集群节点的root密码。
    密码设置约束如下：
    - 字符串类型，可输入的字符串长度为8-26。
    - 至少包含四种字符组合，如大写字母，小写字母，数字，特殊字符（!@$%^-_=+[{}]:,./?），但不能包含空格。
    - 不能与用户名或者倒序用户名相同。
  --security_groups_id
    optional    string    body    集群安全组的ID。
    - 当该ID为空时MRS后台会自动创建安全组，自动创建的安全组名称以mrs_{cluster_name}开头。
    - 当该ID不为空时，表示使用固定安全组来创建集群，传入的ID必须是当前租户中包含的安全组ID，且该安全组中需要包含一条支持全部协议、全部端口、源地址为指定的管理面节点IP的入方向规则。
    - 支持多个安全组ID，以逗号分隔。
  --smn_notify.subscription_name
    optional    string    body    该订阅规则名称。如果不填写，则默认为default_alert_rule。
  --smn_notify.topic_urn
    optional    string    body    SMN消息通知服务的主题urn，如果需要开启告警订阅，则必填。
  --subnet_id
    optional    string    body    子网ID。通过VPC管理控制台获取子网ID：
    1) 登录VPC管理控制台。
    2) 单击“虚拟私有云”，从左侧列表选择虚拟私有云。
    3) 单击对应虚拟私有云所在行的“子网个数”查看子网。
    4) 单击对应子网名称，获取“网络ID”。
    “subnet_id”和“subnet_name”必须至少填写一个，当这两个参数同时配置但是不匹配同一个子网时，集群会创建失败，请仔细填写参数。推荐使用“subnet_id”。
  --tags.[N].key
    optional    string    body    键。
    - 最大长度36个unicode字符，不能为空字符串。
    - 标签的key值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
    - 同一资源的key值不能重复。
  --tags.[N].value
    optional    string    body    值。
    - 最大长度43个unicode字符，可以为空字符串。
    - 标签的value值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --template_id
    optional    string    body    当集群类型为CUSTOM时，用于指定节点部署所使用的模板。
    - mgmt_control_combined_v2：管控合设模板，管理角色和控制角色共同部署在Master节点中，数据实例合设在同一节点组。该部署方式适用于100个以下的节点，可以减少成本。
    - mgmt_control_separated_v2：管控分设模板，管理角色和控制角色分别部署在不同的Master节点中，数据实例合设在同一节点组。该部署方式适用于100-500个节点，在高并发负载情况下表现更好。
    - mgmt_control_data_separated_v2：数据分设模板，管理角色和控制角色分别部署在不同的Master节点中，数据实例分设在不同节点组。该部署方式适用于500个以上的节点，可以将各组件进一步分开部署，适用于更大的集群规模。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MRS CreateCluster/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS CreateCluster/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_jobs": [
      {
        "arguments": "string",
        "file_action": "string",
        "hive_script_path": "string",
        "hql": "string",
        "input": "string",
        "jar_path": "string",
        "job_log": "string",
        "job_name": "string",
        "job_type": 0,
        "output": "string",
        "shutdown_cluster": true,
        "submit_job_once_cluster_run": true
      }
    ],
    "auto_create_default_security_group": false,
    "availability_zone": "cn-north-1",
    "bootstrap_scripts": [
      {
        "action_stages": [
          {}
        ],
        "active_master": true,
        "before_component_start": true,
        "fail_action": "continue",
        "name": "string",
        "nodes": [
          {}
        ],
        "parameters": "string",
        "start_time": 0,
        "state": "PENDING",
        "uri": "string"
      }
    ],
    "charge_info": {
      "charge_mode": "postPaid",
      "is_auto_pay": true,
      "period_num": 0,
      "period_type": "day"
    },
    "cluster_name": "mrs_test",
    "cluster_type": "ANALYSIS",
    "cluster_version": "MRS 3.1.0",
    "component_configs": [
      {
        "component_name": "HDFS",
        "configs": [
          {
            "config_file_name": "hdfs-site.xml",
            "key": "dfs.ha.zkfc.port",
            "value": 25015
          }
        ]
      }
    ],
    "components": "Hadoop,Spark2x,HBase,Hive,Hue,Flink,Oozie,ZooKeeper,Ranger,Tez,Impala,Presto,Kudu",
    "eip_address": "10.10.10.10",
    "eip_id": "2143ed520xxxxxxebedb6e57xxxxxxxx",
    "enterprise_project_id": "5678ed520xxxxxxebedb6e57xxxxxxxx",
    "external_datasources": [
      {
        "cluster_id": "da1592c2-bb7e-468d-9ac9-83246e95447a",
        "component_name": "Hive",
        "connector_id": "c83cd05e-675c-4889-8bb5-b244fc733898",
        "map_id": 0,
        "role_type": "hive_metastore",
        "source_type": "RDS_POSTGRES",
        "status": 0
      }
    ],
    "is_dec_project": false,
    "log_collection": 0,
    "log_uri": "obs://bucketTest/logs",
    "login_mode": "PASSWORD",
    "manager_admin_password": "passwordxxx",
    "mrs_ecs_default_agency": "MRS_ECS_DEFAULT_AGENCY",
    "node_groups": [
      {
        "assigned_roles": [
          {}
        ],
        "auto_scaling_policy": {
          "auto_scaling_enable": true,
          "exec_scripts": [
            {
              "action_stage": "before_scale_out",
              "active_master": true,
              "fail_action": "continue",
              "name": "string",
              "nodes": [
                {}
              ],
              "parameters": "string",
              "uri": "string"
            }
          ],
          "max_capacity": 0,
          "min_capacity": 0,
          "resources_plans": [
            {
              "effective_days": [
                {}
              ],
              "end_time": "21:00",
              "max_capacity": 0,
              "min_capacity": 3,
              "period_type": "daily",
              "start_time": "20:00"
            }
          ],
          "rules": [
            {
              "adjustment_type": "scale_out",
              "cool_down_minutes": 0,
              "description": "for_xxx",
              "name": "rule_xxx",
              "scaling_adjustment": 0,
              "trigger": {
                "comparison_operator": "LT",
                "evaluation_periods": 0,
                "metric_name": "string",
                "metric_value": 50
              }
            }
          ]
        },
        "charge_info": {
          "charge_mode": "postPaid",
          "is_auto_pay": true,
          "period_num": 0,
          "period_type": "day"
        },
        "data_volume": {
          "size": 480,
          "type": "SSD"
        },
        "data_volume_count": 1,
        "group_name": "master_node_default_group",
        "node_num": 3,
        "node_size": "c3.4xlarge.2.linux.bigdata",
        "root_volume": {
          "size": 480,
          "type": "SSD"
        }
      }
    ],
    "node_keypair_name": "keypair_xxx",
    "node_root_password": "passwordxxx",
    "region": "cn-north-1",
    "safe_mode": "SIMPLE",
    "security_groups_id": "1234ed520xxxxxxebedb6e57xxxxxxxx",
    "smn_notify": {
      "subscription_name": "default_alert_rule",
      "topic_urn": "urn:smn:xxxxx:xxxxxxxxxxxxxx:xxxx"
    },
    "subnet_id": "3431ed520xxxxxxebedb6e57xxxxxxxx",
    "subnet_name": "subnet_name",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "template_id": "6789ed520xxxxxxebedb6e57xxxxxxxx",
    "vpc_name": "vpc_name"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MRS CreateCluster/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster_id
    string    集群创建成功后系统返回的集群ID值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "da1592c2-bb7e-468d-9ac9-83246e95447a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
