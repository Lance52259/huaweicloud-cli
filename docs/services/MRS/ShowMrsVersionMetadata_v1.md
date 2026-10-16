# ShowMrsVersionMetadata

查询对应版本元数据。如果参数里指定集群id，则可查询集群更新过补丁之后的最新元数据。

- 云服务：MRS（MRS）
- 接口版本：v1
- 请求方式：`GET /v1.1/{{project_id}}/metadata/versions/{{version_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_name
    required    string    path    集群版本。例如“MRS 3.1.0”。如果请求客户端不支持自动转义，则需要将空格转义为%20，例如“MRS%203.1.0”。
  --cluster_id
    optional    string    query    集群ID。如果指定集群ID，则获取该集群做过补丁更新的最新版本元数据。
```

## 请求示例

```bash
hcloud MRS ShowMrsVersionMetadata/v1 --cli-profile=profileName --project_id=value --version_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  other.{*}
    object    其他
  name
    string    镜像版本名称
  template_type
    string    模板类型
  image_id
    string    镜像ID
  status
    string    版本状态
  features.[N]
    array<string>    特性列表
  cluster_types.[N]
    array<string>    集群类型列表
  version_type
    string    版本类型
  components.[N].other.{*}
    object    其他
  components.[N].name
    string    组件名称
  components.[N].version
    string    支持版本
  components.[N].depend_on.[N]
    array<string>    组件依赖项
  components.[N].description
    string    组件描述
  components.[N].available_cluster_types.[N]
    array<string>    支持该组件的集群类型
  components.[N].external_datasources.[N].name
    string    外部数据源名称
  components.[N].external_datasources.[N].types.[N]
    array<string>    外部数据源类型
  components.[N].resource_requirement.[N]
    array<string>    所需的ip等资源说明
  components.[N].valid_roles.[N]
    array<string>    有效角色
  components.[N].visible
    boolean    是否可见
  components.[N].children_components.[N]
    array<string>    子组件
  components.[N].multi_az_support_status
    string    多az支持状态
  resource_requirement.[N]
    array<string>    版本所需的ip等资源说明
  constraints.other.{*}
    object    其他限制
  constraints.node_constraint.other.{*}
    object    其他节点限制
  constraints.node_constraint.master.other.{*}
    object    其他限制
  constraints.node_constraint.master.min_node_num
    integer    最少节点数
  constraints.node_constraint.master.max_node_num
    integer    最多节点数
  constraints.node_constraint.master.min_core_num.{*}
    integer    最少核心数
  constraints.node_constraint.master.min_mem_size.{*}
    integer    最小内存容量
  constraints.node_constraint.master.min_disk_size
    integer    最小磁盘容量
  constraints.node_constraint.master.max_node_group_num
    integer    最大节点组数
  constraints.node_constraint.master.min_data_volume_total_size.{*}
    integer    最小数据卷容量
  constraints.node_constraint.master.disk_type_constraint.{*}
    string    磁盘类型限制，包含当前节点组所支持的磁盘类型
  constraints.node_constraint.master.min_root_disk_size
    integer    最小系统磁盘大小
  constraints.node_constraint.core.other.{*}
    object    其他限制
  constraints.node_constraint.core.min_node_num
    integer    最少节点数
  constraints.node_constraint.core.max_node_num
    integer    最多节点数
  constraints.node_constraint.core.min_core_num.{*}
    integer    最少核心数
  constraints.node_constraint.core.min_mem_size.{*}
    integer    最小内存容量
  constraints.node_constraint.core.min_disk_size
    integer    最小磁盘容量
  constraints.node_constraint.core.max_node_group_num
    integer    最大节点组数
  constraints.node_constraint.core.min_data_volume_total_size.{*}
    integer    最小数据卷容量
  constraints.node_constraint.core.disk_type_constraint.{*}
    string    磁盘类型限制，包含当前节点组所支持的磁盘类型
  constraints.node_constraint.core.min_root_disk_size
    integer    最小系统磁盘大小
  constraints.node_constraint.task.other.{*}
    object    其他限制
  constraints.node_constraint.task.min_node_num
    integer    最少节点数
  constraints.node_constraint.task.max_node_num
    integer    最多节点数
  constraints.node_constraint.task.min_core_num.{*}
    integer    最少核心数
  constraints.node_constraint.task.min_mem_size.{*}
    integer    最小内存容量
  constraints.node_constraint.task.min_disk_size
    integer    最小磁盘容量
  constraints.node_constraint.task.max_node_group_num
    integer    最大节点组数
  constraints.node_constraint.task.min_data_volume_total_size.{*}
    integer    最小数据卷容量
  constraints.node_constraint.task.disk_type_constraint.{*}
    string    磁盘类型限制，包含当前节点组所支持的磁盘类型
  constraints.node_constraint.task.min_root_disk_size
    integer    最小系统磁盘大小
  constraints.node_constraint.core_separate.other.{*}
    object    其他限制
  constraints.node_constraint.core_separate.min_node_num
    integer    最少节点数
  constraints.node_constraint.core_separate.max_node_num
    integer    最多节点数
  constraints.node_constraint.core_separate.min_core_num.{*}
    integer    最少核心数
  constraints.node_constraint.core_separate.min_mem_size.{*}
    integer    最小内存容量
  constraints.node_constraint.core_separate.min_disk_size
    integer    最小磁盘容量
  constraints.node_constraint.core_separate.max_node_group_num
    integer    最大节点组数
  constraints.node_constraint.core_separate.min_data_volume_total_size.{*}
    integer    最小数据卷容量
  constraints.node_constraint.core_separate.disk_type_constraint.{*}
    string    磁盘类型限制，包含当前节点组所支持的磁盘类型
  constraints.node_constraint.core_separate.min_root_disk_size
    integer    最小系统磁盘大小
  constraints.node_constraint.core_combine.other.{*}
    object    其他限制
  constraints.node_constraint.core_combine.min_node_num
    integer    最少节点数
  constraints.node_constraint.core_combine.max_node_num
    integer    最多节点数
  constraints.node_constraint.core_combine.min_core_num.{*}
    integer    最少核心数
  constraints.node_constraint.core_combine.min_mem_size.{*}
    integer    最小内存容量
  constraints.node_constraint.core_combine.min_disk_size
    integer    最小磁盘容量
  constraints.node_constraint.core_combine.max_node_group_num
    integer    最大节点组数
  constraints.node_constraint.core_combine.min_data_volume_total_size.{*}
    integer    最小数据卷容量
  constraints.node_constraint.core_combine.disk_type_constraint.{*}
    string    磁盘类型限制，包含当前节点组所支持的磁盘类型
  constraints.node_constraint.core_combine.min_root_disk_size
    integer    最小系统磁盘大小
  constraints.node_constraint.task_separate.other.{*}
    object    其他限制
  constraints.node_constraint.task_separate.min_node_num
    integer    最少节点数
  constraints.node_constraint.task_separate.max_node_num
    integer    最多节点数
  constraints.node_constraint.task_separate.min_core_num.{*}
    integer    最少核心数
  constraints.node_constraint.task_separate.min_mem_size.{*}
    integer    最小内存容量
  constraints.node_constraint.task_separate.min_disk_size
    integer    最小磁盘容量
  constraints.node_constraint.task_separate.max_node_group_num
    integer    最大节点组数
  constraints.node_constraint.task_separate.min_data_volume_total_size.{*}
    integer    最小数据卷容量
  constraints.node_constraint.task_separate.disk_type_constraint.{*}
    string    磁盘类型限制，包含当前节点组所支持的磁盘类型
  constraints.node_constraint.task_separate.min_root_disk_size
    integer    最小系统磁盘大小
  constraints.node_constraint.task_combine.other.{*}
    object    其他限制
  constraints.node_constraint.task_combine.min_node_num
    integer    最少节点数
  constraints.node_constraint.task_combine.max_node_num
    integer    最多节点数
  constraints.node_constraint.task_combine.min_core_num.{*}
    integer    最少核心数
  constraints.node_constraint.task_combine.min_mem_size.{*}
    integer    最小内存容量
  constraints.node_constraint.task_combine.min_disk_size
    integer    最小磁盘容量
  constraints.node_constraint.task_combine.max_node_group_num
    integer    最大节点组数
  constraints.node_constraint.task_combine.min_data_volume_total_size.{*}
    integer    最小数据卷容量
  constraints.node_constraint.task_combine.disk_type_constraint.{*}
    string    磁盘类型限制，包含当前节点组所支持的磁盘类型
  constraints.node_constraint.task_combine.min_root_disk_size
    integer    最小系统磁盘大小
  constraints.node_constraint.node_group_task.other.{*}
    object    其他限制
  constraints.node_constraint.node_group_task.min_node_num
    integer    最少节点数
  constraints.node_constraint.node_group_task.max_node_num
    integer    最多节点数
  constraints.node_constraint.node_group_task.min_core_num.{*}
    integer    最少核心数
  constraints.node_constraint.node_group_task.min_mem_size.{*}
    integer    最小内存容量
  constraints.node_constraint.node_group_task.min_disk_size
    integer    最小磁盘容量
  constraints.node_constraint.node_group_task.max_node_group_num
    integer    最大节点组数
  constraints.node_constraint.node_group_task.min_data_volume_total_size.{*}
    integer    最小数据卷容量
  constraints.node_constraint.node_group_task.disk_type_constraint.{*}
    string    磁盘类型限制，包含当前节点组所支持的磁盘类型
  constraints.node_constraint.node_group_task.min_root_disk_size
    integer    最小系统磁盘大小
  constraints.safe_mode_kerberos_exclude_components.[N]
    array<string>    安全模式kerberos排除组件列表
  flavors.master.[N]
    array<string>    master节点支持的规格列表
  flavors.core.[N]
    array<string>    core节点支持的规格列表
  flavors.task.[N]
    array<string>    task节点支持的规格列表
  role_deploy_meta.[N].other.{*}
    object    其他扩展属性
  role_deploy_meta.[N].name
    string    角色名称
  role_deploy_meta.[N].code_name
    string    角色简称
  role_deploy_meta.[N].component
    string    角色所属组件
  role_deploy_meta.[N].node_preference
    string    部署倾向
  role_deploy_meta.[N].count
    string    角色数量限制
  role_deploy_meta.[N].affinity
    string    亲和
  role_deploy_meta.[N].affinity_target
    string    亲和目标
  role_deploy_meta.[N].multi_instance
    integer    多实例
  role_deploy_meta.[N].role_kind
    string    角色类型
  role_deploy_meta.[N].constraints.[N]
    array<string>    角色限制，包含当前组件角色的一些功能限制，例如："no_scale_in"
  role_deploy_meta.[N].multi_az_placement
    string    多az部署
  role_deploy_meta.[N].arbitration_deployment
    boolean    仲裁部署
  role_deploy_meta.[N].support_elb
    boolean    支持ELB
  role_deploy_meta.[N].multi_affinity_group_enable
    boolean    启用多亲和组
  role_deploy_meta.[N].local_disks_anti_affinity
    boolean    本地盘反亲和
  role_deploy_meta.[N].multi_instance_name_pattern
    string    多实例名称模式
  role_deploy_meta.[N].private_ip
    string    私有IP
  role_deploy_meta.[N].weight
    string    权重
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_types": [
    "analysis",
    "streaming",
    "mixed",
    "custom"
  ],
  "components": [
    {
      "available_cluster_types": [
        "analysis",
        "mixed",
        "custom"
      ],
      "children_components": [
        "HDFS",
        "Mapreduce",
        "Yarn"
      ],
      "depend_on": [
        "ZooKeeper",
        "Ranger"
      ],
      "description": "A framework that allows for the distributed processing of large data sets across clusters.",
      "external_datasources": null,
      "multi_az_support_status": "multi_az_ha",
      "name": "Hadoop",
      "other": {},
      "resource_requirement": [
        "privateIp:1"
      ],
      "valid_roles": [
        "NameNode",
        "Zkfc",
        "JournalNode",
        "DataNode",
        "ResourceManager",
        "NodeManager",
        "JobHistoryServer",
        "TimelineServer",
        "HttpFS"
      ],
      "version": "3.1.1",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed",
        "custom"
      ],
      "children_components": [
        "Spark2x"
      ],
      "depend_on": [
        "HDFS",
        "Yarn",
        "Hive",
        "KrbClient",
        "KrbServer",
        "ZooKeeper"
      ],
      "description": "Apache Spark2x is a fast and general engine based on open source Spark2.x for large-scale data processing.",
      "external_datasources": null,
      "multi_az_support_status": "multi_az_ha",
      "name": "Spark2x",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "JobHistory2x",
        "JDBCServer2x",
        "SparkResource2x",
        "IndexServer2x"
      ],
      "version": "2.4.5",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed",
        "custom"
      ],
      "children_components": [
        "HBase"
      ],
      "depend_on": [
        "HDFS",
        "Yarn",
        "KrbServer",
        "ZooKeeper"
      ],
      "description": "A scalable, distributed database that supports structured data storage for large tables.",
      "external_datasources": null,
      "multi_az_support_status": "multi_az_ha",
      "name": "HBase",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "HMaster",
        "RegionServer",
        "ThriftServer",
        "Thrift1Server",
        "RESTServer",
        "RegionServer_1"
      ],
      "version": "2.2.3",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed",
        "custom"
      ],
      "children_components": [
        "Hive"
      ],
      "depend_on": [
        "HDFS",
        "Mapreduce",
        "Yarn",
        "DBService",
        "ZooKeeper"
      ],
      "description": "A data warehouse infrastructure that provides data summarization and ad hoc querying.",
      "external_datasources": [
        {
          "name": "hive_metastore",
          "types": [
            "RDS_MYSQL",
            "DLCATALOG"
          ]
        }
      ],
      "multi_az_support_status": "multi_az_ha",
      "name": "Hive",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "MetaStore",
        "WebHCat",
        "HiveServer"
      ],
      "version": "3.1.0",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "streaming",
        "mixed",
        "custom"
      ],
      "children_components": [
        "ZooKeeper"
      ],
      "depend_on": [
        "KrbClient",
        "KrbServer"
      ],
      "description": null,
      "external_datasources": null,
      "multi_az_support_status": "multi_az_ha",
      "name": "ZooKeeper",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "quorumpeer"
      ],
      "version": null,
      "visible": true
    }
  ],
  "constraints": {
    "node_constraint": {
      "core": {
        "disk_type_constraint": null,
        "max_node_group_num": null,
        "max_node_num": 500,
        "min_core_num": null,
        "min_data_volume_total_size": null,
        "min_disk_size": 600,
        "min_mem_size": null,
        "min_node_num": 3,
        "min_root_disk_size": 480,
        "other": {}
      },
      "core_combine": null,
      "core_separate": null,
      "master": {
        "disk_type_constraint": null,
        "max_node_group_num": 1,
        "max_node_num": 9,
        "min_core_num": null,
        "min_data_volume_total_size": null,
        "min_disk_size": 600,
        "min_mem_size": null,
        "min_node_num": 2,
        "min_root_disk_size": 480,
        "other": {}
      },
      "node_group_task": {
        "disk_type_constraint": null,
        "max_node_group_num": 9,
        "max_node_num": 10000,
        "min_core_num": null,
        "min_data_volume_total_size": null,
        "min_disk_size": 600,
        "min_mem_size": null,
        "min_node_num": 2,
        "min_root_disk_size": 480,
        "other": {}
      },
      "other": {},
      "task": null,
      "task_combine": null,
      "task_separate": null
    },
    "other": {},
    "safe_mode_kerberos_exclude_components": [
      "Presto",
      "Pulsar"
    ],
    "tab_page_constraint": null
  },
  "features": [
    "anti_affinity",
    "auto_scaling",
    "bootstrap_scripts",
    "bootstrap_support_obs",
    "custom_config",
    "custom_topology",
    "datasource_manager",
    "decouple_install",
    "elastic_ip",
    "fi_cluster",
    "fi_cluster_v2",
    "iam_user_sync",
    "log_collect",
    "log_collect_v2",
    "master_scale_up",
    "mrs_ecs_agency",
    "multi_disks",
    "multi_login_mode",
    "obs_integration",
    "obs_user_policy",
    "opensource_port_matrix",
    "ops_channel",
    "password_policy_v2",
    "random_passwd_for_install",
    "register_dns_server",
    "resize",
    "resources_plans",
    "safe_mode",
    "scale_scripts",
    "security_job_submit",
    "smn_alarm",
    "spark_sql_validation_in_executor",
    "support_obs_protocol",
    "task_node",
    "unified_management_ui",
    "sql_execution",
    "multi_az",
    "weak_multi_az_deployment_constraint",
    "multi_master_scale_up",
    "omm_random_pwd",
    "metric_monitor",
    "auth_manager",
    "cluster_patch",
    "hw_domain_name",
    "fi_custom_config",
    "force_scale_up",
    "skip_fi_evs_expand",
    "detach_node"
  ],
  "flavors": {
    "core": [
      "ac7.4xlarge.4",
      "ac7.8xlarge.4",
      "ac7.16xlarge.4",
      "ac7.32xlarge.4",
      "ac7.8xlarge.2",
      "ac7.16xlarge.2",
      "ac7.32xlarge.2",
      "am7.2xlarge.8",
      "am7.4xlarge.8",
      "am7.8xlarge.8",
      "c3ne.4xlarge.4",
      "c3ne.8xlarge.4",
      "c3ne.15xlarge.4",
      "c6.4xlarge.4",
      "c6.8xlarge.2",
      "c6.8xlarge.4",
      "c6.16xlarge.2"
    ],
    "master": [
      "ac7.4xlarge.4",
      "ac7.8xlarge.4",
      "ac7.16xlarge.4",
      "ac7.32xlarge.4",
      "ac7.8xlarge.2",
      "ac7.16xlarge.2",
      "ac7.32xlarge.2",
      "am7.2xlarge.8",
      "am7.4xlarge.8",
      "am7.8xlarge.8",
      "c3ne.4xlarge.4",
      "c3ne.8xlarge.4",
      "c3ne.15xlarge.4"
    ],
    "task": [
      "ac7.4xlarge.4",
      "ac7.8xlarge.4",
      "ac7.16xlarge.4",
      "ac7.32xlarge.4",
      "ac7.8xlarge.2",
      "ac7.16xlarge.2",
      "ac7.32xlarge.2",
      "am7.2xlarge.8",
      "am7.4xlarge.8",
      "am7.8xlarge.8",
      "c3ne.4xlarge.4",
      "c3ne.8xlarge.4",
      "c3ne.15xlarge.4"
    ]
  },
  "image_id": "ECS:X86:deda7c89-6069-46d3-af7c-4afc31eec0d9,ECS:ARM:d5f0087b-9fd7-4977-b9c8-d07262f452d6,BMS:ks1ne:bf071a00-d1d6-472f-943b-22f733248f36,BMS:d2:a9a1a279-85c9-4c05-bd0a-4cb786937a09",
  "name": "MRS 3.1.0",
  "other": {},
  "resource_requirement": [
    "privateIp:2"
  ],
  "role_deploy_meta": [
    {
      "affinity": null,
      "affinity_target": null,
      "arbitration_deployment": false,
      "code_name": "OMS",
      "component": "OMSServer",
      "constraints": null,
      "count": "2",
      "local_disks_anti_affinity": false,
      "multi_affinity_group_enable": false,
      "multi_az_placement": "AT_LEAST_2",
      "multi_instance": null,
      "multi_instance_name_pattern": null,
      "name": "OMSServer",
      "node_preference": "MASTER",
      "other": {},
      "private_ip": null,
      "role_kind": null,
      "support_elb": false,
      "weight": null
    },
    {
      "affinity": null,
      "affinity_target": null,
      "arbitration_deployment": false,
      "code_name": "NN",
      "component": "HDFS",
      "constraints": null,
      "count": "2",
      "local_disks_anti_affinity": false,
      "multi_affinity_group_enable": false,
      "multi_az_placement": "AT_LEAST_2",
      "multi_instance": null,
      "multi_instance_name_pattern": null,
      "name": "NameNode",
      "node_preference": "MASTER",
      "other": {},
      "private_ip": null,
      "role_kind": null,
      "support_elb": false,
      "weight": null
    },
    {
      "affinity": "JUST_COLOCATE",
      "affinity_target": "NameNode",
      "arbitration_deployment": false,
      "code_name": "ZKFC",
      "component": "HDFS",
      "constraints": null,
      "count": null,
      "local_disks_anti_affinity": false,
      "multi_affinity_group_enable": false,
      "multi_az_placement": "AT_LEAST_2",
      "multi_instance": null,
      "multi_instance_name_pattern": null,
      "name": "Zkfc",
      "node_preference": null,
      "other": {},
      "private_ip": null,
      "role_kind": null,
      "support_elb": false,
      "weight": null
    },
    {
      "affinity": null,
      "affinity_target": null,
      "arbitration_deployment": false,
      "code_name": "HFS",
      "component": "HDFS",
      "constraints": null,
      "count": "[0-10]",
      "local_disks_anti_affinity": false,
      "multi_affinity_group_enable": false,
      "multi_az_placement": "AT_LEAST_2",
      "multi_instance": null,
      "multi_instance_name_pattern": null,
      "name": "HttpFS",
      "node_preference": "MASTER",
      "other": {},
      "private_ip": null,
      "role_kind": null,
      "support_elb": false,
      "weight": null
    },
    {
      "affinity": null,
      "affinity_target": null,
      "arbitration_deployment": true,
      "code_name": "JN",
      "component": "HDFS",
      "constraints": null,
      "count": "[3-60],step=2",
      "local_disks_anti_affinity": false,
      "multi_affinity_group_enable": false,
      "multi_az_placement": "QUORUM_LIKE",
      "multi_instance": null,
      "multi_instance_name_pattern": null,
      "name": "JournalNode",
      "node_preference": "MASTER",
      "other": {},
      "private_ip": null,
      "role_kind": null,
      "support_elb": false,
      "weight": null
    },
    {
      "affinity": null,
      "affinity_target": null,
      "arbitration_deployment": false,
      "code_name": "DN",
      "component": "HDFS",
      "constraints": null,
      "count": "[3-10000]",
      "local_disks_anti_affinity": false,
      "multi_affinity_group_enable": false,
      "multi_az_placement": "AT_LEAST_2",
      "multi_instance": null,
      "multi_instance_name_pattern": null,
      "name": "DataNode",
      "node_preference": "NO_LIMIT",
      "other": {},
      "private_ip": null,
      "role_kind": "stateful",
      "support_elb": false,
      "weight": null
    },
    {
      "affinity": null,
      "affinity_target": null,
      "arbitration_deployment": false,
      "code_name": "RM",
      "component": "Yarn",
      "constraints": null,
      "count": "2",
      "local_disks_anti_affinity": false,
      "multi_affinity_group_enable": false,
      "multi_az_placement": "AT_LEAST_2",
      "multi_instance": null,
      "multi_instance_name_pattern": null,
      "name": "ResourceManager",
      "node_preference": "MASTER",
      "other": {},
      "private_ip": null,
      "role_kind": null,
      "support_elb": false,
      "weight": null
    },
    {
      "affinity": null,
      "affinity_target": null,
      "arbitration_deployment": false,
      "code_name": "NM",
      "component": "Yarn",
      "constraints": null,
      "count": "[3-10000]",
      "local_disks_anti_affinity": false,
      "multi_affinity_group_enable": false,
      "multi_az_placement": "AT_LEAST_2",
      "multi_instance": null,
      "multi_instance_name_pattern": null,
      "name": "NodeManager",
      "node_preference": "NO_LIMIT",
      "other": {},
      "private_ip": null,
      "role_kind": "stateless",
      "support_elb": false,
      "weight": null
    }
  ],
  "status": "GA",
  "template_type": "clusterFusion",
  "version_type": "basic"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
