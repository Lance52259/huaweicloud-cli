# CreateCluster

This API is used to create an MRS cluster and submit a job in the cluster. This API is incompatible with Sahara.

 A maximum of 10 clusters can be concurrently created.

 Before using the API, you need to obtain the required resources.

 - Create or query a VPC and subnet.

 - Create or query a key pair using an ECS.

 - Obtain the region information by referring to **Regions and Endpoints (mrs_02_0003.xml)**.

 - Obtain the MRS version and supported components by referring to [Obtaining MRS Cluster Information](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).

- Service: MRS (MRS)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/run-job-flow`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --available_zone_id
    required    string    body    AZ ID.
     - CN North-Beijing1 AZ1 (cn-north-1a): ae04cf9d61544df3806a3feeb401b204
     - CN North-Beijing1 AZ2 (cn-north-1b): d573142f24894ef3bd3664de068b44b0
     - CN East-Shanghai2 AZ1 (cn-east-2a): 72d50cedc49846b9b42c21495f38d81c
     - CN East-Shanghai2 AZ2 (cn-east-2b): 38b0f7a602344246bcb0da47b5d548e7
     - CN East-Shanghai2 AZ3 (cn-east-2c): 5547fd6bf8f84bb5a7f9db062ad3d015
     - CN South-Guangzhou AZ1 (cn-south-1a): 34f5ff4865cf4ed6b270f15382ebdec5
     - CN South-Guangzhou AZ2 (cn-south-2b): 043c7e39ecb347a08dc8fcb6c35a274e
     - CN South-Guangzhou AZ3 (cn-south-1c): af1687643e8c4ec1b34b688e4e3b8901
     - CN North-Beijing4 AZ1 (cn-north-4a): effdcbc7d4d64a02aa1fa26b42f56533
     - CN North-Beijing4 AZ2 (cn-north-4b): a0865121f83b41cbafce65930a22a6e8
     - CN North-Beijing4 AZ3 (cn-north-4c): 2dcb154ac2724a6d92e9bcc859657c1e
  --billing_type
    required    integer    body    Cluster billing mode.
    
     12: Pay-per-use Only pay-per-use clusters can be created by calling APIs.
  --cluster_name
    required    string    body    Cluster name. It must be unique.
     It contains only 1 to 64 letters, digits, hyphens (-), and underscores (_).
  --cluster_version
    required    string    body    Cluster version.
     Currently, MRS 1.9.2 and MRS 3.1.0 are supported.
  --component_list.[N].component_name
    required    string    body    Component name.
  --data_center
    required    string    body    Region of the cluster. For details, see [Regions and Endpoints](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0003.html).
  --safe_mode
    required    integer    body    Running mode of an MRS cluster.
     - 0: normal cluster. In a normal cluster, Kerberos authentication is disabled, and users can use all functions provided by the cluster.
     - 1: security cluster. In a security cluster, Kerberos authentication is enabled, and common users cannot use the file management and job management functions of an MRS cluster or view cluster resource usage and the job records of Hadoop and Spark. In this case, if you want to use more cluster functions, contact the MRS Manager administrator to assign more permissions to you.
  --subnet_id
    required    string    body    Subnet ID. Perform the following operations to obtain the subnet ID from the VPC console:
     1) Log in to the management console.
     2) Choose **Virtual Private Cloud** and click **Virtual Private Cloud** in the navigation pane.
     3) Locate the row that contains the target VPC and click the number in the **Subnets** column to view the subnet information.
     4) Click the subnet name to obtain the network ID.
    
     At least one of **subnet_id** and **subnet_name** must be set. If the two parameters are set but do not match the same subnet, the cluster fails to be created. **subnet_id** is recommended.
  --subnet_name
    required    string    body    Subnet name.
     Perform the following operations to obtain the subnet name from the VPC console:
     1) Log in to the management console.
     2) Choose **Virtual Private Cloud** and click **Virtual Private Cloud** in the navigation pane.
     3) Locate the row that contains the target VPC and click the number in the **Subnets** column to view the subnet information and obtain the subnet name.
    
     At least one of **subnet_id** and **subnet_name** must be set. If the two parameters are set but do not match the same subnet, the cluster fails to be created. If only **subnet_name** is set and subnets with the same name exist in the VPC, the first subnet name in the VPC is used when a cluster is created. **subnet_id** is recommended.
  --vpc
    required    string    body    Name of the VPC where the subnet locates.
     Perform the following operations to obtain the VPC name from the VPC console:
     1) Log in to the management console.
     2) Choose **Virtual Private Cloud** and click **Virtual Private Cloud** in the navigation pane.
     On the **Virtual Private Cloud** page, obtain the VPC name from the list.
  --vpc_id
    required    string    body    ID of the VPC where the subnet locates.
     Perform the following operations to obtain the VPC ID from the VPC console:
     1) Log in to the management console.
     2) Choose **Virtual Private Cloud** and click **Virtual Private Cloud** in the navigation pane.
    
     On the **Virtual Private Cloud** page, obtain the VPC ID from the list.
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
     - OBS: The path must start with **s3a://**. Files or programs encrypted by KMS are not supported.
     - HDFS: The path must start with a slash (/).
     - The path must end with **.sql**. **sql** is case-insensitive.
  --add_jobs.[N].hql
    optional    string    body    HiveQL statement.
  --add_jobs.[N].input
    optional    string    body    Path for inputting data.
     Files can be stored in HDFS or OBS. The path varies depending on the file system.
     - OBS: The path must start with **s3a://**. Files or programs encrypted by KMS are not supported.
     - HDFS: The path must start with a slash (/).
     The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  --add_jobs.[N].jar_path
    optional    string    body    Path of the JAR or SQL file for program execution. The parameter must meet the following requirements:
     - The parameter contains a maximum of 1,023 characters, which cannot be special characters ;|&>,<'$. It cannot be left blank or full of spaces.
     - Files can be stored in HDFS or OBS. The path varies depending on the file system.
     - OBS: The path must start with **s3a://**. Files or programs encrypted by KMS are not supported.
     - HDFS: The path must start with a slash (/).
     - Spark Script must end with **.sql** while MapReduce and Spark JAR files must end with **.jar**. **sql** and **jar** are case-insensitive.
  --add_jobs.[N].job_log
    optional    string    body    Path for storing job logs that record job running status.
     Files can be stored in HDFS or OBS. The path varies depending on the file system.
     - OBS: The path must start with **s3a://**.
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
     - OBS: The path must start with **s3a://**.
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
    
     Enums:
     - continue: Continue to execute subsequent scripts.
     - errorout: Stop the action.
  --bootstrap_scripts.[N].name
    optional    string    body    Name of a bootstrap action script. It must be unique in a cluster.
    
     The value can contain only digits, letters, spaces, hyphens (-), and underscores (_) and must not start with a space.
    
     The value can contain 1 to 64 characters.
  --bootstrap_scripts.[N].nodes.[N]
    optional    array<string>    body    Name of the node group where the customized automation script is executed (Non-custom clusters can also use node types, including Master, Core, and Task.)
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
    optional    string    body    Path of a bootstrap action script. Set this parameter to an OBS bucket path or a local VM path.
     - OBS bucket path: Enter a script path manually. For example, enter the path of the public sample script provided by MRS. Example: s3a://bootstrap/presto/presto-install.sh. If **dualroles** is installed, the parameter of the **presto-install.sh** script is **dualroles**. If **worker** is installed, the parameter of the **presto-install.sh** script is **worker**. Based on the Presto usage habit, you are advised to install **dualroles** on the active master nodes and **worker** on the core nodes.
     - Local VM path: Enter a script path. The script path must start with a slash (/) and end with **.sh**.
  --cluster_admin_secret
    optional    string    body    Password of the MRS Manager administrator.
     - Must contain 8 to 32 characters.
     - Cannot be the username or the username spelled backwards.
     - Must contain at least three of the following:
     - Lowercase letters
     - Uppercase letters
     - Digits
     - Special characters `~!@#$%^&*()-_=+\|[{}];:'",<.>/? and spaces
  --cluster_master_secret
    optional    string    body    Password of user **root** for logging in to a cluster node. If **login_mode** is set to **0**, the request body contains the **cluster_master_secret** field.
    
    A password must meet the following requirements:
    - Must contain 8 to 26 characters.
    - Must contain at least three of the following: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?), but must not contain spaces.
    - Cannot be the username or the username spelled backwards.
  --cluster_type
    optional    integer    body    Cluster type.
    
    The default value is **0**.
    
    Note: Currently, hybrid clusters cannot be created using APIs.
    
    Enums:
    - 0: analysis cluster
    - 1: streaming cluster
  --core_data_volume_count
    optional    integer    body    This parameter is a multi-disk parameter, indicating the number of data disks of the core node.
     Value range: 1 to 20
  --core_data_volume_size
    optional    integer    body    This parameter is a multi-disk parameter, indicating the data disk storage space of the core node. To increase data storage capacity, you can add disks at the same time when creating a cluster.
    
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
  --core_data_volume_type
    optional    string    body    This parameter is a multi-disk parameter, indicating the data disk storage type of the core node. Currently, SATA, SAS, SSD, and GPSSD are supported.
  --core_node_num
    optional    integer    body    Number of core nodes.
    
    Value range: 1 to 500
    
    A maximum of 500 core nodes are supported by default. If more than 500 core nodes are required, increase the quota.
  --core_node_size
    optional    string    body    Instance specifications of the core node, for example, c3.4xlarge.2.linux.bigdata. For details about instance specifications, see [ECS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9006.html) and [BMS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9001.html).          You are advised to obtain the specifications supported by the specific version in the corresponding region from the cluster creation page of the MRS console.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
    
    When creating a cluster, associate the enterprise project ID with the cluster.
    
    The default value is **0**, indicating the **default** enterprise project.
    
    To obtain the enterprise project ID, see the **id** value in the **enterprise_project field data structure** table in section **Querying the Enterprise Project List** of the **Enterprise Management API Reference**."
  --log_collection
    optional    integer    body    Whether to collect logs when cluster creation fails.
    
    The default value is **1**, indicating that OBS buckets will be created and only used to collect logs that record MRS cluster creation failures.
    
    Enums:
    - 0: Do not collect.
    - 1: Collect.
  --login_mode
    optional    integer    body    Cluster login mode. The default value is **1**.
    - If **login_mode** is set to **0**, the request body contains the **cluster_master_secret** field.
    - If **login_mode** is set to **1**, the request body contains the **node_public_cert_name** field.
    
    Enums:
    - 0: password
    - 1: key pair
  --master_data_volume_count
    optional    integer    body    This parameter is a multi-disk parameter, indicating the number of data disks of the master node. The value can be set to **1** only.
  --master_data_volume_size
    optional    integer    body    This parameter is a multi-disk parameter, indicating the data disk storage space of the master node. To increase data storage capacity, you can add disks at the same time when creating a cluster.
    
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
  --master_data_volume_type
    optional    string    body    This parameter is a multi-disk parameter, indicating the data disk storage type of the master node. Currently, SATA, SAS, SSD, and GPSSD are supported.
  --master_node_num
    optional    integer    body    Number of master nodes. If cluster HA is enabled, set this parameter to **2**. If cluster HA is disabled, set this parameter to **1**. In MRS 3.x, this parameter cannot be set to **1**.
  --master_node_size
    optional    string    body    Instance specifications of the master node, for example, c3.4xlarge.2.linux.bigdata. MRS supports host specifications determined by CPU, memory, and disk space. For details about instance specifications, see [ECS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9006.html) and [BMS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9001.html).          You are advised to obtain the specifications supported by the specific version in the corresponding region from the cluster creation page of the MRS console.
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
    optional    array<string>    body    Type of a node where the custom automation script is executed. The node type can be master, core, or task.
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
    
     - OBS bucket path: Enter a script path manually. Example: s3a://XXX/scale.sh
    
     - Local VM path: Enter a script path. The script path must start with a slash (/) and end with **.sh**.
  --node_groups.[N].auto_scaling_policy.max_capacity
    optional    integer    body    Maximum number of nodes in the node group.
    
     Value range: 0 to 500
  --node_groups.[N].auto_scaling_policy.min_capacity
    optional    integer    body    Minimum number of nodes left in the node group.
    
     Value range: 0 to 500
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
    
    This trigger condition makes a judgment according to the value of the metric.
    
     The value contains a maximum of 64 characters.
  --node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    Metric threshold.
    
    The value must be an integer or a number with two decimal places.
  --node_groups.[N].data_volume_count
    optional    integer    body    Number of data disks of a node.
    Value range: 0 to 20
  --node_groups.[N].data_volume_size
    optional    integer    body    Data disk storage space of a node.
    Value range: 100 GB to 32,000 GB
  --node_groups.[N].data_volume_type
    optional    string    body    Data disk storage type of a node. Currently, SATA, SAS, and SSD are supported.
    - SATA: Common I/O
    - SAS: High I/O
    - SSD: Ultra-high I/O
    - GPSSD: General-purpose SSD
  --node_groups.[N].group_name
    optional    string    body    group_name
    - master_node_default_group
    - core_node_analysis_group
    - core_node_streaming_group
    - task_node_analysis_group
    - task_node_streaming_group
  --node_groups.[N].node_num
    optional    integer    body    Number of task nodes. The value ranges from 0 to 500 and the total number of core and task nodes cannot exceed 500.
  --node_groups.[N].node_size
    optional    string    body    Instance specifications of the node, for example, c3.4xlarge.2.linux.bigdata. MRS supports host specifications determined by CPU, memory, and disk space. For details about instance specifications, see [ECS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9006.html) and [BMS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9001.html). 
    
    You are advised to obtain the specifications supported by the specific version in the corresponding region from the cluster creation page of the MRS console.
  --node_groups.[N].root_volume_size
    optional    string    body    System disk storage space of a node.
  --node_groups.[N].root_volume_type
    optional    string    body    System disk storage type of a node. Currently, SATA, SAS, and SSD are supported.
    - SATA: Common I/O
    - SAS: High I/O
    - SSD: Ultra-high I/O
    - GPSSD: General-purpose SSD
  --node_public_cert_name
    optional    string    body    Name of a key pair. You can use a key pair to log in to a node in the cluster. If **login_mode** is set to **1**, the request body contains the **node_public_cert_name** field.
  --security_groups_id
    optional    string    body    Security group ID of the cluster.
     - If this parameter is left blank, MRS automatically creates a security group, whose name starts with **mrs_{cluster_name}**.
    
     - If this parameter is not left blank, a fixed security group is used to create a cluster. The passed ID must be the security group ID owned by the current tenant. The security group must include an inbound rule in which all protocols and all ports are allowed and the source is the IP address of the specified node on the management plane.
  --tags.[N].key
    optional    string    body    Key. - It contains a maximum of 36 Unicode characters and cannot be an empty string.
    - The tag key cannot start or end with spaces or contain non-printable ASCII characters (0–31) and the following special characters: =*<>\,|/
    - The key must be unique for each resource.
  --tags.[N].value
    optional    string    body    Value.
    - It contains a maximum of 43 Unicode characters and can be an empty string.
    - The tag value cannot start or end with spaces or contain non-printable ASCII characters (0–31) and the following special characters: =*<>\,|/
  --task_node_groups.[N].auto_scaling_policy.auto_scaling_enable
    optional    boolean    body    Whether to enable the auto scaling rule.
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].action_stage
    optional    string    body    Time when a script is executed.
    
     Enums:
     - before_scale_out: before scale-out
     - before_scale_in: before scale-in
     - after_scale_out: after scale-out
     - after_scale_in: after scale-in
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].active_master
    optional    boolean    body    Whether the custom automation script runs only on the active master node.
    
    The default value is **false**, indicating that the custom automation script can run on all master nodes.
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].fail_action
    optional    string    body    Whether to continue to execute subsequent scripts and create a cluster if the custom automation script fails to be executed.
    
     Note:
    
     - You are advised to set this parameter to **continue** in the commissioning phase so that the cluster can continue to be installed and started no matter whether the custom automation script is executed successfully.
    
     - The scale-in operation cannot be undone. Therefore, **fail_action** must be set to **continue** for the scripts that are executed after scale-in.
    
     Enums:
     - continue: Continue to execute subsequent scripts.
     - errorout: Stop the action.
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].name
    optional    string    body    Name of a custom automation script. It must be unique in a same cluster.
    
     The value can contain only digits, letters, spaces, hyphens (-), and underscores (_) and must not start with a space.
    
     The value can contain 1 to 64 characters.
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].nodes.[N]
    optional    array<string>    body    Type of a node where the custom automation script is executed. The node type can be master, core, or task.
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].parameters
    optional    string    body    Parameters of a custom automation script.
    
     Multiple parameters are separated by space.
     The following predefined system parameters can be passed:
     - ${mrs_scale_node_num}: Number of the nodes to be added or removed
     - ${mrs_scale_type}: Scaling type. The value can be **scale_out** or **scale_in**.
     - ${mrs_scale_node_hostnames}: Hostnames of the nodes to be added or removed
     - ${mrs_scale_node_ips}: IP addresses of the nodes to be added or removed
     - ${mrs_scale_rule_name}: Name of the rule that triggers auto scaling
    
    
     Other user-defined parameters are used in the same way as those of common shell scripts. Parameters are separated by space.
  --task_node_groups.[N].auto_scaling_policy.exec_scripts.[N].uri
    optional    string    body    Path of a custom automation script. Set this parameter to an OBS bucket path or a local VM path.
    
     - OBS bucket path: Enter a script path manually. Example: s3a://XXX/scale.sh
    
     - Local VM path: Enter a script path. The script path must start with a slash (/) and end with **.sh**.
  --task_node_groups.[N].auto_scaling_policy.max_capacity
    optional    integer    body    Maximum number of nodes in the node group.
    
     Value range: 0 to 500
  --task_node_groups.[N].auto_scaling_policy.min_capacity
    optional    integer    body    Minimum number of nodes left in the node group.
    
     Value range: 0 to 500
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].end_time
    optional    string    body    End time of a resource plan. The value is in the same format as that of **start_time**. The interval between **end_time** and **start_time** must be greater than or equal to 30 minutes.
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].max_capacity
    optional    integer    body    Maximum number of the preserved nodes in a node group in a resource plan.
    
     Value range: 0 to 500
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].min_capacity
    optional    integer    body    Minimum number of the preserved nodes in a node group in a resource plan.
    
     Value range: 0 to 500
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].period_type
    optional    string    body    Period type of a resource plan. Currently, only the following period type is supported:
    
    daily
  --task_node_groups.[N].auto_scaling_policy.resources_plans.[N].start_time
    optional    string    body    Start time of a resource plan. The value is in the format of **hour:minute**, indicating that the time ranges from 0:00 to 23:59.
  --task_node_groups.[N].auto_scaling_policy.rules.[N].adjustment_type
    optional    string    body    Auto scaling rule adjustment type.
    
     Enums:
     - scale_out: cluster scale-out
     - scale_in: cluster scale-in
  --task_node_groups.[N].auto_scaling_policy.rules.[N].cool_down_minutes
    optional    integer    body    Cluster cooling time after an auto scaling rule is triggered, when no auto scaling operation is performed. The unit is minute.
    
     Value range: 0 to 10,080. One week is equal to 10,080 minutes.
  --task_node_groups.[N].auto_scaling_policy.rules.[N].description
    optional    string    body    Description about an auto scaling rule.
    
     It contains a maximum of 1,024 characters.
  --task_node_groups.[N].auto_scaling_policy.rules.[N].name
    optional    string    body    Name of an auto scaling rule.
    
     It contains only 1 to 64 letters, digits, hyphens (-), and underscores (_).
    
     Rule names must be unique in a node group.
  --task_node_groups.[N].auto_scaling_policy.rules.[N].scaling_adjustment
    optional    integer    body    Number of nodes that can be adjusted once.
    
     Value range: 1 to 100
  --task_node_groups.[N].auto_scaling_policy.rules.[N].trigger.comparison_operator
    optional    string    body    Metric judgment logic operator. The options are as follows:
    
    - LT: less than
    - GT: greater than
    - LTOE: less than or equal to
    - GTOE: greater than or equal to
  --task_node_groups.[N].auto_scaling_policy.rules.[N].trigger.evaluation_periods
    optional    integer    body    Number of consecutive five-minute periods, during which a metric threshold is reached.
    
    Value range: 1 to 288
  --task_node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_name
    optional    string    body    Metric name.
    
    This trigger condition makes a judgment according to the value of the metric.
    
     The value contains a maximum of 64 characters.
  --task_node_groups.[N].auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    Metric threshold.
    
    The value must be an integer or a number with two decimal places.
  --task_node_groups.[N].data_volume_count
    optional    integer    body    Number of data disks on a task node. The value ranges from 0 to 20.
  --task_node_groups.[N].data_volume_size
    optional    integer    body    Data disk storage space of a task node.
    
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
  --task_node_groups.[N].data_volume_type
    optional    string    body    Data disk storage type of the task node. Currently, SATA, SAS, and SSD are supported.
     - SATA: Common I/O
     - SAS: High I/O
     - SSD: Ultra-high I/O
     - GPSSD: General-purpose SSD
  --task_node_groups.[N].node_num
    optional    integer    body    Number of task nodes. The value ranges from 0 to 500 and the total number of core and task nodes cannot exceed 500.
  --task_node_groups.[N].node_size
    optional    string    body    Instance specifications of the task node, for example, c3.4xlarge.2.linux.bigdata. For details about instance specifications, see [ECS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9006.html) and [BMS Specifications Used by MRS](https://support.huaweicloud.com/en-us/api-mrs/mrs_01_9001.html).          You are advised to obtain the specifications supported by the specific version in the corresponding region from the cluster creation page of the MRS console.
  --volume_size
    optional    integer    body    Data disk storage space of the master and core nodes. To increase data storage capacity, you can add disks when creating a cluster. Select a proper disk storage space based on the following application scenarios:
     - Separation of data storage and computing: Data is stored in the OBS system. Costs of clusters are relatively low but computing performance is poor. The clusters can be deleted at any time. It is recommended when data computing is infrequently performed.
     - Integration of data storage and computing: Data is stored in the HDFS system. Costs of clusters are relatively high but computing performance is good. The clusters cannot be deleted in a short term. It is recommended when data computing is frequently performed.
    
     Value range: 100 GB to 32,000 GB. When assigning a value to this parameter, you only need to pass a number, without the unit.
     This parameter is not recommended. For details, see the description of the **volume_type** parameter.
  --volume_type
    optional    string    body    Disk storage type of the master and core nodes. Currently, SATA, SAS, SSD, and GPSSD are supported. Disk parameters can be represented by **volume_type** and **volume_size**, or multi-disk parameters. If the **volume_type** and **volume_size** parameters coexist with the multi-disk parameters, the system reads the **volume_type** and **volume_size** parameters first. You are advised to use the multi-disk parameters.
     - SATA: Common I/O
     - SAS: High I/O
     - SSD: Ultra-high I/O
     - GPSSD: General-purpose SSD
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS CreateCluster/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS CreateCluster/v1 --skeleton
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS CreateCluster/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    boolean    Operation result.
    - true: The operation is successful. 
    - false: The operation fails.
  msg
    string    System message, which can be empty.
  cluster_id
    string    Cluster ID, which is returned by the system after the cluster is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": "da1592c2-bb7e-468d-9ac9-83246e95447a",
  "msg": "",
  "result": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
