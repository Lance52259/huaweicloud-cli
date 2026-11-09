# CreateCluster

This API is used to create an MRS cluster. Before using the API, you need to obtain the required resources.
 - Create or query a VPC and subnet.
 - Create or query a key pair using an ECS.
 - Obtain the region information by referring to [Regions and Endpoints](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0003.html).
 - Obtain the MRS version and supported components by referring to [Obtaining MRS Cluster Information](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html)."

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    AZ name, not support in multi-az cluster
    For details about AZs, see [Endpoints and Regions](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0003.html).
  --cluster_name
    required    string    body    Cluster name. It must be unique.
    
    A cluster name can contain only 2 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --cluster_type
    required    string    body    Cluster type. The options are as follows:
    - ANALYSIS: analysis cluster
    - STREAMING: streaming cluster
    - MIXED: hybrid cluster
    - CUSTOM: custom cluster, which is supported only by MRS 3.x.
  --cluster_version
    required    string    body    Cluster version, such as MRS 3.1.0
  --components
    required    string    body    List of component names, which are separated by commas (,). For details about the supported components, see [Obtaining MRS Cluster Information](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --login_mode
    required    string    body    Node login mode.
    - PASSWORD: password-based login. If this value is selected, **node_root_password** cannot be left blank.
    - KEYPAIR: key pair-based login. If this value is selected, **node_keypair_name** cannot be left blank."
  --manager_admin_password
    required    string    body    Password of the MRS Manager administrator.
    - Must contain 8 to 32 characters.
    - Must contain at least three of the following: uppercase letters, lowercase letters, digits, special characters (`~!@#$%^&*()-_=+\\|[{}];:'\",<.>/?), and spaces.
    - Cannot be the username or the username spelled backwards.
  --node_groups.[N].group_name
    required    string    body    Node group name. The value can contain a maximum of 64 characters, including uppercase and lowercase letters, digits, and underscores (_). The rules for configuring node groups are as follows:
    - master_node_default_group: master node group, which must be included in all cluster types.
    - core_node_analysis_group: analysis core node group, which must be included in analysis clusters and hybrid clusters.
    - core_node_streaming_group: streaming core node group, which must be included in streaming clusters and hybrid clusters.
    - task_node_analysis_group: analysis task node group. This node group can be selected for analysis clusters and hybrid clusters as required.
    - task_node_streaming_group: streaming task node group. This node group can be selected for streaming clusters and hybrid clusters as required.
    - node_group{x}: node group of the custom cluster. You can add multiple node groups as required. A maximum of nine node groups can be added."
  --node_groups.[N].node_num
    required    integer    body    Number of task nodes. The value ranges from 0 to 500 and the total number of core and task nodes cannot exceed 500.
  --node_groups.[N].node_size
    required    string    body    Instance specifications of a node, for example, c3.4xlarge.2.linux.bigdata. For details about instance specifications, see [ECS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9006.html) and [BMS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9001.html).          You are advised to obtain the specifications supported by the specific version in the corresponding region from the cluster creation page of the MRS console.
  --region
    required    string    body    Region of the cluster. For details, see [Regions and Endpoint](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0003.html).
  --safe_mode
    required    string    body    Running mode of an MRS cluster.
    - SIMPLE: normal cluster. In a normal cluster, Kerberos authentication is disabled, and users can use all functions provided by the cluster.
    - KERBEROS: KERBEROS: security cluster. In a security cluster, Kerberos authentication is enabled, and common users cannot use the file management and job management functions of an MRS cluster or view cluster resource usage and the job records of Hadoop and Spark. To use more cluster functions, the users must contact the Manager administrator to assign more permissions.      manager_admin_password:
  --subnet_name
    required    string    body    Subnet name.
    Perform the following operations to obtain the subnet name from the VPC console:
    1) Log in to the management console.
    2) Choose **Virtual Private Cloud** and click **Virtual Private Cloud** in the navigation pane.
    3) Locate the row that contains the target VPC and click the number in the **Subnets** column to view the subnet information and obtain the subnet name.
    At least one of **subnet_id** and **subnet_name** must be set. If the two parameters are set but do not match the same subnet, the cluster fails to be created. If only **subnet_name** is set and subnets with the same name exist in the VPC, the first subnet name in the VPC is used when a cluster is created. **subnet_id** is recommended.
  --vpc_name
    required    string    body    Name of the VPC where the subnet locates.
    Perform the following operations to obtain the VPC name from the VPC console:
    1) Log in to the VPC console.
    2) Choose **Virtual Private Cloud** and click **Virtual Private Cloud** in the navigation pane.
    On the **Virtual Private Cloud** page, obtain the VPC name from the list.
  --add_jobs.[N].arguments
    optional    string    body    Key parameter for program execution. The parameter is specified by the function of the user's program. MRS is only responsible for loading the parameter.
    The parameter contains a maximum of 150,000 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  --add_jobs.[N].file_action
    optional    string    body    Data import and export.
    - import
    - export
  --add_jobs.[N].hive_script_path
    optional    string    body    SQL program path. This parameter is needed by Spark Script and Hive Script jobs only, and must meet the following requirements:
    - The parameter contains a maximum of 1,023 characters, which cannot be special characters ;|&><'$. It cannot be left blank or full of spaces.
    - Files can be stored in HDFS or OBS. The path varies depending on the file system.
    - OBS: The path must start with **obs://**. Files or programs encrypted by KMS are not supported.
    - HDFS: The path must start with a slash (/).
    - The path must end with **.sql**. **sql** is case-insensitive.
  --add_jobs.[N].hql
    optional    string    body    HiveQL statement.
  --add_jobs.[N].input
    optional    string    body    Path for inputting data.
    Files can be stored in HDFS or OBS. The path varies depending on the file system.
    - OBS: The path must start with **obs://**. Files or programs encrypted by KMS are not supported.
    - HDFS: The path must start with a slash (/).
    The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  --add_jobs.[N].jar_path
    optional    string    body    Path of the JAR or SQL file for program execution. The parameter must meet the following requirements:
    - The parameter contains a maximum of 1,023 characters, which cannot be special characters ;|&>,<'$. It cannot be left blank or full of spaces.
    - Files can be stored in HDFS or OBS. The path varies depending on the file system.
    - OBS: The path must start with **obs://**. Files or programs encrypted by KMS are not supported.
    - HDFS: The path must start with a slash (/).
    - Spark Script must end with **.sql** while MapReduce and Spark JAR files must end with **.jar**. **sql** and **jar** are case-insensitive.
  --add_jobs.[N].job_log
    optional    string    body    Path for storing job logs that record job running status.
    Files can be stored in HDFS or OBS. The path varies depending on the file system.
    - OBS: The path must start with **obs://**.
    - HDFS: The path must start with a slash (/).
    The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  --add_jobs.[N].job_name
    optional    string    body    Job name.
    It contains only 1 to 64 letters, digits, hyphens (-), and underscores (_).
    
    Note:
    Identical job names are allowed but not recommended.
  --add_jobs.[N].job_type
    optional    integer    body    Job type code.
    - 1: MapReduce
    - 2: Spark
    - 3: Hive Script
    - 4: HiveSQL (not supported currently)
    - 5: DistCp, importing and exporting data (not supported currently)
    - 6: Spark Script
    - 7: Spark SQL, submitting SQL statements (not supported currently).
  --add_jobs.[N].output
    optional    string    body    Path for outputting data.
    Files can be stored in HDFS or OBS. The path varies depending on the file system.
    - OBS: The path must start with **obs://**.
    - HDFS: The path must start with a slash (/).
    
    If the path does not exist, the system will automatically create one.
    The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  --add_jobs.[N].shutdown_cluster
    optional    boolean    body    Whether to delete the cluster after the job execution is complete.
    
    - true: Yes
    
    - false: No
  --add_jobs.[N].submit_job_once_cluster_run
    optional    boolean    body    - true: Submit a job during cluster creation.
    - false: Submit a job after the cluster is created.
    Set this parameter to **true** here.
  --auto_create_default_security_group
    optional    boolean    body    Whether to create the default security group for the MRS cluster. The default value is **false**.
    If this parameter is set to **true**, the default security group will be created for the cluster regardless of whether **security_groups_id** is specified.
  --bootstrap_scripts.[N].action_stages.[N]
    optional    array<string>    body    Enums:
    - BEFORE_COMPONENT_FIRST_START: before the component starts for the first time
    - AFTER_COMPONENT_FIRST_START: after the component starts for the first time
    - BEFORE_SCALE_IN: before scale-in
    - AFTER_SCALE_IN: after scale-in
    - BEFORE_SCALE_OUT: before scale-out
    - AFTER_SCALE_OUT: after scale-out
  --bootstrap_scripts.[N].active_master
    optional    boolean    body    Whether the bootstrap action script runs only on active master nodes.
    The default value is **false**, indicating that the bootstrap action script can run on all master nodes.
  --bootstrap_scripts.[N].before_component_start
    optional    boolean    body    Time when the bootstrap action script is executed. Currently, the following two options are available: **Before component start** and **After component start**
    The default value is **false**, indicating that the bootstrap action script is executed after the component is started.
  --bootstrap_scripts.[N].fail_action
    optional    string    body    Whether to continue executing subsequent scripts and creating a cluster after the bootstrap action script fails to be executed.
    
    The default value is **errorout**, indicating that the action is stopped.
    
    Note:
    You are advised to set this parameter to **continue** in the commissioning phase so that the cluster can continue to be installed and started no matter whether the bootstrap action is successful.
    
    Enums:
    - continue: Continue to execute subsequent scripts.
    - errorout: Stop the action.
  --bootstrap_scripts.[N].name
    optional    string    body    Name of a bootstrap action script. It must be unique in a cluster.
    
    The value can contain only digits, letters, spaces, hyphens (-), and underscores (_) and must not start with a space.
    
    The value can contain 1 to 64 characters.
  --bootstrap_scripts.[N].nodes.[N]
    optional    array<string>    body    Type of a node where the bootstrap action script is executed. The value can be **Master**, **Core**, or **Task**.
  --bootstrap_scripts.[N].parameters
    optional    string    body    Bootstrap action script parameters.
  --bootstrap_scripts.[N].start_time
    optional    integer    body    Execution time of a single boot action script.
  --bootstrap_scripts.[N].state
    optional    string    body    Running status of a single boot action script.
    - PENDING
    - IN_PROGRESS
    - SUCCESS
    - FAILURE
  --bootstrap_scripts.[N].uri
    optional    string    body    Path of a bootstrap action script. Set this parameter to an OBS bucket path or a local VM path. - OBS bucket path: Enter a script path manually. For example, enter the path of the public sample script provided by MRS. Example: obs://bootstrap/presto/presto-install.sh. If **dualroles** is installed, the parameter of the **presto-install.sh** script is **dualroles**. If **worker** is installed, the parameter of the **presto-install.sh** script is **worker**. Based on the Presto usage habit, you are advised to install **dualroles** on the active master nodes and **worker** on the core nodes. - Local VM path: Enter a script path. The script path must start with a slash (/) and end with **.sh**.
  --charge_info.charge_mode
    optional    string    body    Billing mode.
    Value range:
    - prePaid： indicates the yearly/monthly billing mode. This parameter value is not supported currently.
    - postPaid： indicates the pay-per-use billing mode.
  --charge_info.is_auto_pay
    optional    boolean    body    Whether the order will be automatically paid. This parameter is available for yearly/monthly mode. By default, the automatic payment is disabled. The options are as follows:
    - true: The system automatically selects available discounts and coupons, and then pays for the order with the Huawei Cloud account balances. If the automatic payment fails, an order in Pending payment state is generated waiting for manual payment.
    - false: The user needs to pay for the bill after use available discounts and coupons.
  --charge_info.period_num
    optional    integer    body    Number of periods. This parameter is valid and mandatory only when charge_mode is set to prePaid. 
    - If period_type is set to month, the value ranges from 1 to 9.
    - If period_type is set to year, the value ranges from 1 to 3.
  --charge_info.period_type
    optional    string    body    Period type. The options are as follows:
    - month: The cluster is billed by month.
    - year: The cluster is billed by year.
    - day: The cluster is billed on a pay-per-use basis.
  --component_configs.[N].component_name
    optional    string    body    The component name
  --component_configs.[N].configs.[N].config_file_name
    optional    string    body    The configuration file name. Only the file names displayed on the MRS component configuration page are supported.
  --component_configs.[N].configs.[N].key
    optional    string    body    The configuration name. Only the configuration names displayed on the MRS component configuration page are supported.
  --component_configs.[N].configs.[N].value
    optional    string    body    The configuration value
  --eip_address
    optional    string    body    An EIP bound to an MRS cluster can be used to access MRS Manager. The EIP must have been created and must be in the same region as the cluster.
  --eip_id
    optional    string    body    ID of the bound EIP. This parameter is mandatory when **eip_address** is configured. To obtain the EIP ID, log in to the VPC console, choose **Network** > **Elastic IP and Bandwidth** > **Elastic IP**, click the EIP to be bound, and obtain the ID in the **Basic Information** area.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
    
    When creating a cluster, associate the enterprise project ID with the cluster.
    
    The default value is **0**, indicating the **default** enterprise project.
    
    To obtain the enterprise project ID, see the **id** value in the **enterprise_project field data structure** table in section **Querying the Enterprise Project List** of the **Enterprise Management API Reference**.
  --external_datasources.[N].cluster_id
    optional    string    body    ID of the associated cluster
  --external_datasources.[N].component_name
    optional    string    body    Component name
  --external_datasources.[N].connector_id
    optional    string    body    Data connection ID
  --external_datasources.[N].map_id
    optional    integer    body    Data connection association ID
  --external_datasources.[N].role_type
    optional    string    body    Component role type. 
    - hive_metastore：Hive Metastore role
    - hive_data：Hive role
    - hbase_data：Hbase role
    - ranger_data：Ranger role
  --external_datasources.[N].source_type
    optional    string    body    Data connection type.
    - LOCAL_DB：local metadata
    - RDS_POSTGRES：RDS PostgreSQL database
    - RDS_MYSQL：RDS MySQL database
    - gaussdb-mysql：GaussDB(for MySQL)
  --external_datasources.[N].status
    optional    integer    body    Data connection status. 
    - 0：normal
    - 1：in use
  --is_dec_project
    optional    boolean    body    Whether the cluster is specific for the DeC. The default value is false.
  --log_collection
    optional    integer    body    Whether to collect logs when cluster creation fails.
    The default value is **1**, indicating that OBS buckets will be created and only used to collect logs that record MRS cluster creation failures.
    Enums:
      - 0: Do not collect.
      - 1: Collect.
     enum:
        - 0
        - 1
  --log_uri
    optional    string    body    The OBS path to which cluster logs are dumped. 
    After the log dump function is enabled, the read and write permissions on the OBS path are required to upload logs. 
    Configure the default agency MRS_ECS_DEFULT_AGENCY or customize an agency with the read and write permissions on the OBS path. 
    For details, see Configuring a Storage-Compute Decoupled Cluster (Agency). 
    This parameter is available only for cluster versions that support dumping cluster logs to OBS.
  --mrs_ecs_default_agency
    optional    string    body    Name of the agency bound to a cluster node by default. The value is fixed to **MRS_ECS_DEFAULT_AGENCY**.
    An agency allows ECS or BMS to manage MRS resources. You can configure an agency of the ECS type to automatically obtain the AK/SK to access OBS.
    
    The **MRS_ECS_DEFAULT_AGENCY** agency has the OBS OperateAccess permission of OBS and the CES FullAccess (for users who have enabled fine-grained policies), CES Administrator, and KMS Administrator permissions in the region where the cluster is located."
  --node_groups.[N].assigned_roles.[N]
    optional    array<string>    body    This parameter is mandatory when the cluster type is **CUSTOM**. You can specify the roles deployed in a node group. This parameter is an array of strings. Each string represents a role expression.
    Definition of the role expression:
    - If the role is deployed on all nodes in the node group, use the expression {role name}, for example, DataNode.
    - If the role is deployed on a node with a specified index in the node group, use the expression {role name}:{index1},{index2}...,{indexN}, for example, NameNode:1,2. The index starts from 1.
    - If some roles support multi-instance deployment (that is, multiple instances with the same role are deployed on a node), use the expression {role name}[{instance count}], for example, EsNode[9].
    
    For details about the available roles, see [Roles and Components Supported by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0106.html)."
  --node_groups.[N].auto_scaling_policy.auto_scaling_enable
    optional    boolean    body    Whether to enable the auto scaling rule.
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].action_stage
    optional    string    body    Time when a script is executed.
    
    Enums:
    - before_scale_out: before scale-out
    - before_scale_in: before scale-in
    - after_scale_out: after scale-out
    - after_scale_in: after scale-in
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].active_master
    optional    boolean    body    Whether the custom automation script runs only on the active master node.
    
    The default value is **false**, indicating that the custom automation script can run on all master nodes.
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].fail_action
    optional    string    body    Whether to continue to execute subsequent scripts and create a cluster if the custom automation script fails to be executed.
    
    Note:
    
    - You are advised to set this parameter to **continue** in the commissioning phase so that the cluster can continue to be installed and started no matter whether the custom automation script is executed successfully.
    
    - The scale-in operation cannot be undone. Therefore, **fail_action** must be set to **continue** for the scripts that are executed after scale-in.
    
    Enums:
    - continue: Continue to execute subsequent scripts.
    - errorout: Stop the action.
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].name
    optional    string    body    Name of a custom automation script. It must be unique in a same cluster.
    
    The value can contain only digits, letters, spaces, hyphens (-), and underscores (_) and must not start with a space.
    
    The value can contain 1 to 64 characters.
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].nodes.[N]
    optional    array<string>    body    Name of the node group where the customized automation script is executed.
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].parameters
    optional    string    body    Parameters of a custom automation script.
    
    Multiple parameters are separated by space.
    The following predefined system parameters can be passed:
    - ${mrs_scale_node_num}: Number of the nodes to be added or removed
    - ${mrs_scale_type}: Scaling type. The value can be **scale_out** or **scale_in**.
    - ${mrs_scale_node_hostnames}: Hostnames of the nodes to be added or removed
    - ${mrs_scale_node_ips}: IP addresses of the nodes to be added or removed
    - ${mrs_scale_rule_name}: Name of the rule that triggers auto scaling
    
    Other user-defined parameters are used in the same way as those of common shell scripts. Parameters are separated by space.
  --node_groups.[N].auto_scaling_policy.exec_scripts.[N].uri
    optional    string    body    Path of a custom automation script. Set this parameter to an OBS bucket path or a local VM path.
    - OBS bucket path: Enter a script path manually. Example: obs://XXX/scale.sh
    - Local VM path: Enter a script path. The script path must start with a slash (/) and end with **.sh**.
  --node_groups.[N].auto_scaling_policy.max_capacity
    optional    integer    body    Maximum number of nodes in the node group.
    Value range: [0, 500]
  --node_groups.[N].auto_scaling_policy.min_capacity
    optional    integer    body    Minimum number of nodes left in the node group.
    Value range: [0, 500]
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].effective_days.[N]
    optional    array<string>    body    枚举值：
    - MONDAY
    - TUESDAY
    - WEDNESDAY
    - THURSDAY
    - FRIDAY
    - SATURDAY
    - SUNDAY
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].end_time
    optional    string    body    End time of a resource plan. The value is in the same format as that of **start_time**. The interval between **end_time** and **start_time** must be greater than or equal to 30 minutes.
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].max_capacity
    optional    integer    body    Maximum number of the preserved nodes in a node group in a resource plan.
    
    Value range: 0 to 500
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].min_capacity
    optional    integer    body    Minimum number of the preserved nodes in a node group in a resource plan.
    
    Value range: 0 to 500
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].period_type
    optional    string    body    Period type of a resource plan. Currently, only the following period type is supported:
    
    daily
  --node_groups.[N].auto_scaling_policy.resources_plans.[N].start_time
    optional    string    body    Start time of a resource plan. The value is in the format of **hour:minute**, indicating that the time ranges from 0:00 to 23:59.
  --node_groups.[N].auto_scaling_policy.rules.[N].adjustment_type
    optional    string    body    Auto scaling rule adjustment type.
    
    Enums:
    - scale_out: cluster scale-out
    - scale_in: cluster scale-in
  --node_groups.[N].auto_scaling_policy.rules.[N].cool_down_minutes
    optional    integer    body    Cluster cooling time after an auto scaling rule is triggered, when no auto scaling operation is performed. The unit is minute.
    
    Value range: 0 to 10,080. One week is equal to 10,080 minutes.
  --node_groups.[N].auto_scaling_policy.rules.[N].description
    optional    string    body    Description about an auto scaling rule.
    
    It contains a maximum of 1,024 characters.
  --node_groups.[N].auto_scaling_policy.rules.[N].name
    optional    string    body    Name of an auto scaling rule.
    
    It contains only 1 to 64 letters, digits, hyphens (-), and underscores (_).
    
    Rule names must be unique in a node group.
  --node_groups.[N].auto_scaling_policy.rules.[N].scaling_adjustment
    optional    integer    body    Number of nodes that can be adjusted once.
    
    Value range: 1 to 100
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.comparison_operator
    optional    string    body    Metric judgment logic operator. The options are as follows:
    - LT: less than
    - GT: greater than
    - LTOE: less than or equal to
    - GTOE: greater than or equal to
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.evaluation_periods
    optional    integer    body    Number of consecutive five-minute periods, during which a metric threshold is reached.
    
    Value range: 1 to 288
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_name
    optional    string    body    Metric name.
    This trigger condition makes a judgment according to the value of the metric. The value contains a maximum of 64 characters.
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    Metric threshold.
    The value must be an integer or a number with two decimal places.
  --node_groups.[N].charge_info.charge_mode
    optional    string    body    Billing mode.
    Value range:
    - prePaid： indicates the yearly/monthly billing mode. This parameter value is not supported currently.
    - postPaid： indicates the pay-per-use billing mode.
  --node_groups.[N].charge_info.is_auto_pay
    optional    boolean    body    Whether the order will be automatically paid. This parameter is available for yearly/monthly mode. By default, the automatic payment is disabled. The options are as follows:
    - true: The system automatically selects available discounts and coupons, and then pays for the order with the Huawei Cloud account balances. If the automatic payment fails, an order in Pending payment state is generated waiting for manual payment.
    - false: The user needs to pay for the bill after use available discounts and coupons.
  --node_groups.[N].charge_info.period_num
    optional    integer    body    Number of periods. This parameter is valid and mandatory only when charge_mode is set to prePaid. 
    - If period_type is set to month, the value ranges from 1 to 9.
    - If period_type is set to year, the value ranges from 1 to 3.
  --node_groups.[N].charge_info.period_type
    optional    string    body    Period type. The options are as follows:
    - month: The cluster is billed by month.
    - year: The cluster is billed by year.
    - day: The cluster is billed on a pay-per-use basis.
  --node_groups.[N].data_volume.size
    optional    integer    body    Data disk size, in GB. The value ranges from 10 to 32,768.
  --node_groups.[N].data_volume.type
    optional    string    body    Disk type.
    The following disk types are supported:
    - SATA: common I/O disk
    - SAS: high I/O disk
    - SSD: ultra-high I/O disk
    - GPSSD: general-purpose SSD disk
  --node_groups.[N].data_volume_count
    optional    integer    body    Number of data disks on a node. The value ranges from 0 to 20.
  --node_groups.[N].root_volume.size
    optional    integer    body    Data disk size, in GB. The value ranges from 10 to 32,768.
  --node_groups.[N].root_volume.type
    optional    string    body    Disk type.
    The following disk types are supported:
    - SATA: common I/O disk
    - SAS: high I/O disk
    - SSD: ultra-high I/O disk
    - GPSSD: general-purpose SSD disk
  --node_keypair_name
    optional    string    body    Name of a key pair. You can use a key pair to log in to a node in the cluster.
  --node_root_password
    optional    string    body    Password of user **root** for logging in to a cluster node.
    A password must meet the following requirements:
    - Must contain 8 to 26 characters.
    - Must contain at least three of the following: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?), but must not contain spaces.
    - Cannot be the username or the username spelled backwards."
  --security_groups_id
    optional    string    body    Security group ID of the cluster.
    - If this parameter is left blank, MRS automatically creates a security group, whose name starts with **mrs_{cluster_name}**.
    - If this parameter is not left blank, a fixed security group is used to create a cluster. The passed ID must be the security group ID owned by the current tenant. The security group needs to include an inbound rule in which all protocols and all ports are allowed and the source is the IP address of the specified node on the management plane.
  --smn_notify.subscription_name
    optional    string    body    The name of the subscription rule is also required. If not filled in, it will default to "default_alert_rule".
  --smn_notify.topic_urn
    optional    string    body    The topic URN of SMN notification service is required to be filled in if alarm subscription needs to be enabled.
  --subnet_id
    optional    string    body    Subnet ID. Perform the following operations to obtain the subnet ID from the VPC console:
    1) Log in to the VPC console.
    2) Choose **Virtual Private Cloud** and click **Virtual Private Cloud** in the navigation pane.
    3) Locate the row that contains the target VPC and click the number in the **Subnets** column to view the subnet information.
    4) Click the subnet name to obtain the network ID.
    At least one of **subnet_id** and **subnet_name** must be set. If the two parameters are set but do not match the same subnet, the cluster fails to be created. **subnet_id** is recommended.
  --tags.[N].key
    optional    string    body    Tag key.
  --tags.[N].value
    optional    string    body    Tag value.
  --template_id
    optional    string    body    Template used for node deployment when the cluster type is **CUSTOM**.
    - mgmt_control_combined_v2: template for jointly deploying the management and control nodes. The management and control roles are co-deployed on the master node, and data instances are deployed in the same node group. This deployment mode applies to scenarios where the number of nodes is less than 100, reducing costs.
    - mgmt_control_separated_v2: The management and control roles are deployed on different master nodes, and data instances are deployed in the same node group. This deployment mode is applicable to a cluster with 100 to 500 nodes and delivers better performance in high-concurrency load scenarios.
    - mgmt_control_data_separated_v2: The management and control roles are deployed on different master nodes, and data instances are deployed in different node groups. This deployment mode is applicable to a cluster with more than 500 nodes. Components can be deployed separately, which can be used for a larger cluster scale."
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS CreateCluster/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS CreateCluster/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
        "key": "app",
        "value": "test"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS CreateCluster/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cluster_id
    string    Cluster ID, which is returned by the system after the cluster is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": "da1592c2-bb7e-468d-9ac9-83246e95447a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
