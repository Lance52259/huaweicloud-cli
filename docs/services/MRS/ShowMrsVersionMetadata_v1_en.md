# ShowMrsVersionMetadata

This API is used to query the metadata of a cluster. If the cluster ID is specified, the latest metadata of the cluster that has been patched can be queried.

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/metadata/versions/{{version_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_name
    required    string    path    Cluster version. For example, MRS 3.1.0. If the request client does not support automated escape, escape the space character with %20, for example, MRS%203.1.0.
  --cluster_id
    optional    string    query    Cluster ID. If this parameter is specified, the latest metadata of the cluster that has been patched will be obtained.
```

## Examples

```bash
hcloud MRS ShowMrsVersionMetadata/v1 --cli-profile=profileName --project_id=value --version_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  other.{*}
    object    Other
  name
    string    Image version
  template_type
    string    Template types.
  image_id
    string    Image ID
  status
    string    Version status
  features.[N]
    array<string>    Features
  cluster_types.[N]
    array<string>    Cluster types
  version_type
    string    Versions.
  components.[N].other.{*}
    object    Other
  components.[N].name
    string    Component name
  components.[N].version
    string    Version
  components.[N].depend_on.[N]
    array<string>    Component dependencies
  components.[N].description
    string    Component description
  components.[N].available_cluster_types.[N]
    array<string>    Cluster types that support the component
  components.[N].external_datasources.[N].name
    string    Name of the external data source
  components.[N].external_datasources.[N].types.[N]
    array<string>    Type of the external data source
  components.[N].resource_requirement.[N]
    array<string>    Description of required resources, such as IP addresses
  components.[N].valid_roles.[N]
    array<string>    Valid role
  components.[N].visible
    boolean    Whether the component is visible
  components.[N].children_components.[N]
    array<string>    Sub-component
  components.[N].multi_az_support_status
    string    Whether multi-AZ is supported
  resource_requirement.[N]
    array<string>    Description of required resources, such as IP addresses
  constraints.other.{*}
    object    Other restrictions
  constraints.node_constraint.other.{*}
    object    Restrictions on other nodes, including the number of nodes and disks
  constraints.node_constraint.master.other.{*}
    object    Other restrictions
  constraints.node_constraint.master.min_node_num
    integer    Minimum number of nodes
  constraints.node_constraint.master.max_node_num
    integer    Maximum number of nodes
  constraints.node_constraint.master.min_core_num.{*}
    integer    Minimum number of cores
  constraints.node_constraint.master.min_mem_size.{*}
    integer    Minimum memory capacity
  constraints.node_constraint.master.min_disk_size
    integer    Minimum disk capacity
  constraints.node_constraint.master.max_node_group_num
    integer    Maximum number of node groups
  constraints.node_constraint.master.min_data_volume_total_size.{*}
    integer    Minimum data volume capacity
  constraints.node_constraint.master.disk_type_constraint.{*}
    string    Disk types supported by the node group
  constraints.node_constraint.master.min_root_disk_size
    integer    Minimum root disk size
  constraints.node_constraint.core.other.{*}
    object    Other restrictions
  constraints.node_constraint.core.min_node_num
    integer    Minimum number of nodes
  constraints.node_constraint.core.max_node_num
    integer    Maximum number of nodes
  constraints.node_constraint.core.min_core_num.{*}
    integer    Minimum number of cores
  constraints.node_constraint.core.min_mem_size.{*}
    integer    Minimum memory capacity
  constraints.node_constraint.core.min_disk_size
    integer    Minimum disk capacity
  constraints.node_constraint.core.max_node_group_num
    integer    Maximum number of node groups
  constraints.node_constraint.core.min_data_volume_total_size.{*}
    integer    Minimum data volume capacity
  constraints.node_constraint.core.disk_type_constraint.{*}
    string    Disk types supported by the node group
  constraints.node_constraint.core.min_root_disk_size
    integer    Minimum root disk size
  constraints.node_constraint.task.other.{*}
    object    Other restrictions
  constraints.node_constraint.task.min_node_num
    integer    Minimum number of nodes
  constraints.node_constraint.task.max_node_num
    integer    Maximum number of nodes
  constraints.node_constraint.task.min_core_num.{*}
    integer    Minimum number of cores
  constraints.node_constraint.task.min_mem_size.{*}
    integer    Minimum memory capacity
  constraints.node_constraint.task.min_disk_size
    integer    Minimum disk capacity
  constraints.node_constraint.task.max_node_group_num
    integer    Maximum number of node groups
  constraints.node_constraint.task.min_data_volume_total_size.{*}
    integer    Minimum data volume capacity
  constraints.node_constraint.task.disk_type_constraint.{*}
    string    Disk types supported by the node group
  constraints.node_constraint.task.min_root_disk_size
    integer    Minimum root disk size
  constraints.node_constraint.core_separate.other.{*}
    object    Other restrictions
  constraints.node_constraint.core_separate.min_node_num
    integer    Minimum number of nodes
  constraints.node_constraint.core_separate.max_node_num
    integer    Maximum number of nodes
  constraints.node_constraint.core_separate.min_core_num.{*}
    integer    Minimum number of cores
  constraints.node_constraint.core_separate.min_mem_size.{*}
    integer    Minimum memory capacity
  constraints.node_constraint.core_separate.min_disk_size
    integer    Minimum disk capacity
  constraints.node_constraint.core_separate.max_node_group_num
    integer    Maximum number of node groups
  constraints.node_constraint.core_separate.min_data_volume_total_size.{*}
    integer    Minimum data volume capacity
  constraints.node_constraint.core_separate.disk_type_constraint.{*}
    string    Disk types supported by the node group
  constraints.node_constraint.core_separate.min_root_disk_size
    integer    Minimum root disk size
  constraints.node_constraint.core_combine.other.{*}
    object    Other restrictions
  constraints.node_constraint.core_combine.min_node_num
    integer    Minimum number of nodes
  constraints.node_constraint.core_combine.max_node_num
    integer    Maximum number of nodes
  constraints.node_constraint.core_combine.min_core_num.{*}
    integer    Minimum number of cores
  constraints.node_constraint.core_combine.min_mem_size.{*}
    integer    Minimum memory capacity
  constraints.node_constraint.core_combine.min_disk_size
    integer    Minimum disk capacity
  constraints.node_constraint.core_combine.max_node_group_num
    integer    Maximum number of node groups
  constraints.node_constraint.core_combine.min_data_volume_total_size.{*}
    integer    Minimum data volume capacity
  constraints.node_constraint.core_combine.disk_type_constraint.{*}
    string    Disk types supported by the node group
  constraints.node_constraint.core_combine.min_root_disk_size
    integer    Minimum root disk size
  constraints.node_constraint.task_separate.other.{*}
    object    Other restrictions
  constraints.node_constraint.task_separate.min_node_num
    integer    Minimum number of nodes
  constraints.node_constraint.task_separate.max_node_num
    integer    Maximum number of nodes
  constraints.node_constraint.task_separate.min_core_num.{*}
    integer    Minimum number of cores
  constraints.node_constraint.task_separate.min_mem_size.{*}
    integer    Minimum memory capacity
  constraints.node_constraint.task_separate.min_disk_size
    integer    Minimum disk capacity
  constraints.node_constraint.task_separate.max_node_group_num
    integer    Maximum number of node groups
  constraints.node_constraint.task_separate.min_data_volume_total_size.{*}
    integer    Minimum data volume capacity
  constraints.node_constraint.task_separate.disk_type_constraint.{*}
    string    Disk types supported by the node group
  constraints.node_constraint.task_separate.min_root_disk_size
    integer    Minimum root disk size
  constraints.node_constraint.task_combine.other.{*}
    object    Other restrictions
  constraints.node_constraint.task_combine.min_node_num
    integer    Minimum number of nodes
  constraints.node_constraint.task_combine.max_node_num
    integer    Maximum number of nodes
  constraints.node_constraint.task_combine.min_core_num.{*}
    integer    Minimum number of cores
  constraints.node_constraint.task_combine.min_mem_size.{*}
    integer    Minimum memory capacity
  constraints.node_constraint.task_combine.min_disk_size
    integer    Minimum disk capacity
  constraints.node_constraint.task_combine.max_node_group_num
    integer    Maximum number of node groups
  constraints.node_constraint.task_combine.min_data_volume_total_size.{*}
    integer    Minimum data volume capacity
  constraints.node_constraint.task_combine.disk_type_constraint.{*}
    string    Disk types supported by the node group
  constraints.node_constraint.task_combine.min_root_disk_size
    integer    Minimum root disk size
  constraints.node_constraint.node_group_task.other.{*}
    object    Other restrictions
  constraints.node_constraint.node_group_task.min_node_num
    integer    Minimum number of nodes
  constraints.node_constraint.node_group_task.max_node_num
    integer    Maximum number of nodes
  constraints.node_constraint.node_group_task.min_core_num.{*}
    integer    Minimum number of cores
  constraints.node_constraint.node_group_task.min_mem_size.{*}
    integer    Minimum memory capacity
  constraints.node_constraint.node_group_task.min_disk_size
    integer    Minimum disk capacity
  constraints.node_constraint.node_group_task.max_node_group_num
    integer    Maximum number of node groups
  constraints.node_constraint.node_group_task.min_data_volume_total_size.{*}
    integer    Minimum data volume capacity
  constraints.node_constraint.node_group_task.disk_type_constraint.{*}
    string    Disk types supported by the node group
  constraints.node_constraint.node_group_task.min_root_disk_size
    integer    Minimum root disk size
  constraints.safe_mode_kerberos_exclude_components.[N]
    array<string>    Components excluded in security mode (Kerberos authentication enabled)
  flavors.master.[N]
    array<string>    Specifications supported by master nodes
  flavors.core.[N]
    array<string>    Specifications supported by core nodes
  flavors.task.[N]
    array<string>    Specifications supported by task nodes
  role_deploy_meta.[N].other.{*}
    object    Other extended attributes
  role_deploy_meta.[N].name
    string    Role name
  role_deploy_meta.[N].code_name
    string    Role name
  role_deploy_meta.[N].component
    string    Component to which the role belongs
  role_deploy_meta.[N].node_preference
    string    Node deployment preference
  role_deploy_meta.[N].count
    string    Maximum number of roles
  role_deploy_meta.[N].affinity
    string    Affinity
  role_deploy_meta.[N].affinity_target
    string    Objectives of affinity
  role_deploy_meta.[N].multi_instance
    integer    Whether multi-instance is enabled
  role_deploy_meta.[N].role_kind
    string    Role type
  role_deploy_meta.[N].constraints.[N]
    array<string>    Role restrictions, including restricted functions for a role, for example, **no_scale_in**.
  role_deploy_meta.[N].multi_az_placement
    string    Whether multi-AZ deployment is enabled
  role_deploy_meta.[N].arbitration_deployment
    boolean    Arbitration deployment
  role_deploy_meta.[N].support_elb
    boolean    Whether ELB is supported
  role_deploy_meta.[N].multi_affinity_group_enable
    boolean    Whether the multi-affinity group is enabled
  role_deploy_meta.[N].local_disks_anti_affinity
    boolean    Local disk anti-affinity
  role_deploy_meta.[N].multi_instance_name_pattern
    string    Multi-instance name pattern
  role_deploy_meta.[N].private_ip
    string    Private IP address
  role_deploy_meta.[N].weight
    string    Weight
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_types": [
    "analysis",
    "streaming",
    "mixed"
  ],
  "components": [
    {
      "available_cluster_types": [
        "analysis",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "An open source distributed SQL query engine.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Presto",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "Coordinator",
        "Worker"
      ],
      "version": "308",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "A framework that allows for the distributed processing of large data sets across clusters.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Hadoop",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "NameNode",
        "Zkfc",
        "JournalNode",
        "DataNode",
        "ResourceManager",
        "NodeManager",
        "JobHistoryServer",
        "TimelineServer"
      ],
      "version": "3.1.1",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "A fast and general engine for large-scale data processing.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Spark",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "JobHistory",
        "JDBCServer",
        "SparkResource"
      ],
      "version": "2.3.2",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "A scalable, distributed database that supports structured data storage for large tables.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "HBase",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "HMaster",
        "RegionServer",
        "ThriftServer",
        "RESTServer"
      ],
      "version": "2.1.1",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "A data warehouse infrastructure that provides data summarization and ad hoc querying.",
      "external_datasources": [
        {
          "name": "hive_metastore",
          "types": [
            "RDS_POSTGRES"
          ]
        }
      ],
      "multi_az_support_status": null,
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
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "A component that provides the Hadoop UI capability, which enables users to analyze and process Hadoop cluster data on browsers.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Hue",
      "other": {},
      "resource_requirement": [
        "privateIp:1"
      ],
      "valid_roles": [
        "Hue"
      ],
      "version": "3.11.0",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "Loader is a tool based on open source Sqoop 1.99.7, designed for efficiently transferring batch data between Apache Hadoop and structured datastores such as relational databases.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Loader",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "Sqoop"
      ],
      "version": "2.0.0",
      "visible": true
    },
    {
      "available_cluster_types": [
        "streaming",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "A publish-subscribe messaging rethought as a distributed commit log.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Kafka",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "Broker",
        "MirrorMaker"
      ],
      "version": "1.1.0",
      "visible": true
    },
    {
      "available_cluster_types": [
        "streaming",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "A distributed realtime computation system.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Storm",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "Nimbus",
        "UI",
        "Supervisor",
        "Logviewer"
      ],
      "version": "1.2.1",
      "visible": true
    },
    {
      "available_cluster_types": [
        "streaming",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "Flume is a distributed, reliable, and available service for efficiently collecting, aggregating, and moving large amounts of log data.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Flume",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "MonitorServer",
        "Flume"
      ],
      "version": "1.6.0",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": "An application framework which allows for a complex directed-acyclic-graph of tasks for processing data.",
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Tez",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "TezUI"
      ],
      "version": "0.9.1",
      "visible": true
    },
    {
      "available_cluster_types": [
        "analysis",
        "mixed"
      ],
      "children_components": [],
      "depend_on": null,
      "description": null,
      "external_datasources": null,
      "multi_az_support_status": null,
      "name": "Flink",
      "other": {},
      "resource_requirement": null,
      "valid_roles": [
        "FlinkResource"
      ],
      "version": "1.7.0",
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
        "min_disk_size": null,
        "min_mem_size": null,
        "min_node_num": 1,
        "min_root_disk_size": null,
        "other": {}
      },
      "core_combine": null,
      "core_separate": null,
      "master": null,
      "node_group_task": null,
      "other": {},
      "task": null,
      "task_combine": null,
      "task_separate": null
    },
    "other": {},
    "safe_mode_kerberos_exclude_components": null
  },
  "features": [
    "resources_plans",
    "scale_scripts",
    "obs_integration",
    "random_passwd_for_install",
    "log_collect",
    "spark_sql_validation_in_executor",
    "password_policy_v2",
    "safe_mode",
    "resize"
  ],
  "flavors": {
    "core": [
      "Si1.xlarge.4",
      "Si1.2xlarge.4",
      "Si1.4xlarge.4",
      "Si1.8xlarge.4"
    ],
    "master": [
      "Si1.xlarge.4",
      "Si1.2xlarge.4",
      "Si1.4xlarge.4",
      "Si1.8xlarge.4"
    ],
    "task": [
      "Si1.xlarge.4",
      "Si1.2xlarge.4",
      "Si1.4xlarge.4",
      "Si1.8xlarge.4"
    ]
  },
  "image_id": "ECS:X86:da4e770b-e849-446f-b6d9-e07fe06b3c9d,ECS:ARM:36a8924a-bf98-4de5-a6fc-215ee0e12ee8",
  "name": "MRS 2.1.0",
  "other": {},
  "resource_requirement": [
    "privateIp:2"
  ],
  "role_deploy_meta": [],
  "status": "BETA",
  "template_type": "root",
  "version_type": "basic"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
