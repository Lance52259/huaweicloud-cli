# CreateCluster

创建一个MRS集群，并在集群中提交一个作业。该接口不兼容Sahara。
支持同一时间并发创建10个集群。
使用接口前，您需要先获取下的资源信息。
- 通过VPC创建或查询VPC、子网
- 通过ECS创建或查询密钥对
- 通过[终端节点](https://support.huaweicloud.com/api-mrs/mrs_02_0003.html)获取区域信息
- 参考[MRS服务支持的组件](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)获取MRS版本及对应版本支持的组件信息



- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/run-job-flow`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --available_zone_id
    required    string    body    可用分区ID。
    
    - 华北-北京一可用区1（cn-north-1a）：ae04cf9d61544df3806a3feeb401b204
    - 华北-北京一可用区2（cn-north-1b）：d573142f24894ef3bd3664de068b44b0
    - 华东-上海二可用区1（cn-east-2a）：72d50cedc49846b9b42c21495f38d81c
    - 华东-上海二可用区2（cn-east-2b）：38b0f7a602344246bcb0da47b5d548e7
    - 华东-上海二可用区3（cn-east-2c）：5547fd6bf8f84bb5a7f9db062ad3d015
    - 华南-广州可用区1（cn-south-1a）：34f5ff4865cf4ed6b270f15382ebdec5
    - 华南-广州可用区2（cn-south-2b）：043c7e39ecb347a08dc8fcb6c35a274e
    - 华南-广州可用区3（cn-south-1c）：af1687643e8c4ec1b34b688e4e3b8901
    - 华北-北京四可用区1（cn-north-4a）：effdcbc7d4d64a02aa1fa26b42f56533
    - 华北-北京四可用区2（cn-north-4b）：a0865121f83b41cbafce65930a22a6e8
    - 华北-北京四可用区3（cn-north-4c）：2dcb154ac2724a6d92e9bcc859657c1e
  --billing_type
    required    integer    body    集群的计费模式。
    
    12：表示按需计费。接口调用仅支持创建按需计费集群。
  --cluster_name
    required    string    body    集群名称，不允许相同。
    只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
  --cluster_version
    required    string    body    集群版本。
    例如：MRS 3.1.0。
  --component_list.[N].component_name
    required    string    body    组件名称
  --data_center
    required    string    body    集群区域信息，请参见[终端节点及区域](https://support.huaweicloud.com/api-mrs/mrs_02_0003.html)。
  --safe_mode
    required    integer    body    MRS集群运行模式。
    - 0：普通集群，表示Kerberos认证关闭，用户可使用集群提供的所有功能。
    - 1：安全集群，表示Kerberos认证开启，普通用户无权限使用MRS集群的“文件管理”和“作业管理”功能，并且无法查看Hadoop、Spark的作业记录以及集群资源使用情况。如果需要使用集群更多功能，需要找MRS Manager的管理员分配权限。
  --subnet_id
    required    string    body    子网ID。通过VPC管理控制台获取子网ID：
    1) 登录管理控制台。
    2) 单击“虚拟私有云”，从左侧列表选择虚拟私有云。
    3) 单击对应虚拟私有云所在行的“子网个数”查看子网。
    4) 单击对应子网名称，获取“网络ID”。
    
    “subnet_id”和“subnet_name”必须至少填写一个，当这两个参数同时配置但是不匹配同一个子网时，集群会创建失败，请仔细填写参数。推荐使用“subnet_id”。
  --subnet_name
    required    string    body    子网名称。
    通过VPC管理控制台获取子网名称：
    1) 登录管理控制台。
    2) 单击“虚拟私有云”，从左侧列表选择虚拟私有云。
    3) 单击对应虚拟私有云所在行的“子网个数”查看子网，获取子网名称。
    
    “subnet_id”和“subnet_name”必须至少填写一个，当这两个参数同时配置但是不匹配同一个子网时，集群会创建失败，请仔细填写参数。当仅填写“subnet_name”一个参数且VPC下存在同名子网时，创建集群时以VPC平台第一个名称的子网为准。推荐使用“subnet_id”。
  --vpc
    required    string    body    子网所在VPC名称。
    通过VPC管理控制台获取名称：
    1) 登录管理控制台。
    2) 单击“虚拟私有云”，从左侧列表选择虚拟私有云。
    
    在“虚拟私有云”页面的列表中即可获取VPC名称。
  --vpc_id
    required    string    body    子网所在VPC ID。
    通过VPC管理控制台获取ID：
    1) 登录管理控制台。
    2) 单击“虚拟私有云”，从左侧列表选择虚拟私有云。
    
    
    在“虚拟私有云”页面的列表中即可获取VPC ID。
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
        - OBS：以“s3a://”开头。不支持KMS加密的文件或程序。
        - HDFS：以“/”开头。
    - 需要以“.sql”结尾，sql不区分大小写。
  --add_jobs.[N].hql
    optional    string    body    HQL脚本语句。
  --add_jobs.[N].input
    optional    string    body    数据输入地址。
    文件可存储于HDFS或者OBS中，不同的文件系统对应的路径存在差异。
    - OBS：以“s3a://”开头。不支持KMS加密的文件或程序。
    - HDFS：以“/”开头。
    
    最多为1023字符，不能包含;|&>'<$特殊字符，可为空。
  --add_jobs.[N].jar_path
    optional    string    body    执行程序Jar包或sql文件地址，需要满足如下要求：
    - 最多为1023字符，不能包含;|&>,<'$特殊字符，且不可为空或全空格。
    - 文件可存储于HDFS或者OBS中，不同的文件系统对应的路径存在差异。
       - OBS：以“s3a://”开头。不支持KMS加密的文件或程序。
       - HDFS：以“/”开头。
    - Spark Script需要以“.sql”结尾，MapReduce和Spark Jar需要以“.jar”结尾，sql和jar不区分大小写。
  --add_jobs.[N].job_log
    optional    string    body    作业日志存储地址，该日志信息记录作业运行状态。
    文件可存储于HDFS或者OBS中，不同的文件系统对应的路径存在差异。
    - OBS：以“s3a://”开头。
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
    - OBS：以“s3a://”开头。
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
  --bootstrap_scripts.[N].action_stages.[N]
    optional    array<string>    body    枚举值：
    - BEFORE_COMPONENT_FIRST_START: 组件首次启动后
    - AFTER_COMPONENT_FIRST_START: 组件首次启动前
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
    optional    array<string>    body    引导操作脚本所执行的节点类型，包含master、core和task三种类型。
    说明：节点类型必须为小写字母。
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
    - OBS桶的路径：直接手动输入脚本路径。例如输入MRS提供的公共样例脚本路径。示例：s3a://bootstrap/presto/presto-install.sh，其中安装dualroles时，presto-install.sh脚本参数为dualroles, 安装worker时，presto-install.sh脚本参数为worker。根据Presto使用习惯，建议您在Active Master节点上安装dualroles，在Core节点上安装worker。
    - 虚拟机本地的路径：用户需要输入正确的脚本路径。脚本所在的路径必须以‘/’开头，以.sh结尾。
  --cluster_admin_secret
    optional    string    body    配置MRS Manager管理员用户的密码。
    - 密码长度应在8～26个字符之间
    - 不能与用户名或者倒序用户名相同
    - 必须包含如下4种字符的组合
        - 至少一个小写字母
        - 至少一个大写字母
        - 至少一个数字
        - 至少一个特殊字符：!@$%^-_=+[{}]:,./?
  --cluster_master_secret
    optional    string    body    配置访问集群节点的root密码。当“login_mode”配置为“0”时，请求消息体中包含cluster_master_secret字段。
    
    密码设置约束如下：
    - 字符串类型，可输入的字符串长度为8-26。
    - 至少包含4种字符组合，如大写字母，小写字母，数字，特殊字符（!@$%^-_=+[{}]:,./?），但不能包含空格。
    - 不能与用户名或者倒序用户名相同。
  --cluster_type
    optional    integer    body    集群类型。
    
    默认值为0：分析集群。
    
    说明：暂不支持通过接口方式创建混合集群。
    
    枚举值：
    - 0：分析集群
    - 1：流式集群
  --core_data_volume_count
    optional    integer    body    该参数为多磁盘参数，表示Core节点数据磁盘个数。
    取值范围：1～20
  --core_data_volume_size
    optional    integer    body    该参数为多磁盘参数，表示Core节点数据磁盘存储空间。为增大数据存储容量，创建集群时可同时添加磁盘。
    
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
  --core_data_volume_type
    optional    string    body    该参数为多磁盘参数，表示Core节点数据磁盘存储类别，目前支持SATA、SAS、SSD和GPSSD。
  --core_node_num
    optional    integer    body    Core节点数量。
    
    取值范围：[1～500]
    
    Core节点默认的最大值为500，如果用户需要的Core节点数大于500，请申请扩大配额。
  --core_node_size
    optional    string    body    Core节点的实例规格，例如：c3.4xlarge.2.linux.bigdata。实例规格详细说明请参见[MRS所使用的弹性云服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9006.html)和[MRS所使用的裸金属服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9001.html)。 该参数建议从MRS控制台的集群创建页面获取对应区域对应版本所支持的规格。
  --enterprise_project_id
    optional    string    body    企业项目ID。
    
    创建集群时，给集群绑定企业项目ID。
    
    默认设置为0，表示为default企业项目。
    
    获取方式请参见《企业管理API参考》的“查询企业项目列表”响应消息表“enterprise_project字段数据结构说明”的“id”。
  --log_collection
    optional    integer    body    集群创建失败时，是否收集失败日志。
    
    默认设置为1，将创建OBS桶仅用于MRS集群创建失败时的日志收集。
    
    枚举值：
    - 0：不收集
    - 1：收集
  --login_mode
    optional    integer    body    集群登录方式。默认设置为1。
    
    - 当“login_mode”配置为“0”时，请求消息体中包含cluster_master_secret字段。
    - 当“login_mode”配置为“1”时，请求消息体中包含node_public_cert_name字段。
    
    枚举值：
    - 0：密码方式
    - 1：密钥对方式
  --master_data_volume_count
    optional    integer    body    该参数为多磁盘参数，表示Master节点数据磁盘个数。取值只能是1。
  --master_data_volume_size
    optional    integer    body    该参数为多磁盘参数，表示Master节点数据磁盘存储空间。为增大数据存储容量，创建集群时可同时添加磁盘。
    
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
  --master_data_volume_type
    optional    string    body    该参数为多磁盘参数，表示Master节点数据磁盘存储类别，目前支持SATA、SAS、SSD和GPSSD。
  --master_node_num
    optional    integer    body    Master节点数量。启用集群高可用功能时配置为2，不启用集群高可用功能时配置为1。MRS 3.x版本暂时不支持该参数配置为1。
  --master_node_size
    optional    string    body    Master节点的实例规格，例如：c3.4xlarge.2.linux.bigdata。MRS当前支持主机规格的配型由CPU+内存+Disk共同决定。实例规格详细说明请参见[MRS所使用的弹性云服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9006.html)和[MRS所使用的裸金属服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9001.html)。 该参数建议从MRS控制台的集群创建页面获取对应区域对应版本所支持的规格。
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
    optional    array<string>    body    自定义自动化脚本所执行的节点组名称（非自定义集群也可使用节点类型，包含Master、Core和Task三种类型）。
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
    
    - OBS桶的路径：直接手动输入脚本路径。示例：s3a://XXX/scale.sh
    
    - 虚拟机本地的路径：用户需要输入正确的脚本路径。脚本所在的路径必须以‘/’开头，以.sh结尾。
  --node_groups.[N].auto_scaling_policy.max_capacity
    optional    integer    body    指定该节点组的最大节点数。
    
    取值范围：[0～500]
  --node_groups.[N].auto_scaling_policy.min_capacity
    optional    integer    body    指定该节点组的最小保留节点数。
    
    取值范围：[0～500]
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
    optional    string    body    指标名称。
    
    该触发条件会依据该名称对应指标的值来进行判断。
    
    最大长度为64个字符。
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    指标阈值。
    
    触发该条件的指标阈值，只允许输入整数或者带两位小数的数。
  --node_groups.[N].data_volume_count
    optional    integer    body    节点数据磁盘存储数目
    取值范围：0～20。
  --node_groups.[N].data_volume_size
    optional    integer    body    节点数据磁盘存储大小
    取值范围：100GB～32000GB。
  --node_groups.[N].data_volume_type
    optional    string    body    节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
    - GPSSD：通用型SSD
  --node_groups.[N].group_name
    optional    string    body    节点组名。
    - master_node_default_group
    - core_node_analysis_group
    - core_node_streaming_group
    - task_node_analysis_group
    - task_node_streaming_group
  --node_groups.[N].node_num
    optional    integer    body    节点数量，取值范围0～500，Core与Task节点总数最大为500个。
  --node_groups.[N].node_size
    optional    string    body    节点的实例规格，例如：c3.4xlarge.2.linux.bigdata。MRS当前支持主机规格的配型由CPU+内存+Disk共同决定。实例规格详细说明请参见[MRS所使用的弹性云服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9006.html)和[MRS所使用的裸金属服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9001.html)。 该参数建议从MRS控制台的集群创建页面获取对应区域对应版本所支持的规格。
  --node_groups.[N].root_volume_size
    optional    string    body    节点系统磁盘存储大小。
  --node_groups.[N].root_volume_type
    optional    string    body    节点系统磁盘存储类别，目前支持SATA、SAS和SSD。
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
    - GPSSD：通用型SSD
  --node_public_cert_name
    optional    string    body    密钥对名称。用户可以使用密钥对方式登录集群节点。当“login_mode”配置为“1”时，请求消息体中包含node_public_cert_name字段。
  --security_groups_id
    optional    string    body    集群安全组的ID。
    - 当该ID为空时MRS后台会自己创建安全组，自动创建的安全组名称以mrs_{cluster_name}开头。
    - 当该ID不为空时，表示使用固定安全组来创建集群，传入的ID必须是当前租户中包含的安全组ID，且该安全组中包含一条全部协议，全部端口，源地址为指定的管理面节点IP的入方向规则。
  --tags.[N].key
    optional    string    body    键。
    - 最大长度36个unicode字符，不能为空字符串。
    
    - 标签的key值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
    
    - 同一资源的key值不能重复。
  --tags.[N].value
    optional    string    body    值。
    - 最大长度43个unicode字符，可以为空字符串。
    
    - 标签的value值不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”，且首尾字符不能为空格。
  --task_node_groups.[N].auto_scaling_policy.auto_scaling_enable
    optional    boolean    body    当前自动伸缩规则是否开启。
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].action_stage
    optional    string    body    脚本执行时机。
    
    枚举值：
    - before_scale_out：扩容前
    - before_scale_in：缩容前
    - after_scale_out：扩容后
    - after_scale_in：缩容后
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].active_master
    optional    boolean    body    自定义自动化脚本是否只运行在主Master节点上。
    
    缺省值为false，表示自定义自动化脚本可运行在所有Master节点上。
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].fail_action
    optional    string    body    自自定义自动化脚本执行失败后，是否继续执行后续脚本和创建集群。
    
    说明：
    
    - 建议您在调试阶段设置为“continue”，无论此自定义自动化脚本是否执行成功，则集群都能继续安装和启动。
    
    - 由于缩容成功无法回滚，因此缩容后执行的脚本“fail_action”必须设置为“continue”。
    
    枚举值：
    - continue：继续执行后续脚本。
    - errorout：终止操作。
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].name
    optional    string    body    弹性伸缩自定义自动化脚本的名称，同一个集群的自定义自动化脚本名称不允许相同。
    
    只能由数字、英文字符、空格、中划线和下划线组成，且不能以空格开头。
    
    可输入的字符串长度为1～64个字符。
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].nodes.[N]
    optional    array<string>    body    自定义自动化脚本所执行的节点组名称（非自定义集群也可使用节点类型，包含Master、Core和Task三种类型）。
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].parameters
    optional    string    body    自定义自动化脚本参数。
    
    多个参数间用空格隔开。
    可以传入以下系统预定义参数：
    - ${mrs_scale_node_num}：扩缩容节点数
    - ${mrs_scale_type}：扩缩容类型，扩容为scale_out，缩容为scale_in
    - ${mrs_scale_node_hostnames}：扩缩容的节点主机名称
    - ${mrs_scale_node_ips}：扩缩容的节点IP
    - ${mrs_scale_rule_name}：触发扩缩容的规则名
    
    
    其他用户自定义参数使用方式与普通shell脚本相同，多个参数中间用空格隔开。
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].uri
    optional    string    body    自定义自动化脚本的路径。设置为OBS桶的路径或虚拟机本地的路径。
    
    - OBS桶的路径：直接手动输入脚本路径。示例：s3a://XXX/scale.sh
    
    - 虚拟机本地的路径：用户需要输入正确的脚本路径。脚本所在的路径必须以‘/’开头，以.sh结尾。
  --task_node_groups.[N].auto_scaling_policy.max_capacity
    optional    integer    body    指定该节点组的最大节点数。
    
    取值范围：[0～500]
  --task_node_groups.[N].auto_scaling_policy.min_capacity
    optional    integer    body    指定该节点组的最小保留节点数。
    
    取值范围：[0～500]
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].end_time
    optional    string    body    资源计划的结束时间，格式与“start_time”相同，不早于start_time表示的时间，且与start_time间隔不小于30min。
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].max_capacity
    optional    integer    body    资源计划内该节点组的最大保留节点数。
    
    取值范围：[0～500]
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].min_capacity
    optional    integer    body    资源计划内该节点组的最小保留节点数。
    
    取值范围：[0～500]
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].period_type
    optional    string    body    资源计划的周期类型，当前只允许以下类型：
    
    daily
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].start_time
    optional    string    body    资源计划的起始时间，格式为“hour:minute”，表示时间在0:00-23:59之间。
  --task_node_groups.[N].auto_scaling_policy.rules.[N].adjustment_type
    optional    string    body    弹性伸缩规则的调整类型，只允许以下类型：
    
    枚举值：
    - scale_out：扩容
    - scale_in：缩容
  --task_node_groups.[N].auto_scaling_policy.rules.[N].cool_down_minutes
    optional    integer    body    触发弹性伸缩规则后，该集群处于冷却状态（不再执行弹性伸缩操作）的时长，单位为分钟。
    
    取值范围[0～10080]，10080为一周的分钟数。
  --task_node_groups.[N].auto_scaling_policy.rules.[N].description
    optional    string    body    弹性伸缩规则的说明。
    
    最大长度为1024字符。
  --task_node_groups.[N].auto_scaling_policy.rules.[N].name
    optional    string    body    弹性伸缩规则的名称。
    
    只能由字母、数字、中划线和下划线组成，并且长度为1～64个字符。
    
    在一个节点组范围内，不允许重名。
  --task_node_groups.[N].auto_scaling_policy.rules.[N].scaling_adjustment
    optional    integer    body    单次调整集群节点的个数。
    
    取值范围[1～100]
  --task_node_groups.[N].auto_scaling_policy.rules.[N].trigger.comparison_operator
    optional    string    body    指标判断逻辑运算符，包括：
    
    - LT：小于
    - GT：大于
    - LTOE：小于等于
    - GTOE：大于等于
  --task_node_groups.[N].auto_scaling_policy.rules.[N].trigger.evaluation_periods
    optional    integer    body    判断连续满足指标阈值的周期数(一个周期为5分钟)。
    
    取值范围[1～288]
  --task_node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_name
    optional    string    body    指标名称。
    
    该触发条件会依据该名称对应指标的值来进行判断。
    
    最大长度为64个字符。
  --task_node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    指标阈值。
    
    触发该条件的指标阈值，只允许输入整数或者带两位小数的数。
  --task_node_groups.[N].data_volume_count
    optional    integer    body    Task节点数据磁盘存储数目，取值范围：0～20。
  --task_node_groups.[N].data_volume_size
    optional    integer    body    Task节点数据磁盘存储大小。
    
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
  --task_node_groups.[N].data_volume_type
    optional    string    body    Task节点数据磁盘存储类别，目前支持SATA、SAS和SSD。
    - SATA：普通IO
    - SAS：高IO
    - SSD：超高IO
    - GPSSD：通用型SSD
  --task_node_groups.[N].node_num
    optional    integer    body    Task节点节点数量，取值范围0～500，Core与Task节点总数最大为500个。
  --task_node_groups.[N].node_size
    optional    string    body    Task节点的实例规格，例如：c3.4xlarge.2.linux.bigdata。实例规格详细说明请参见[MRS所使用的弹性云服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9006.html)和[MRS所使用的裸金属服务器规格](https://support.huaweicloud.com/api-mrs/mrs_01_9001.html)。 该参数建议从MRS控制台的集群创建页面获取对应区域对应版本所支持的规格。
  --volume_size
    optional    integer    body    Master和Core节点数据磁盘存储空间。为增大数据存储容量，创建集群时可同时添加磁盘。可以根据如下应用场景合理选择磁盘存储空间大小：
    - 数据存储和计算分离，数据存储在OBS系统中，集群费用相对较低，计算性能不高，并且集群随时可以删除，建议数据计算不频繁场景下使用。
    - 数据存储和计算不分离，数据存储在HDFS中，集群费用相对较高，计算性能高，集群需要长期存在，建议数据计算频繁场景下使用。
    
    取值范围：100GB～32000GB，传值只需填数字，不需要带单位GB。
    不建议使用该参数，详情请参考volume_type参数的说明。
  --volume_type
    optional    string    body    Master和Core节点的磁盘存储类别，目前支持SATA、SAS、SSD和GPSSD。磁盘参数可以使用volume_type和volume_size表示，也可以使用多磁盘相关的参数表示。volume_type和volume_size这两个参数如果与多磁盘参数同时出现，系统优先读取volume_type和volume_size参数。建议使用多磁盘参数。 - SATA：普通IO - SAS：高IO - SSD：超高IO - GPSSD：通用型SSD
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MRS CreateCluster/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS CreateCluster/v1 --skeleton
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
    "available_zone_id": "string",
    "billing_type": 12,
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
    "cluster_admin_secret": "string",
    "cluster_master_secret": "string",
    "cluster_name": "string",
    "cluster_type": 0,
    "cluster_version": "string",
    "component_list": [
      {
        "component_name": "string"
      }
    ],
    "core_data_volume_count": 0,
    "core_data_volume_size": 0,
    "core_data_volume_type": "SATA",
    "core_node_num": 0,
    "core_node_size": "string",
    "data_center": "string",
    "enterprise_project_id": "string",
    "log_collection": 0,
    "login_mode": 0,
    "master_data_volume_count": 1,
    "master_data_volume_size": 0,
    "master_data_volume_type": "SATA",
    "master_node_num": 0,
    "master_node_size": "string",
    "node_groups": [
      {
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
              "end_time": "string",
              "max_capacity": 0,
              "min_capacity": 0,
              "period_type": "string",
              "start_time": "string"
            }
          ],
          "rules": [
            {
              "adjustment_type": "scale_out",
              "cool_down_minutes": 0,
              "description": "string",
              "name": "string",
              "scaling_adjustment": 0,
              "trigger": {
                "comparison_operator": "string",
                "evaluation_periods": 0,
                "metric_name": "string",
                "metric_value": "string"
              }
            }
          ]
        },
        "data_volume_count": 0,
        "data_volume_size": 0,
        "data_volume_type": "string",
        "group_name": "string",
        "node_num": 0,
        "node_size": "string",
        "root_volume_size": "string",
        "root_volume_type": "string"
      }
    ],
    "node_public_cert_name": "string",
    "safe_mode": 0,
    "security_groups_id": "string",
    "subnet_id": "string",
    "subnet_name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "task_node_groups": [
      {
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
              "end_time": "string",
              "max_capacity": 0,
              "min_capacity": 0,
              "period_type": "string",
              "start_time": "string"
            }
          ],
          "rules": [
            {
              "adjustment_type": "scale_out",
              "cool_down_minutes": 0,
              "description": "string",
              "name": "string",
              "scaling_adjustment": 0,
              "trigger": {
                "comparison_operator": "string",
                "evaluation_periods": 0,
                "metric_name": "string",
                "metric_value": "string"
              }
            }
          ]
        },
        "data_volume_count": 0,
        "data_volume_size": 0,
        "data_volume_type": "SATA",
        "node_num": 0,
        "node_size": "string"
      }
    ],
    "volume_size": 0,
    "volume_type": "SATA",
    "vpc": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MRS CreateCluster/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    boolean    操作结果。
    - true：操作成功
    - false：操作失败
  msg
    string    系统提示信息，可为空。
  cluster_id
    string    集群创建成功后系统返回的集群ID值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_id": "da1592c2-bb7e-468d-9ac9-83246e95447a",
  "msg": "",
  "result": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
