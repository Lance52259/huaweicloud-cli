# CreateTrainingJob

This API is used to create a training job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/training-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --kind
    required    string    body    **Definition**: Type of a training job.
    **Constraints**: N/A
    **Range**
    - **job**: common job
    - **federated_pool_job**: resource pool federated job
    - **edge_job**: edge job
    - **hetero_job**: heterogeneous job
    - **mrs_job**: MRS job
    - **autosearch_job**: auto search job
    - **diag_job**: diagnosis job
    - **visualization_job**: visualization job
    
    **Default Value**: **job**
  --metadata.name
    required    string    body    Name of a training job. The value must contain 1 to 64 characters consisting of only digits, letters, underscores (_), and hyphens (-).
  --algorithm.autosearch_config_path
    optional    string    body    **Definition**: YAML configuration path of an auto search job. An OBS URL is required.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.autosearch_framework_path
    optional    string    body    **Definition**: Framework code directory of an auto search job. An OBS URL is required.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.boot_file
    optional    string    body    **Definition**: Boot file of a training job, which must be stored in the code directory, for example, **/usr/app/boot.py**.
    **Constraints**: This parameter must be used with **code_dir**. Leave this parameter blank if **id**, or **subscription_id** and **item_version_id** are specified.
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.code_dir
    optional    string    body    **Definition**: Code directory of a training job, for example, **/usr/app/**.
    **Constraints**: This parameter must be used with **boot_file**. Leave this parameter blank if **id**, or **subscription_id** and **item_version_id** are specified.
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.command
    optional    string    body    **Definition**: Command for starting the custom image container of a training job.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.engine.engine_id
    optional    string    body    Engine ID selected for a training job. The value can be **engine_id**, **engine_name + engine_version**, or **image_url**.
  --algorithm.engine.engine_name
    optional    string    body    Name of the engine selected for a training job. If **engine_id** has been set, you do not need to set this parameter.
  --algorithm.engine.engine_version
    optional    string    body    Version of the engine selected for a training job. If **engine_id** has been set, you do not need to set this parameter.
  --algorithm.engine.image_repo_id
    optional    string    body    **Description**: SWR enterprise repository instance ID. This parameter must be specified when using an enterprise repository image.
    **Range**: N/A.
  --algorithm.engine.image_url
    optional    string    body    Custom image URL selected for a training job. The URL is obtained from SWR.
  --algorithm.engine.install_sys_packages
    optional    boolean    body    Indicates whether to install the specified moxing version of the training platform. This parameter is supported only when engine_name, engine_version, and image_url are specified.
  --algorithm.environments.{*}
    optional    string    body    **Definition**: Environment variables of a training job. Format: "key":"value"
    **Constraints**: The key can contain a maximum of 8,192 characters, and the value can contain a maximum of 4,096 characters. A maximum of 100 key-value pairs are allowed. The variable name can contain only letters, digits, and underscores (_), and must start with a letter or underscore (_).
    Note: Variables cannot contain $.
  --algorithm.id
    optional    string    body    **Definition**: Algorithm ID in algorithm management.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.inputs.[N].access_method
    optional    string    body    **Definition**: Access method of the input data channel path (**local_dir**).
    **Constraints**: N/A
    **Range**:
    - **parameter**: hyperparameters
    - **env**: environment variables
    
    **Default Value**: **parameter**
  --algorithm.inputs.[N].description
    optional    string    body    Description of the data input channel.
  --algorithm.inputs.[N].local_dir
    optional    string    body    Local directory of the container to which the data input channel is mapped Example:/home/ma-user/modelarts/inputs/data_url_0.
  --algorithm.inputs.[N].name
    optional    string    body    Name of the data input channel.
  --algorithm.inputs.[N].remote.dataset.dataset_proportion
    optional    integer    body    **Definition**: Dataset proportion of the fine-tuning training job, indicating the ratio of the dataset used for training.
  --algorithm.inputs.[N].remote.dataset.id
    optional    string    body    Dataset ID of a training job.
  --algorithm.inputs.[N].remote.dataset.name
    optional    string    body    **Definition**: Dataset name of a training job.
  --algorithm.inputs.[N].remote.dataset.obs_url
    optional    string    body    OBS URL of the dataset for a training job. It is automatically parsed by ModelArts based on the dataset ID and dataset version ID. For example, **/usr/data/**.
  --algorithm.inputs.[N].remote.dataset.service_type
    optional    string    body    **Definition**: Dataset service type.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **V3** indicates that a dataset provided by the asset service is used. Other values indicate that an old-version dataset is used.
  --algorithm.inputs.[N].remote.dataset.version_id
    optional    string    body    Dataset version ID of a training job.
  --algorithm.inputs.[N].remote.obs.obs_url
    optional    string    body    OBS URL of the dataset required by a training job. For example, **/usr/data/**.
  --algorithm.inputs.[N].remote_constraint.[N].attributes
    optional    string    body    Attributes if a dataset is used as the data input. Options:
      - **data_format**: Data format
      - **data_segmentation**: Data segmentation
      - **dataset_type**: Labeling type
  --algorithm.inputs.[N].remote_constraint.[N].data_type
    optional    string    body    Data input type, including the data storage location and dataset.
  --algorithm.item_version_id
    optional    string    body    **Definition**: Version of a subscription algorithm.
    **Constraints**: This parameter must be used with **subscription_id**.
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.local_code_dir
    optional    string    body    **Definition**: Local directory of the training container to which the algorithm code directory is downloaded.
    **Constraints**
    - The directory must be under **/home**.
    - In v1 compatibility mode, the current field does not take effect.
    - When **code_dir** is prefixed with **file://**, the current field does not take effect.
    - The directory cannot be set to **/home/ma-user/modelarts**, **/home/ma-user/modelarts-dev**, **/home/ma-user/infer**, or their subdirectories, and cannot be set to **/home/ma-user**.
    
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.name
    optional    string    body    **Definition**: Algorithm name. Leave it blank.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.outputs.[N].access_method
    optional    string    body    **Definition**: Access method of the output data channel path (**local_dir**).
    **Constraints**: N/A
    **Range**:
    - **parameter**: hyperparameters
    - **env**: environment variables
    
    **Default Value**: **parameter**
  --algorithm.outputs.[N].description
    optional    string    body    Description of the data output channel.
  --algorithm.outputs.[N].local_dir
    optional    string    body    Local directory of the container to which the data output channel is mapped.
  --algorithm.outputs.[N].name
    optional    string    body    Name of the data output channel.
  --algorithm.outputs.[N].remote.obs.obs_url
    optional    string    body    OBS URL to which data is exported.
  --algorithm.parameters.[N].constraint.editable
    optional    boolean    body    Whether the parameter is editable.
  --algorithm.parameters.[N].constraint.required
    optional    boolean    body    Whether the parameter is mandatory.
  --algorithm.parameters.[N].constraint.sensitive
    optional    boolean    body    Whether the parameter is sensitive. This function is not implemented currently.
  --algorithm.parameters.[N].constraint.type
    optional    string    body    Parameter type.
  --algorithm.parameters.[N].constraint.valid_range.[N]
    optional    array<string>    body    Valid range.
  --algorithm.parameters.[N].constraint.valid_type
    optional    string    body    Valid type.
  --algorithm.parameters.[N].description
    optional    string    body    Parameter description.
  --algorithm.parameters.[N].i18n_description.description
    optional    string    body    Description.
  --algorithm.parameters.[N].i18n_description.language
    optional    string    body    Internationalization language.
  --algorithm.parameters.[N].name
    optional    string    body    Parameter name.
  --algorithm.parameters.[N].value
    optional    string    body    Parameter value.
  --algorithm.policies.auto_search.algo_configs.[N].name
    optional    string    body    Name of the search algorithm.
  --algorithm.policies.auto_search.algo_configs.[N].params.[N].key
    optional    string    body    Parameter key.
  --algorithm.policies.auto_search.algo_configs.[N].params.[N].type
    optional    string    body    Parameter type.
  --algorithm.policies.auto_search.algo_configs.[N].params.[N].value
    optional    string    body    Parameter value.
  --algorithm.policies.auto_search.reward_attrs.[N].mode
    optional    string    body    Search mode. - If **max** is specified, the larger the metric value, the better. - If **min** is specified, the smaller the metric value, the better.
  --algorithm.policies.auto_search.reward_attrs.[N].name
    optional    string    body    Metric name.
  --algorithm.policies.auto_search.reward_attrs.[N].regex
    optional    string    body    Regular expression of a metric.
  --algorithm.policies.auto_search.search_params.[N].discrete_points_num
    optional    string    body    Number of discrete points of a hyperparameter with continuous values.
  --algorithm.policies.auto_search.search_params.[N].discrete_values.[N]
    optional    array<string>    body    Discrete hyperparameter values.
  --algorithm.policies.auto_search.search_params.[N].lower_bound
    optional    string    body    Lower bound of the hyperparameter.
  --algorithm.policies.auto_search.search_params.[N].name
    optional    string    body    Hyperparameter name.
  --algorithm.policies.auto_search.search_params.[N].param_type
    optional    string    body    Parameter type.  - **continuous**: The hyperparameter is of the continuous type. When an algorithm is used in a training job, continuous hyperparameters are displayed as text boxes on the console.  - **discrete**: The hyperparameter is of the discrete type. When an algorithm is used in a training job, discrete hyperparameters are displayed as drop-down lists on the console.
  --algorithm.policies.auto_search.search_params.[N].upper_bound
    optional    string    body    Upper bound of the hyperparameter.
  --algorithm.policies.auto_search.skip_search_params
    optional    string    body    Hyperparameter parameters that need to be skipped.
  --algorithm.subscription_id
    optional    string    body    **Definition**: Subscription ID of a subscription algorithm.
    **Constraints**: This parameter must be used with **item_version_id**.
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.summary.data_sources.[N].job.job_id
    optional    string    body    **Definition**: ID of a training job.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.summary.data_sources.[N].nfs.nfs_path
    optional    string    body    **Definition**: URL of the SFS Turbo file system, for example, **140f956f-c31-*****.150f886f-c37-*****.sfsturbo.internal:/**.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --algorithm.summary.log_dir.pfs.pfs_path
    optional    string    body    **Definition**: URL of the OBS parallel file system.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --algorithm.summary.log_type
    optional    string    body    **Definition**: Visualization log type of a training job. After this parameter is configured, the training job can be used as the data source of a visualization job.
    **Constraints**: N/A.
    **Range**:
    - **tensorboard**: Logs of the TensorBoard visualization tool type.
    - **mindstudio-insight**: Logs of the MindStudio Insight visualization tool type.
    
    **Default Value**: N/A.
  --algorithm.working_dir
    optional    string    body    **Definition**: Work directory where an algorithm is executed.
    **Constraints**: In v1 compatibility mode, the current field does not take effect.
    **Range**: N/A
    **Default Value**: N/A
  --endpoints.ssh.key_pair_names.[N]
    optional    array<string>    body    Specifies the SSH key pair name, which can be created and viewed on the “ Key Pair page of the ECS console.
  --ftjob_config.checkpoint_config.checkpoint_id
    optional    string    body    Breakpoint ID
  --ftjob_config.checkpoint_config.restore_training
    optional    integer    body    Whether the task is a resumable training task.
    **0**: non-resumable training, **1**: resumable training
  --ftjob_config.checkpoint_config.save_checkpoints_max
    optional    integer    body    Number of steps saved for the resumable training task.
    **0**: disabled, **-1**: automatically unlimited
  --ftjob_config.checkpoint_config.skipped_steps
    optional    integer    body    Number of steps to be skipped. **0** indicates that no step is skipped.
  --ftjob_config.checkpoint_id
    optional    string    body    Breakpoint ID
  --ftjob_config.ft_job_uuid
    optional    string    body    Model ID
  --ftjob_config.ft_train_type
    optional    string    body    Model training type
  --ftjob_config.model_type
    optional    string    body    Model type
  --ftjob_config.task_env.envs.[N].des
    optional    string    body    Description
  --ftjob_config.task_env.envs.[N].displayable
    optional    boolean    body    Whether the environment variable is displayed
  --ftjob_config.task_env.envs.[N].env_name
    optional    string    body    Environment variable name
  --ftjob_config.task_env.envs.[N].env_type
    optional    string    body    Environment variable type
  --ftjob_config.task_env.envs.[N].label
    optional    string    body    Label
  --ftjob_config.task_env.envs.[N].modifiable
    optional    boolean    body    Whether the environment variable can be modified
  --ftjob_config.task_env.envs.[N].used_steps.[N]
    optional    array<string>    body    Environment variable usage phase
  --ftjob_config.task_env.envs.[N].value
    optional    string    body    Environment variable value
  --ftjob_config.train_output_path
    optional    string    body    Output path of a training job
  --ftjob_config.train_process
    optional    number    body    Output path of job training
  --metadata.annotations.{*}
    optional    string    body    **Definition**: Advanced functions of a training job. Options:
      - **"job_template"**: **"Template RL"** (heterogeneous job)
      - **"fault-tolerance/job-retry-num"**: **"3"** (number of automatic restarts upon faults)
      - **"fault-tolerance/job-unconditional-retry"**: **"true"** (unconditional restart)
      - **"fault-tolerance/hang-retry"**: **"true"** (restart upon suspension)
      - **"jupyter-lab/enable"**: **"true"** (JupyterLab training application)
      - **"tensorboard/enable"**: **"true"** (TensorBoard training application)
      - **"mindstudio-insight/enable"**: **"true"** (MindStudio Insight training application)
      - **"fault-tolerance/hccl_op_retry"**: **"true"** (operator re-execution)
      - **"performance_diagnosis_enabled"**: **"true"** (performance diagnosis)
      - **"record/code-dir"**: **"OBS directory"** (code backup)
      - **"fault-tolerance/pod-retry-num"**: **"3"** (number of automatic restarts for pod-level faults)
    **Constraints**: N/A
  --metadata.description
    optional    string    body    Training job description. The value must contain 0 to 256 characters. The default value is **NULL**.
  --metadata.training_experiment_reference.description
    optional    string    body    **Parameter Explanation**: Descriptive information.
    **Constraints and Limitations**: Maximum length of 256 characters; special characters are not supported.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --metadata.training_experiment_reference.id
    optional    string    body    **Parameter Explanation**: Experiment ID. When filling in the Experiment ID, this training job will be included in the existing experiment group. Please ensure that the Experiment ID you enter actually exists before proceeding.
    **Value Range**: N/A.
  --metadata.training_experiment_reference.name
    optional    string    body    **Parameter Explanation**: Experiment name. When only the experiment name is filled in, an experiment group will be created, and this training job will be included in that group.
    **Constraints and Limitations**: Maximum length of 64 characters. Special characters are not supported.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --metadata.workspace_id
    optional    string    body    Workspace where a job is located. The default value is **0**.
  --spec.asset_id
    optional    string    body    **Definition**: Model ID of the fine-tuning training job.
  --spec.asset_model.code
    optional    string    body    **Definition**: Model name.
    **Range**: N/A
  --spec.asset_model.desc
    optional    string    body    **Definition**: Model description.
    **Range**: N/A
  --spec.asset_model.model_desc
    optional    string    body    **Parameter Explanation**: Description of the model asset. **Value Range**: N/A.
  --spec.asset_model.name
    optional    string    body    **Definition**: Model name.
    **Range**: N/A
  --spec.asset_model.parent_asset_id
    optional    string    body    **Parameter Explanation**: Parent asset ID (optional), passed when selecting an existing model. **Value Range**: N/A.
  --spec.asset_model.series
    optional    string    body    **Definition**: Model brand.
    **Range**: N/A
  --spec.asset_model.type
    optional    string    body    **Definition**: Model type.
    **Range**: N/A
  --spec.asset_model.version
    optional    string    body    **Definition**: Model version.
    **Range**: N/A
  --spec.auto_stop.duration
    optional    integer    body    Running duration. The minimum value is **1**.
  --spec.auto_stop.time_unit
    optional    string    body    Time unit. The options are as follows:
    - **HOURS**
  --spec.custom_metrics.[N].exec.command.[N]
    optional    array<string>    body    **Definition**: Metrics are collected in CLI mode.
    **Range**: N/A.
  --spec.custom_metrics.[N].http_get.path
    optional    string    body    **Definition**: URL for obtaining metrics over HTTP. Both the URL and the port below must either be configured together or remain empty.
    **Range**: N/A
  --spec.custom_metrics.[N].http_get.port
    optional    integer    body    **Definition**: Port for obtaining metrics over HTTP. This parameter and the URL above must be set or left blank at the same time.
    **Range**: N/A
  --spec.log_export_config.rotation_enabled
    optional    boolean    body    **Definition**: Specifies whether to enable the download of logs by time segment.
    **Constraints**: N/A.
    **Range**:
    - **true**: Enable the download of logs by time segment.
    - **false**: Disable the download of logs by time segment.
    **Default Value**: **false**.
  --spec.log_export_config.version
    optional    string    body    **Definition**: Log version.
    **Constraints**:
    - The log version can be **v0** or **v1**. The default value is **v0**.
    **Range**: **v0** or **v1**
    **Default Value**: **v0**.
  --spec.log_export_path.host_path
    optional    string    body    Path of the host where training job logs are stored, for example, **/example/path**.
  --spec.log_export_path.obs_url
    optional    string    body    OBS path for storing training job logs, for example, **obs://example/path**.
  --spec.notification.events.[N]
    optional    array<string>    body    **Definition**: Training event that triggers a notification.
    **Constraints**: The options are as follows:
    - **JobStarted**: The job is started.
    - **JobCompleted**: The job is completed.
    - **JobFailed**: The job is failed.
    - **JobTerminated**: The job is terminated.
    - **JobRestarted**: The job is restarted.
    - **JobHanged**: The job is suspended.
    - **JobPreempted**: The job is preempted.
  --spec.notification.topic_urn
    optional    string    body    **Definition**: URN of the selected topic in SMN.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.output_model.obs.local_path
    optional    string    body    **Definition**: Path of the host where custom training jobs are stored, for example, **/example/path**.
    **Range**: N/A
  --spec.output_model.obs.obs_path
    optional    string    body    **Definition**: OBS path for storing custom training jobs, for example, **obs://example/path**.
    **Range**: N/A
  --spec.reserved_time.duration
    optional    integer    body    **Parameter Description**: Retention duration.
    **Constraints**: None.
    **Value Range**: The minimum value is 1.
    **Default Value**: None.
  --spec.reserved_time.time_unit
    optional    string    body    **Parameter Description**: Time unit.
    **Constraints**: None.
    **Value Range**:
      - HOURS: hour
    
    **Default Value**: None.
  --spec.resource.flavor_id
    optional    string    body    **Definition**: ID of the resource flavor of a training job.
    **Constraints**: N/A
    **Range**: The **flavor_id** parameter cannot be specified for a dedicated resource pool of CPU specifications. The options for dedicated resource pools with GPU/Ascend specifications are as follows:
    - **modelarts.pool.visual.xlarge** (1 PU)
    - **modelarts.pool.visual.2xlarge** (2 PUs)
    - **modelarts.pool.visual.4xlarge** (4 PUs)
    - **modelarts.pool.visual.8xlarge** (8 PUs)
    - **modelarts.pool.visual.16xlarge** (16 cards, only for the Snt9b23 supernode resource pool)
    
    **Default Value**: N/A
  --spec.resource.main_container_customized_flavor.accelerator_num
    optional    number    body    **Definition**: Number of accelerator cards.
    **Range**: greater than or equal to 0
  --spec.resource.main_container_customized_flavor.cpu_core_num
    optional    number    body    **Definition**: Number of CPU cores.
    **Range**: greater than 0
  --spec.resource.main_container_customized_flavor.mem_size
    optional    number    body    **Definition**: Memory size.
    **Range**: greater than 0
  --spec.resource.node_count
    optional    integer    body    **Definition**: Number of nodes used to create a training job in a resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: single node
  --spec.resource.pool_group_id
    optional    string    body    **Definition**: Resource pool federation ID.
    **Constraints**: This parameter is mandatory when **kind** is set to **federated_pool_job**.
    **Range**: N/A
    **Default Value**: N/A
  --spec.resource.pool_id
    optional    string    body    **Definition**: Dedicated resource pool ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.retention.policy
    optional    string    body    **Parameter Description**: Job-level automatic aging policy for database records.
    **Constraints**:
      - This parameter takes effect only when the platform enables the job aging capability and the job type is a custom training job (`kind=job`).
      - This parameter works together with the user-level "automatic job aging" switch:
        - If the user-level switch is **enabled**, all jobs of the user participate in aging (`policy=disabled` cannot exempt an individual job).
        - If the user-level switch is **disabled**, only jobs with `policy=enabled` participate in aging. Jobs for which this parameter is not set or is set to `disabled` do not participate in aging.
    **Value Range**:
      - enabled: Enables aging for this job.
      - disabled: Disables aging for this job. This value takes effect only when the user-level switch is disabled.
    **Default Value**: If this parameter is not specified, no separate configuration is applied and the user-level switch policy is followed.
  --spec.schedule_policy.preemptible
    optional    boolean    body    **Definition**: Whether the resource can be preempted.
    **Constraints**: N/A
    **Range**:
    - **true**: The resource can be preempted.
    - **false**: The resource cannot be preempted.
    
    **Default Value**: N/A
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchExpressions.[N].key
    optional    string    body    **Definition**: Label key to which the selector is applied.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchExpressions.[N].operator
    optional    string    body    **Definition**: Relationship between the key and a group of values.
    **Constraints**: The valid operators are In, NotIn, Exists, DoesNotExist, Gt, and Lt.
    **Range**:
    - **In**: The value of the key must be in the provided list of values. For example, if the key is **color** and the value list is ["red", "blue"], then **color In ["red", "blue"]** means the color must be red or blue.
    - **NotIn**: The value of the key must not be in the provided list of values. For example, **color NotIn ["red", "blue"]** means the color cannot be red or blue.
    - **Exists**: The key must exist, but there is no requirement on the value. For example, **color Exists** means that the color key must exist regardless of the value.
    - **DoesNotExist**: The key cannot exist. For example, **color DoesNotExist** means that the color key cannot exist.
    - **Gt**: The value of the key must be greater than the given value. For example, if the key is **age**, **age Gt 18** indicates that the value of age must be greater than 18.
    - **Lt**: The value of the key must be less than the specified value. For example, **age Lt 18** means the value of **age** must be less than 18.
    **Default Value**: N/A.
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchExpressions.[N].values.[N]
    optional    array<string>    body    **Definition**: An array of string values.
    **Constraints**: If the operator is **In** or **NotIn**, the value array cannot be empty. If the operator is **Exists** or **DoesNotExist**, the value array cannot be empty. If the operator is **Gt** or **Lt**, the value array must contain one element, which will be interpreted as an integer.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchFields.[N].key
    optional    string    body    **Definition**: Label key to which the selector is applied.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchFields.[N].operator
    optional    string    body    **Definition**: Relationship between the key and a group of values.
    **Constraints**: The valid operators are In, NotIn, Exists, DoesNotExist, Gt, and Lt.
    **Range**:
    - **In**: The value of the key must be in the provided list of values. For example, if the key is **color** and the value list is ["red", "blue"], then **color In ["red", "blue"]** means the color must be red or blue.
    - **NotIn**: The value of the key must not be in the provided list of values. For example, **color NotIn ["red", "blue"]** means the color cannot be red or blue.
    - **Exists**: The key must exist, but there is no requirement on the value. For example, **color Exists** means that the color key must exist regardless of the value.
    - **DoesNotExist**: The key cannot exist. For example, **color DoesNotExist** means that the color key cannot exist.
    - **Gt**: The value of the key must be greater than the given value. For example, if the key is **age**, **age Gt 18** indicates that the value of age must be greater than 18.
    - **Lt**: The value of the key must be less than the specified value. For example, **age Lt 18** means the value of **age** must be less than 18.
    **Default Value**: N/A.
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].preference.matchFields.[N].values.[N]
    optional    array<string>    body    **Definition**: An array of string values.
    **Constraints**: If the operator is **In** or **NotIn**, the value array cannot be empty. If the operator is **Exists** or **DoesNotExist**, the value array cannot be empty. If the operator is **Gt** or **Lt**, the value array must contain one element, which will be interpreted as an integer.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.schedule_policy.preferred_affinity.node_affinity.[N].weight
    optional    integer    body    **Definition**: Weight associated with the matched nodeSelectorTerm.
    **Constraints**: N/A.
    **Range**: 1 to 100.
    **Default Value**: N/A.
  --spec.schedule_policy.priority
    optional    integer    body    **Definition**: Priority of a training job.
    **Constraints**:
    - The priority can be set for a training job only when a dedicated resource pool is used.
    - The value ranges from **1** to **3**. The default priority is **1**, and the highest priority is **3**.
    By default, the job priority can be set to **1** or **2**. After the permission to set the highest job priority is configured, the priority can be set to **1** to **3**.
    
    **Range**: **0** to **3**
    **Default Value**: N/A
  --spec.schedule_policy.required_affinity.affinity_group_level
    optional    string    body    **Definition**: Network topology constraints of an affinity group.
    **Constraints**: This parameter is valid only when **affinity_type** is set to **networkTopology**. The system schedules the affinity group consisting of **affinity_group_size** tasks to a node group whose level is not higher than **affinity_group_level**.
    When a user delivers a training job to the supernode resource pool, if the network topology constraints of the affinity group are not set, the system sets the value to **hyperinstanceGroup** by default.
    **Range**
    - **hyperinstance**: supernode
    - **slice**: cabinet
    
    **Default Value**: **hyperinstanceGroup**
  --spec.schedule_policy.required_affinity.affinity_group_size
    optional    integer    body    **Definition**: Affinity group size.
    **Constraints**: This parameter is mandatory when **affinity_type** is set to **hyperinstance** or **networkTopology**. The system schedules **affinity_group_size** tasks to a supernode to form an affinity group. The value of **affinity_group_size** cannot exceed the step of the supernode.
    When a user delivers a training job to the supernode resource pool, if the affinity group size is not set, the system sets the value to **1** by default.
    **Range**: N/A
    **Default Value**: **1**
  --spec.schedule_policy.required_affinity.affinity_type
    optional    string    body    **Definition**: Affinity scheduling policy.
    **Constraints**: N/A
    **Range**:
    - **cabinet**: strong cabinet scheduling
    - **hyperinstance**: supernode affinity scheduling
    - **networkTopology**: network topology affinity scheduling
    
    **Default Value**: N/A
  --spec.schedule_policy.required_affinity.job_level
    optional    string    body    **Definition**: Overall network topology constraints of a job.
    **Constraints**: This parameter is valid only when **affinity_type** is set to **networkTopology**. The system schedules all tasks of a job to a node group whose level is no higher than **job_level**.
    When a user delivers a training job to the supernode resource pool, if the overall network topology constraints of the job are not set, the system sets the value to **cluster** by default.
    **Range**
    - **cluster**: resource pool
    - **hyperinstanceGroup**: supernode
    
    **Default Value**: **cluster**
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchExpressions.[N].key
    optional    string    body    **Definition**: Label key to which the selector is applied.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchExpressions.[N].operator
    optional    string    body    **Definition**: Relationship between the key and a group of values.
    **Constraints**: The valid operators are In, NotIn, Exists, DoesNotExist, Gt, and Lt.
    **Range**:
    - **In**: The value of the key must be in the provided list of values. For example, if the key is **color** and the value list is ["red", "blue"], then **color In ["red", "blue"]** means the color must be red or blue.
    - **NotIn**: The value of the key must not be in the provided list of values. For example, **color NotIn ["red", "blue"]** means the color cannot be red or blue.
    - **Exists**: The key must exist, but there is no requirement on the value. For example, **color Exists** means that the color key must exist regardless of the value.
    - **DoesNotExist**: The key cannot exist. For example, **color DoesNotExist** means that the color key cannot exist.
    - **Gt**: The value of the key must be greater than the given value. For example, if the key is **age**, **age Gt 18** indicates that the value of age must be greater than 18.
    - **Lt**: The value of the key must be less than the specified value. For example, **age Lt 18** means the value of **age** must be less than 18.
    **Default Value**: N/A.
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    optional    array<string>    body    **Definition**: An array of string values.
    **Constraints**: If the operator is **In** or **NotIn**, the value array cannot be empty. If the operator is **Exists** or **DoesNotExist**, the value array cannot be empty. If the operator is **Gt** or **Lt**, the value array must contain one element, which will be interpreted as an integer.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchFields.[N].key
    optional    string    body    **Definition**: Label key to which the selector is applied.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchFields.[N].operator
    optional    string    body    **Definition**: Relationship between the key and a group of values.
    **Constraints**: The valid operators are In, NotIn, Exists, DoesNotExist, Gt, and Lt.
    **Range**:
    - **In**: The value of the key must be in the provided list of values. For example, if the key is **color** and the value list is ["red", "blue"], then **color In ["red", "blue"]** means the color must be red or blue.
    - **NotIn**: The value of the key must not be in the provided list of values. For example, **color NotIn ["red", "blue"]** means the color cannot be red or blue.
    - **Exists**: The key must exist, but there is no requirement on the value. For example, **color Exists** means that the color key must exist regardless of the value.
    - **DoesNotExist**: The key cannot exist. For example, **color DoesNotExist** means that the color key cannot exist.
    - **Gt**: The value of the key must be greater than the given value. For example, if the key is **age**, **age Gt 18** indicates that the value of age must be greater than 18.
    - **Lt**: The value of the key must be less than the specified value. For example, **age Lt 18** means the value of **age** must be less than 18.
    **Default Value**: N/A.
  --spec.schedule_policy.required_affinity.node_affinity.nodeSelectorTerms.[N].matchFields.[N].values.[N]
    optional    array<string>    body    **Definition**: An array of string values.
    **Constraints**: If the operator is **In** or **NotIn**, the value array cannot be empty. If the operator is **Exists** or **DoesNotExist**, the value array cannot be empty. If the operator is **Gt** or **Lt**, the value array must contain one element, which will be interpreted as an integer.
    **Range**: N/A.
    **Default Value**: N/A.
  --spec.volumes.[N].nfs.local_path
    optional    string    body    Path for attaching volumes to the training container, for example, **/example/path**.
  --spec.volumes.[N].nfs.nfs_server_path
    optional    string    body    NFS server path, for example, **10.10.10.10:/example/path**.
  --spec.volumes.[N].nfs.read_only
    optional    boolean    body    Whether the disks attached to the container in NFS mode are read-only.
  --spec.volumes.[N].obs.local_path
    optional    string    body    **Definition**: Path for attaching volumes to the training container, for example, **/example/path**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.volumes.[N].obs.obs_path
    optional    string    body    **Definition**: OBS path to be mounted. For example, **/test-bucket/path**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.volumes.[N].pfs.local_path
    optional    string    body    Path to which the training container is mounted, for example:'/example/path'.
  --spec.volumes.[N].pfs.pfs_path
    optional    string    body    Specifies the address of obsfs. Example:'/test-bucket/path'.
  --tasks.[N].algorithm.boot_file
    optional    string    body    **Definition**: Code boot file of the algorithm, which must be stored in the code directory, for example, **/usr/app/boot.py**.
    **Constraints**: This parameter must be used with **code_dir**.
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.code_dir
    optional    string    body    **Definition**: Algorithm code directory, for example, **/usr/app/**.
    **Constraints**: This parameter must be used with **boot_file**.
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.engine.engine_id
    optional    string    body    **Definition**: ID of the engine flavor of a heterogeneous job, for example, **caffe-1.0.0-python2.7**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.engine.engine_name
    optional    string    body    **Definition**: Name of the engine flavor of a heterogeneous job, for example, **Caffe**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.engine.engine_version
    optional    string    body    **Definition**: Version of the engine flavor of a heterogeneous job.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.engine.image_url
    optional    string    body    **Definition**: Custom image URL selected for an algorithm.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.engine.run_user
    optional    string    body    **Definition**: Container image startup user. The default value is 1000. This parameter can be configured only when a custom image is used.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.environments.{*}
    optional    string    body    **Definition**: Environment variables of a training job.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.inputs.[N].description
    optional    string    body    **Definition**: Description of the data input channel.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.inputs.[N].local_dir
    optional    string    body    **Definition**: Local path of the container to which the data input channels are mapped.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.inputs.[N].name
    optional    string    body    **Definition**: Name of the data input channel.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.inputs.[N].remote.dataset.dataset_proportion
    optional    integer    body    **Definition**: Dataset proportion of the fine-tuning training job, indicating the ratio of the dataset used for training.
  --tasks.[N].algorithm.inputs.[N].remote.dataset.id
    optional    string    body    Dataset ID of a training job.
  --tasks.[N].algorithm.inputs.[N].remote.dataset.name
    optional    string    body    **Definition**: Dataset name of a training job.
  --tasks.[N].algorithm.inputs.[N].remote.dataset.obs_url
    optional    string    body    OBS URL of the dataset for a training job. It is automatically parsed by ModelArts based on the dataset ID and dataset version ID. For example, **/usr/data/**.
  --tasks.[N].algorithm.inputs.[N].remote.dataset.service_type
    optional    string    body    **Definition**: Dataset service type.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **V3** indicates that a dataset provided by the asset service is used. Other values indicate that an old-version dataset is used.
  --tasks.[N].algorithm.inputs.[N].remote.dataset.version_id
    optional    string    body    Dataset version ID of a training job.
  --tasks.[N].algorithm.inputs.[N].remote.obs.obs_url
    optional    string    body    OBS URL of the dataset required by a training job. For example, **/usr/data/**.
  --tasks.[N].algorithm.job_config.engine.engine_id
    optional    string    body    **Definition**: Engine ID selected for an algorithm.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.job_config.engine.engine_name
    optional    string    body    **Definition**: Engine name selected for an algorithm.
    **Constraints**: If **engine_id** is specified, leave this parameter blank.
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.job_config.engine.engine_version
    optional    string    body    **Definition**: Engine version selected for an algorithm.
    **Constraints**: If **engine_id** is specified, leave this parameter blank.
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.job_config.engine.image_url
    optional    string    body    **Definition**: Custom image URL selected for an algorithm.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.job_config.engine.run_user
    optional    string    body    **Definition**: Container image startup user. The default value is 1000. This parameter can be configured only when a custom image is used.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.job_config.inputs.[N].access_method
    optional    string    body    **Definition**: Access method of the input data channel path (**local_dir**).
    **Constraints**: N/A
    **Range**:
    - **parameter**: hyperparameters
    - **env**: environment variables
    
    **Default Value**: **parameter**
  --tasks.[N].algorithm.job_config.inputs.[N].description
    optional    string    body    Description of the data input channel.
  --tasks.[N].algorithm.job_config.inputs.[N].local_dir
    optional    string    body    Local directory of the container to which the data input channel is mapped Example:/home/ma-user/modelarts/inputs/data_url_0.
  --tasks.[N].algorithm.job_config.inputs.[N].name
    optional    string    body    Name of the data input channel.
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.dataset_proportion
    optional    integer    body    **Definition**: Dataset proportion of the fine-tuning training job, indicating the ratio of the dataset used for training.
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.id
    optional    string    body    Dataset ID of a training job.
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.name
    optional    string    body    **Definition**: Dataset name of a training job.
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.obs_url
    optional    string    body    OBS URL of the dataset for a training job. It is automatically parsed by ModelArts based on the dataset ID and dataset version ID. For example, **/usr/data/**.
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.service_type
    optional    string    body    **Definition**: Dataset service type.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **V3** indicates that a dataset provided by the asset service is used. Other values indicate that an old-version dataset is used.
  --tasks.[N].algorithm.job_config.inputs.[N].remote.dataset.version_id
    optional    string    body    Dataset version ID of a training job.
  --tasks.[N].algorithm.job_config.inputs.[N].remote.obs.obs_url
    optional    string    body    OBS URL of the dataset required by a training job. For example, **/usr/data/**.
  --tasks.[N].algorithm.job_config.inputs.[N].remote_constraint.[N].attributes
    optional    string    body    Attributes if a dataset is used as the data input. Options:
      - **data_format**: Data format
      - **data_segmentation**: Data segmentation
      - **dataset_type**: Labeling type
  --tasks.[N].algorithm.job_config.inputs.[N].remote_constraint.[N].data_type
    optional    string    body    Data input type, including the data storage location and dataset.
  --tasks.[N].algorithm.job_config.outputs.[N].access_method
    optional    string    body    **Definition**: Access method of the output data channel path (**local_dir**).
    **Constraints**: N/A
    **Range**:
    - **parameter**: hyperparameters
    - **env**: environment variables
    
    **Default Value**: **parameter**
  --tasks.[N].algorithm.job_config.outputs.[N].description
    optional    string    body    Description of the data output channel.
  --tasks.[N].algorithm.job_config.outputs.[N].local_dir
    optional    string    body    Local directory of the container to which the data output channel is mapped.
  --tasks.[N].algorithm.job_config.outputs.[N].name
    optional    string    body    Name of the data output channel.
  --tasks.[N].algorithm.job_config.outputs.[N].remote.obs.obs_url
    optional    string    body    OBS URL to which data is exported.
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.editable
    optional    boolean    body    Whether the parameter is editable.
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.required
    optional    boolean    body    Whether the parameter is mandatory.
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.sensitive
    optional    boolean    body    Whether the parameter is sensitive This function is not implemented currently.
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.type
    optional    string    body    Parameter type.
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.valid_range.[N]
    optional    array<string>    body    Valid range.
  --tasks.[N].algorithm.job_config.parameters.[N].constraint.valid_type
    optional    string    body    Valid type.
  --tasks.[N].algorithm.job_config.parameters.[N].description
    optional    string    body    Parameter description.
  --tasks.[N].algorithm.job_config.parameters.[N].i18n_description.description
    optional    string    body    Description of an international language.
  --tasks.[N].algorithm.job_config.parameters.[N].i18n_description.language
    optional    string    body    International language[. The options are as follows:
    - zh-cn (Chinese)
    - En-us] (tag:hc,hk)
  --tasks.[N].algorithm.job_config.parameters.[N].name
    optional    string    body    Parameter name.
  --tasks.[N].algorithm.job_config.parameters.[N].value
    optional    string    body    Parameter value.
  --tasks.[N].algorithm.local_code_dir
    optional    string    body    **Definition**: Local directory of the training container to which the algorithm code directory is downloaded.
    **Constraints**:
    - The directory must be under **/home**.
    - In v1 compatibility mode, the current field does not take effect.
    - When **code_dir** is prefixed with **file://**, the current field does not take effect.
    
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.outputs.[N].description
    optional    string    body    **Definition**: Description of the data output channel.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.outputs.[N].local_dir
    optional    string    body    **Definition**: Local path of the container to which the data output channels are mapped.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.outputs.[N].name
    optional    string    body    **Definition**: Name of the data output channel.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.outputs.[N].remote.obs.obs_url
    optional    string    body    **Definition**: Path of the data output to OBS.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].algorithm.working_dir
    optional    string    body    **Definition**: Work directory where an algorithm is executed.
    **Constraints**: In v1 compatibility mode, the current field does not take effect.
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].log_export_path.obs_url
    optional    string    body    **Definition**: OBS path for storing training job logs.
    **Constraints**: N/A
  --tasks.[N].role
    optional    string    body    **Definition**: Task role. This function is not supported currently.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].task_resource.flavor_id
    optional    string    body    **Definition**: ID of the resource flavor selected for a training job.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].task_resource.node_count
    optional    integer    body    **Definition**: Number of resource replicas selected for a training job.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --tasks.[N].task_resource.pool_id
    optional    string    body    **Definition**: ID of the resource pool selected for a training task.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --train_type
    optional    string    body    **Definition**: Type.
    **Constraints**: N/A
    **Range**: **SFT** (full fine-tuning), **PRETRAIN** (pre-training), **LORA** (LoRA fine-tuning), **DPO** (DPO reinforcement learning), or **RFT** (RFT reinforcement learning)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateTrainingJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateTrainingJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "algorithm": {
      "autosearch_config_path": "string",
      "autosearch_framework_path": "string",
      "boot_file": "string",
      "code_dir": "string",
      "command": "string",
      "engine": {
        "engine_id": "string",
        "engine_name": "string",
        "engine_version": "string",
        "image_repo_id": "string",
        "image_url": "string",
        "install_sys_packages": true
      },
      "environments": {
        "{*}": "value"
      },
      "id": "string",
      "inputs": [
        {
          "access_method": "string",
          "description": "string",
          "local_dir": "string",
          "name": "string",
          "remote": {
            "dataset": {
              "dataset_proportion": 0,
              "id": "string",
              "name": "string",
              "obs_url": "string",
              "service_type": "string",
              "version_id": "string"
            },
            "obs": {
              "obs_url": "string"
            }
          },
          "remote_constraint": [
            {
              "attributes": "string",
              "data_type": "string"
            }
          ]
        }
      ],
      "item_version_id": "string",
      "local_code_dir": "string",
      "name": "string",
      "outputs": [
        {
          "access_method": "string",
          "description": "string",
          "local_dir": "string",
          "name": "string",
          "remote": {
            "obs": {
              "obs_url": "string"
            }
          }
        }
      ],
      "parameters": [
        {
          "constraint": {
            "editable": true,
            "required": true,
            "sensitive": true,
            "type": "string",
            "valid_range": [
              {}
            ],
            "valid_type": "string"
          },
          "description": "string",
          "i18n_description": {
            "description": "string",
            "language": "string"
          },
          "name": "string",
          "value": "string"
        }
      ],
      "policies": {
        "auto_search": {
          "algo_configs": [
            {
              "name": "string",
              "params": [
                {
                  "key": "string",
                  "type": "string",
                  "value": "string"
                }
              ]
            }
          ],
          "reward_attrs": [
            {
              "mode": "string",
              "name": "string",
              "regex": "string"
            }
          ],
          "search_params": [
            {
              "discrete_points_num": "string",
              "discrete_values": [
                {}
              ],
              "lower_bound": "string",
              "name": "string",
              "param_type": "string",
              "upper_bound": "string"
            }
          ],
          "skip_search_params": "string"
        }
      },
      "subscription_id": "string",
      "summary": {
        "data_sources": [
          {
            "job": {
              "job_id": "string"
            },
            "nfs": {
              "nfs_path": "string"
            }
          }
        ],
        "log_dir": {
          "pfs": {
            "pfs_path": "string"
          }
        },
        "log_type": "string"
      },
      "working_dir": "string"
    },
    "endpoints": {
      "ssh": {
        "key_pair_names": [
          {}
        ]
      }
    },
    "ftjob_config": {
      "checkpoint_config": {
        "checkpoint_id": "string",
        "restore_training": 0,
        "save_checkpoints_max": 0,
        "skipped_steps": 0
      },
      "checkpoint_id": "string",
      "ft_job_uuid": "string",
      "ft_train_type": "string",
      "model_type": "string",
      "task_env": {
        "envs": [
          {
            "des": "string",
            "displayable": true,
            "env_name": "string",
            "env_type": "string",
            "label": "string",
            "modifiable": true,
            "used_steps": [
              {}
            ],
            "value": "string"
          }
        ]
      },
      "train_output_path": "string",
      "train_process": 0
    },
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "description": "string",
      "name": "string",
      "training_experiment_reference": {
        "description": "string",
        "id": "string",
        "name": "string"
      },
      "workspace_id": "string"
    },
    "spec": {
      "asset_id": "string",
      "asset_model": {
        "code": "string",
        "desc": "string",
        "model_desc": "",
        "name": "string",
        "parent_asset_id": "",
        "series": "string",
        "type": "string",
        "version": "string"
      },
      "auto_stop": {
        "duration": 0,
        "time_unit": "string"
      },
      "custom_metrics": [
        {
          "exec": {
            "command": [
              {}
            ]
          },
          "http_get": {
            "path": "/raw",
            "port": 0
          }
        }
      ],
      "log_export_config": {
        "rotation_enabled": true,
        "version": "string"
      },
      "log_export_path": {
        "host_path": "string",
        "obs_url": "string"
      },
      "notification": {
        "events": [
          {}
        ],
        "topic_urn": "string"
      },
      "output_model": {
        "obs": {
          "local_path": "string",
          "obs_path": "string"
        }
      },
      "reserved_time": {
        "duration": 0,
        "time_unit": "string"
      },
      "resource": {
        "flavor_id": "string",
        "main_container_customized_flavor": {
          "accelerator_num": 0,
          "cpu_core_num": 0,
          "mem_size": 0
        },
        "node_count": 0,
        "pool_group_id": "string",
        "pool_id": "string"
      },
      "retention": {
        "policy": "enabled"
      },
      "schedule_policy": {
        "preemptible": true,
        "preferred_affinity": {
          "node_affinity": [
            {
              "preference": {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "In",
                    "values": [
                      {}
                    ]
                  }
                ],
                "matchFields": [
                  {
                    "key": "string",
                    "operator": "In",
                    "values": [
                      {}
                    ]
                  }
                ]
              },
              "weight": 0
            }
          ]
        },
        "priority": 0,
        "required_affinity": {
          "affinity_group_level": "string",
          "affinity_group_size": 0,
          "affinity_type": "string",
          "job_level": "string",
          "node_affinity": {
            "nodeSelectorTerms": [
              {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "In",
                    "values": [
                      {}
                    ]
                  }
                ],
                "matchFields": [
                  {
                    "key": "string",
                    "operator": "In",
                    "values": [
                      {}
                    ]
                  }
                ]
              }
            ]
          }
        }
      },
      "volumes": [
        {
          "nfs": {
            "local_path": "string",
            "nfs_server_path": "string",
            "read_only": true
          },
          "obs": {
            "local_path": "string",
            "obs_path": "string"
          },
          "pfs": {
            "local_path": "string",
            "pfs_path": "string"
          }
        }
      ]
    },
    "tasks": [
      {
        "algorithm": {
          "boot_file": "string",
          "code_dir": "string",
          "engine": {
            "engine_id": "string",
            "engine_name": "string",
            "engine_version": "string",
            "image_url": "string",
            "run_user": "string"
          },
          "environments": {
            "{*}": "value"
          },
          "inputs": [
            {
              "description": "string",
              "local_dir": "string",
              "name": "string",
              "remote": {
                "dataset": {
                  "dataset_proportion": 0,
                  "id": "string",
                  "name": "string",
                  "obs_url": "string",
                  "service_type": "string",
                  "version_id": "string"
                },
                "obs": {
                  "obs_url": "string"
                }
              }
            }
          ],
          "job_config": {
            "engine": {
              "engine_id": "string",
              "engine_name": "string",
              "engine_version": "string",
              "image_url": "string",
              "run_user": "string"
            },
            "inputs": [
              {
                "access_method": "string",
                "description": "string",
                "local_dir": "string",
                "name": "string",
                "remote": {
                  "dataset": {
                    "dataset_proportion": 0,
                    "id": "string",
                    "name": "string",
                    "obs_url": "string",
                    "service_type": "string",
                    "version_id": "string"
                  },
                  "obs": {
                    "obs_url": "string"
                  }
                },
                "remote_constraint": [
                  {
                    "attributes": "string",
                    "data_type": "string"
                  }
                ]
              }
            ],
            "outputs": [
              {
                "access_method": "string",
                "description": "string",
                "local_dir": "string",
                "name": "string",
                "remote": {
                  "obs": {
                    "obs_url": "string"
                  }
                }
              }
            ],
            "parameters": [
              {
                "constraint": {
                  "editable": true,
                  "required": true,
                  "sensitive": true,
                  "type": "string",
                  "valid_range": [
                    {}
                  ],
                  "valid_type": "string"
                },
                "description": "string",
                "i18n_description": {
                  "description": "string",
                  "language": "string"
                },
                "name": "string",
                "value": "string"
              }
            ]
          },
          "local_code_dir": "string",
          "outputs": [
            {
              "description": "string",
              "local_dir": "string",
              "name": "string",
              "remote": {
                "obs": {
                  "obs_url": "string"
                }
              }
            }
          ],
          "working_dir": "string"
        },
        "log_export_path": {
          "obs_url": "string"
        },
        "role": "string",
        "task_resource": {
          "flavor_id": "string",
          "node_count": 0,
          "pool_id": "string"
        }
      }
    ],
    "train_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateTrainingJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  kind
    string    **Definition**: Type of a training job.
    **Range**
    - **job**: common job
    - **federated_pool_job**: resource pool federated job
    - **edge_job**: edge job
    - **hetero_job**: heterogeneous job
    - **mrs_job**: MRS job
    - **autosearch_job**: auto search job
    - **diag_job**: diagnosis job
    - **visualization_job**: visualization job
  metadata.id
    string    **Definition**: Training job ID, which is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  metadata.name
    string    **Definition**: Name of a training job.
    **Range**: The value must contain 1 to 64 characters consisting of only digits, letters, underscores (_), and hyphens (-).
  metadata.workspace_id
    string    **Definition**: Workspace where a specified job is located.
    **Range**: N/A
  metadata.description
    string    **Definition**: Definition of a training job.
    **Range**: N/A
  metadata.create_time
    integer    **Definition**: Time when a training job was created, in milliseconds. The value is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  metadata.user_name
    string    **Definition**: Username for creating a training job. The username is generated and returned by ModelArts after a training job is created.
    **Range**: N/A
  metadata.annotations.{*}
    string    **Definition**: Advanced functions of a training job.
  metadata.training_experiment_reference.name
    string    **Parameter Explanation**: Experiment name. 
    **Constraints and Limitations**: Maximum length of 64 characters. Special characters are not supported.
    **Value Range**: N/A.
    **Default Value**: N/A.
  metadata.training_experiment_reference.id
    string    **Parameter Explanation**: Experiment ID.
    **Value Range**: N/A.
  metadata.training_experiment_reference.serial_number
    string    **Parameter Explanation**: The sequence number of the current training job within its associated training experiment.
    **Constraints and Limitations**: N/A.
    **Value Range**: N/A.
    **Default Value**: Defaults to 0.
  status.phase
    string    Level-1 status of a training job. The options are:
    - Creating: The gateway is being created.
    - Pending: waiting
    - Running
    - Failed: The task fails to be executed.
    - Completed: completed
    - Terminating: The task is being stopped.
    - Terminated: stopped
    - Abnormal: abnormal
  status.secondary_phase
    string    The level-2 status of a training job is an internal detailed status, which may be added, modified, or deleted. Dependency is not recommended. The options are:
    - Creating: The gateway is being created.
    - Queuing: queuing
    - Running
    - Failed: The task fails to be executed.
    - Completed: completed
    - Terminating: The task is being stopped.
    - Terminated: stopped
    - CreateFailed: The creation fails.
    - TerminatedFailed: The service fails to be stopped.
    - Unknown: unknown status
    - Lost: abnormal
  status.duration
    integer    Running duration of a training job, in milliseconds
  status.node_count_metrics.[N].[N]
    array<integer>    -
  status.tasks.[N]
    array<string>    Tasks of a training job.
  status.start_time
    integer    Start time of a training job. The value is in timestamp format.
  status.task_statuses.[N].task
    string    Task of a training job.
  status.task_statuses.[N].exit_code
    integer    Exit code of a training job task.
  status.task_statuses.[N].message
    string    Error message of a training job task.
  status.running_records.[N].start_at
    integer    Unix timestamp of the start time in the current running record, in seconds.
  status.running_records.[N].end_at
    integer    Unix timestamp of the end time in the current running record, in seconds.
  status.running_records.[N].xpu_start_at
    integer    **Definition**: Unix timestamp of the accelerator card startup time in the current running record, in seconds.
    **Range**: N/A
  status.running_records.[N].start_type
    string    Startup mode of the current running record.
    - **init_or_rescheduled**: This startup is the first running after scheduling, including the first startup and the running after scheduling recovery.
    - **restarted**: This startup is not the first running after scheduling but the running after a process restart.
  status.running_records.[N].end_reason
    string    Reason why the current running record ends.
  status.running_records.[N].end_related_task
    string    ID of the task worker that causes the end of the current running record, for example, **worker-0**.
  status.running_records.[N].end_recover
    string    Fault tolerance policy used after the current running record ends. The enums are as follows:
    - **npu_proc_restart**: NPU in-place hot recovery
    - **gpu_proc_restart**: GPU in-place hot recovery
    - **proc_restart**: Process in-place recovery
    - **pod_reschedule**: Pod-level rescheduling
    - **job_reschedule**: Job-level rescheduling
    - **job_reschedule_with_taint**: Isolated job-level rescheduling
  status.running_records.[N].end_recover_before_downgrade
    string    Tolerance policy used after the current running record ends and before the fault tolerance policy is degraded. The options are the same as those of **end_recover**.
  status.running_records.[N].recover_records.[N].recover_start_at
    integer    Unix timestamp of the start time of the fault tolerance policy, in seconds. The timestamp is also the fault occurrence time.
  status.running_records.[N].recover_records.[N].recover_end_at
    integer    Unix timestamp of the end time of the fault tolerance policy, in seconds.
  status.running_records.[N].recover_records.[N].recover
    string    Fault tolerance policy. Options:
    
    - **npu_step_retry**: step recomputation
    - **npu_proc_restart**: NPU in-place hot recovery
    - **proc_restart**: in-place process recovery
    - **pod_reschedule**: pod-level rescheduling
    - **job_reschedule**: job-level rescheduling
    - **job_reschedule_with_taint**: isolated job-level rescheduling
  status.running_records.[N].recover_records.[N].fault_scenario
    string    Fault scenario. Options:
    
    - **chip_fault**: chip fault
    - **node_fault**: node fault
    - **job_failed**: job exit upon a failure
    - **job_hanged**: job suspension
    - **job_subhealth**: job subhealth
    - **error_in_log**: log exception
  status.running_records.[N].recover_records.[N].reason
    string    Cause of the fault.
  status.running_records.[N].recover_records.[N].related_task
    string    ID of the task worker that causes the end of the current running record, for example, **worker-0**.
  status.running_records.[N].recover_records.[N].recover_result
    string    Execution result of the fault. Options:
    
    - **recovering**: executing
    - **success**: successful
    - **failed**: failed
    - **downgrade**: policy downgrade
  status.retention_time
    integer    **Parameter Description**: The duration for which the job has been retained.
    **Constraints**: This parameter is returned only when `reserved_time` is set during training job creation.
    **Value Range**: None.
    **Default Value**: None.
  status.task_ips.[N].task
    string    Task name, for example, worker-0.
  status.task_ips.[N].ip
    string    Task IP address.
  status.task_ips.[N].host_ip
    string    Host IP address.
    **Constraints**: This parameter is returned only for jobs running in dedicated resource pools. For jobs running in public resource pools, this parameter is empty.
  status.task_ips.[N].schedule_count
    integer    Number of times the current task has been scheduled. The default value is 1.
    The value increases in scenarios such as rescheduling and preemption.
  algorithm.id
    string    Algorithm used by a training job. The options are as follows:
      - **id**: Only the algorithm ID is used.
      - **subscription_id+item_version_id**: The subscription ID and version ID of the algorithm are used.
      - **code_dir+boot_file**: The code directory and boot file of the training job are used.
  algorithm.name
    string    Algorithm name.
  algorithm.subscription_id
    string    Subscription ID of a subscribed algorithm, which must be used with **item_version_id**
  algorithm.item_version_id
    string    Version ID of the subscribed algorithm, which must be used with **subscription_id**
  algorithm.code_dir
    string    Code directory of a training job, for example, /usr/app/. This parameter must be set together with boot_file. If id or subscription_id+item_version_id has been set for boot_file, you do not need to set this parameter.
  algorithm.boot_file
    string    Boot file of a training job, which needs to be stored in the code directory. for example, **/usr/app/boot.py**. This parameter must be used together with code_dir. If id or subscription_id+item_version_id has been set for code_dir, you do not need to set this parameter.
  algorithm.autosearch_config_path
    string    YAML configuration path of an auto search job. An OBS URL is required. For example, obs://bucket/file.yaml.
  algorithm.autosearch_framework_path
    string    Framework code directory of auto search jobs. An OBS URL is required. For example, obs://bucket/files/.
  algorithm.command
    string    Boot command for starting the container of a custom image for a training job. For example, **python train.py**.
  algorithm.parameters.[N].name
    string    Parameter name.
  algorithm.parameters.[N].value
    string    Parameter value.
  algorithm.parameters.[N].description
    string    Parameter description.
  algorithm.parameters.[N].constraint.type
    string    Parameter type.
  algorithm.parameters.[N].constraint.editable
    boolean    Whether the parameter is editable.
  algorithm.parameters.[N].constraint.required
    boolean    Whether the parameter is mandatory.
  algorithm.parameters.[N].constraint.sensitive
    boolean    Whether the parameter is sensitive This function is not implemented currently.
  algorithm.parameters.[N].constraint.valid_type
    string    Valid type.
  algorithm.parameters.[N].constraint.valid_range.[N]
    array<string>    Valid range.
  algorithm.parameters.[N].i18n_description.language
    string    International language[. The options are as follows:
    - zh-cn (Chinese)
    - En-us] (tag:hc,hk)
  algorithm.parameters.[N].i18n_description.description
    string    Description of an international language.
  algorithm.policies.auto_search.skip_search_params
    string    Hyperparameter parameters that need to be skipped.
  algorithm.policies.auto_search.reward_attrs.[N].name
    string    Metric name.
  algorithm.policies.auto_search.reward_attrs.[N].mode
    string    Search mode.
    - **max**: A larger metric value is preferred.
    - **min**: A smaller metric value is preferred.
  algorithm.policies.auto_search.reward_attrs.[N].regex
    string    Regular expression of a metric.
  algorithm.policies.auto_search.search_params.[N].name
    string    Hyperparameter name.
  algorithm.policies.auto_search.search_params.[N].param_type
    string    Parameter type.
    - **continuous**: The hyperparameter is of the continuous type. When an algorithm is used in a training job, continuous hyperparameters are displayed as text boxes on the console.
    - **discrete**: The hyperparameter is of the discrete type. When an algorithm is used in a training job, discrete hyperparameters are displayed as drop-down lists on the console.
  algorithm.policies.auto_search.search_params.[N].lower_bound
    string    Lower bound of the hyperparameter.
  algorithm.policies.auto_search.search_params.[N].upper_bound
    string    Upper bound of the hyperparameter.
  algorithm.policies.auto_search.search_params.[N].discrete_points_num
    string    Number of discrete points of a continuous hyperparameter.
  algorithm.policies.auto_search.search_params.[N].discrete_values.[N]
    array<string>    List of discrete hyperparameter values.
  algorithm.policies.auto_search.algo_configs.[N].name
    string    Name of the search algorithm.
  algorithm.policies.auto_search.algo_configs.[N].params.[N].key
    string    Parameter key.
  algorithm.policies.auto_search.algo_configs.[N].params.[N].value
    string    Parameter value.
  algorithm.policies.auto_search.algo_configs.[N].params.[N].type
    string    Parameter type.
  algorithm.inputs.[N].name
    string    **Definition**: Name of the data input channel.
    **Range**: N/A
  algorithm.inputs.[N].description
    string    **Definition**: Description of the data input channel.
    **Range**: N/A
  algorithm.inputs.[N].local_dir
    string    **Definition**: Local path of the container to which the data input channels are mapped. Example: **/home/ma-user/modelarts/inputs/data_url_0**
    **Range**: N/A
  algorithm.inputs.[N].access_method
    string    **Definition**: Access method of the input data channel path (**local_dir**).
    **Range**:
    - **parameter**: hyperparameters
    - **env**: environment variables
  algorithm.inputs.[N].remote.dataset.id
    string    **Definition**: Dataset ID of a training job.
    **Range**: N/A
  algorithm.inputs.[N].remote.dataset.version_id
    string    **Definition**: Dataset version ID of a training job.
    **Constraints**: This parameter is mandatory when an old-version dataset is used, that is, **service_type** is not **V3**.
    **Range**: N/A
  algorithm.inputs.[N].remote.dataset.obs_url
    string    **Definition**: OBS URL of the dataset for a training job. It is automatically parsed by ModelArts based on the dataset ID and dataset version ID. For example, **/usr/data/**.
    **Range**: N/A
  algorithm.inputs.[N].remote.dataset.service_type
    string    **Definition**: Dataset service type.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **V3** indicates that a dataset provided by the asset service is used. Other values indicate that an old-version dataset is used.
  algorithm.inputs.[N].remote.dataset.name
    string    **Definition**: Dataset name of a training job.
    **Range**: N/A
  algorithm.inputs.[N].remote.obs.obs_url
    string    **Definition**: OBS URL of the dataset for a training job, For example, **/usr/data/**.
    **Range**: N/A
  algorithm.inputs.[N].remote_constraint.[N].data_type
    string    **Definition**: Data input type, including the data storage location and dataset.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  algorithm.inputs.[N].remote_constraint.[N].attributes
    string    **Definition**: Related attributes.
    **Constraints**: N/A
    **Range**:
    If the input is a dataset:
      - **data_format**: data format
      - **data_segmentation**: data segmentation method
      - **dataset_type**: data labeling type
    
    **Default Value**: N/A
  algorithm.outputs.[N].name
    string    **Definition**: Name of the data output channel.
    **Range**: N/A
  algorithm.outputs.[N].description
    string    **Definition**: Description of the data output channel.
    **Range**: N/A
  algorithm.outputs.[N].local_dir
    string    **Definition**: Local path of the container to which the data output channels are mapped.
    **Range**: N/A
  algorithm.outputs.[N].access_method
    string    **Definition**: Access method of the input data channel path (**local_dir**).
    **Range**:
    - **parameter**: hyperparameters
    - **env**: environment variables
  algorithm.outputs.[N].remote.obs.obs_url
    string    **Definition**: Path of the data output to OBS.
    **Range**: N/A
  algorithm.engine.engine_id
    string    **Definition**: Engine ID selected for a training job.
    **Range**: N/A
  algorithm.engine.engine_name
    string    **Definition**: Engine name selected for a training job.
    **Range**: N/A
  algorithm.engine.engine_version
    string    **Definition**: Engine version selected for a training job.
    **Range**: N/A
  algorithm.engine.image_url
    string    **Definition**: Custom image URL selected for a training job. The URL is obtained from SWR.
    **Range**: N/A
  algorithm.engine.install_sys_packages
    boolean    **Definition**: Specifies whether to install the MoXing version specified by the training platform.
    **Range**:
    - **true**: yes
    - **false**: no
  algorithm.engine.image_repo_id
    string    **Description**: SWR enterprise repository instance ID. This parameter must be specified when using an enterprise repository image.
    **Range**: N/A.
  algorithm.local_code_dir
    string    Local directory of the training container to which the algorithm code directory is downloaded. The rules are as follows:
    - The directory must be under **/home**.
    - In v1 compatibility mode, the current field does not take effect.
    - When **code_dir** is prefixed with **file://**, the current field does not take effect.
  algorithm.working_dir
    string    Work directory where an algorithm is executed. Note that this parameter does not take effect in v1 compatibility mode.
  algorithm.environments.[N].{*}
    string    -
  algorithm.summary.log_type
    string    **Definition**: Visualization log type of a training job. After this parameter is configured, the training job can be used as the data source of a visualization job.
    **Range**:
    - **tensorboard**: Logs of the TensorBoard visualization tool type.
    - **mindstudio-insight**: Logs of the MindStudio Insight visualization tool type.
  algorithm.summary.log_dir.pfs.pfs_path
    string    **Definition**: URL of the OBS parallel file system.
    **Range**: N/A
  algorithm.summary.data_sources.[N].job.job_id
    string    **Definition**: ID of a training job.
    **Range**: N/A
  tasks.[N].role
    string    Task role. This function is not supported currently.
  tasks.[N].algorithm.code_dir
    string    Absolute path of the directory where the algorithm boot file is stored.
  tasks.[N].algorithm.boot_file
    string    Absolute path of the algorithm boot file.
  tasks.[N].algorithm.inputs.name
    string    Name of the data input channel.
  tasks.[N].algorithm.inputs.local_dir
    string    Local path of the container to which the data input and output channels are mapped.
  tasks.[N].algorithm.inputs.remote.obs.obs_url
    string    OBS URL to which data is exported.
  tasks.[N].algorithm.outputs.name
    string    Name of the data output channel.
  tasks.[N].algorithm.outputs.local_dir
    string    Local directory of the container to which the data output channel is mapped.
  tasks.[N].algorithm.outputs.remote.obs.obs_url
    string    OBS URL to which data is exported.
  tasks.[N].algorithm.outputs.mode
    string    Data transmission mode. The default value is **upload_periodically**.
  tasks.[N].algorithm.outputs.period
    string    Data transmission period. The default value is **30s**.
  tasks.[N].algorithm.engine.engine_id
    string    Engine ID, for example, **caffe-1.0.0-python2.7**.
  tasks.[N].algorithm.engine.engine_name
    string    Engine name, for example, **Caffe**.
  tasks.[N].algorithm.engine.engine_version
    string    Engine version. Engines with the same name have multiple versions, for example, **Caffe-1.0.0-python2.7** of Python 2.7.
  tasks.[N].algorithm.engine.v1_compatible
    boolean    Whether the v1 compatibility mode is used.
  tasks.[N].algorithm.engine.run_user
    string    User UID started by default by the engine.
  tasks.[N].algorithm.engine.image_url
    string    Custom image URL selected for an algorithm.
  tasks.[N].algorithm.local_code_dir
    string    Local directory of the training container to which the algorithm code directory is downloaded. The rules are as follows:
    - The directory must be under **/home**.
    - In v1 compatibility mode, the current field does not take effect.
    - When **code_dir** is prefixed with **file://**, the current field does not take effect.
  tasks.[N].algorithm.working_dir
    string    Work directory where an algorithm is executed. Note that this parameter does not take effect in v1 compatibility mode.
  tasks.[N].algorithm.environments.{*}
    string    **Definition**: Environment variables related to a training job.
    **Range**: N/A
  tasks.[N].task_resource.pool_id
    string    **Definition**: ID of the resource pool selected for a training job.
    **Range**: N/A
  tasks.[N].task_resource.flavor_id
    string    ID of the resource flavor.
  tasks.[N].task_resource.flavor_name
    string    Name of the resource flavor.
  tasks.[N].task_resource.max_num
    integer    Maximum number of nodes in a resource flavor.
  tasks.[N].task_resource.flavor_type
    string    Resource flavor type. Options:
    - **CPU**
    - **GPU**
    - [**Ascend**](tag:hc,hk,fcs_super)
  tasks.[N].task_resource.billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  tasks.[N].task_resource.billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  tasks.[N].task_resource.flavor_info.max_num
    integer    Maximum number of nodes that can be selected. The value **1** indicates that the distributed mode is not supported.
  tasks.[N].task_resource.flavor_info.cpu.arch
    string    CPU architecture.
  tasks.[N].task_resource.flavor_info.cpu.core_num
    integer    Number of cores.
  tasks.[N].task_resource.flavor_info.gpu.unit_num
    integer    Number of GPUs.
  tasks.[N].task_resource.flavor_info.gpu.product_name
    string    Product name.
  tasks.[N].task_resource.flavor_info.gpu.memory
    string    Memory.
  tasks.[N].task_resource.flavor_info.npu.unit_num
    string    Number of NPUs.
  tasks.[N].task_resource.flavor_info.npu.product_name
    string    Product name.
  tasks.[N].task_resource.flavor_info.npu.memory
    string    Memory.
  tasks.[N].task_resource.flavor_info.memory.size
    integer    Memory size.
  tasks.[N].task_resource.flavor_info.memory.unit
    string    Number of memory units.
  tasks.[N].task_resource.flavor_info.disk.size
    integer    Disk size.
  tasks.[N].task_resource.flavor_info.disk.unit
    string    Unit of the disk size.
  tasks.[N].task_resource.attributes.{*}
    string    Other specification attributes.
  tasks.[N].log_export_path.obs_url
    string    **Definition**: OBS path for storing training job logs.
  spec.resource.policy
    string    **Definition**: Resource flavor mode of a training job.
    **Range**:
    - **regular**: standard mode
  spec.resource.flavor_id
    string    **Definition**: ID of the resource flavor of a training job.
    **Range**: The **flavor_id** parameter cannot be specified for a dedicated resource pool of CPU specifications. The options for dedicated resource pools with GPU/Ascend specifications are as follows:
    - **modelarts.pool.visual.xlarge** (1 PU)
    - **modelarts.pool.visual.2xlarge** (2 PUs)
    - **modelarts.pool.visual.4xlarge** (4 PUs)
    - **modelarts.pool.visual.8xlarge** (8 PUs)
  spec.resource.flavor_name
    string    **Definition**: Read-only flavor name returned by ModelArts when **flavor_id** is used.
    **Range**: N/A
  spec.resource.node_count
    integer    **Definition**: Number of resource replicas selected for a training job.
    **Range**: N/A
  spec.resource.pool_id
    string    **Definition**: ID of the resource pool selected for a training job.
    **Range**: N/A
  spec.resource.pool_name
    string    **Parameter Description**: Name of the resource pool selected for the training job.
    **Value Range**: None.
  spec.resource.pool_group_id
    string    **Definition**: ID of the resource pool federation selected for a training job.
    **Range**: N/A
  spec.resource.flavor_detail.flavor_type
    string    Resource flavor type. The options are as follows:
    - **CPU**
    - **GPU**
    - [**Ascend**](tag:hc,hk,fcs_super)
  spec.resource.flavor_detail.billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  spec.resource.flavor_detail.billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  spec.resource.flavor_detail.flavor_info.max_num
    integer    Maximum number of nodes that can be selected. The value **1** indicates that the distributed mode is not supported.
  spec.resource.flavor_detail.flavor_info.cpu.arch
    string    CPU architecture.
  spec.resource.flavor_detail.flavor_info.cpu.core_num
    integer    Number of cores.
  spec.resource.flavor_detail.flavor_info.gpu.unit_num
    integer    Number of GPUs.
  spec.resource.flavor_detail.flavor_info.gpu.product_name
    string    Product name.
  spec.resource.flavor_detail.flavor_info.gpu.memory
    string    Memory.
  spec.resource.flavor_detail.flavor_info.npu.unit_num
    string    Number of NPUs.
  spec.resource.flavor_detail.flavor_info.npu.product_name
    string    Product name.
  spec.resource.flavor_detail.flavor_info.npu.memory
    string    Memory.
  spec.resource.flavor_detail.flavor_info.memory.size
    integer    Memory size.
  spec.resource.flavor_detail.flavor_info.memory.unit
    string    Number of memory units.
  spec.resource.flavor_detail.flavor_info.disk.size
    string    Disk size.
  spec.resource.flavor_detail.flavor_info.disk.unit
    string    Unit of the disk size, which is GB generally.
  spec.resource.main_container_allocated_resources.cpu_arch
    string    **Definition**: CPU architecture.
    **Range**: N/A
  spec.resource.main_container_allocated_resources.cpu_core_num
    number    **Definition**: Number of cores.
    **Range**: N/A
  spec.resource.main_container_allocated_resources.mem_size
    number    **Definition**: Memory information.
    **Range**: N/A
  spec.resource.main_container_allocated_resources.accelerator_num
    number    **Definition**: Number of accelerator cards.
    **Range**: N/A
  spec.resource.main_container_allocated_resources.accelerator_type
    string    **Definition**: Type of accelerator cards. For example, ascend-d910b and ascend-snt9c.
    **Range**: N/A
  spec.resource.main_container_customized_flavor.cpu_core_num
    number    **Definition**: Number of CPU cores.
    **Range**: greater than 0
  spec.resource.main_container_customized_flavor.mem_size
    number    **Definition**: Memory size.
    **Range**: greater than 0
  spec.resource.main_container_customized_flavor.accelerator_num
    number    **Definition**: Number of accelerator cards.
    **Range**: greater than or equal to 0
  spec.volumes.[N].nfs.nfs_server_path
    string    **Definition**: NFS server path, for example, **10.10.10.10:/example/path**.
    **Range**: N/A
  spec.volumes.[N].nfs.local_path
    string    **Definition**: Path for attaching volumes to the training container, for example, **/example/path**.
    **Range**: N/A
  spec.volumes.[N].nfs.read_only
    boolean    **Definition**: Specifies whether the disks attached to the container in NFS mode are read-only.
    **Range**:
    - **true**: read only
    - **false**: non-read-only
  spec.log_export_path.obs_url
    string    **Definition**: OBS path for storing training job logs, for example, **obs://example/path**.
    **Range**: N/A
  spec.log_export_path.host_path
    string    **Definition**: Path of the host where training job logs are stored, for example, **/example/path**.
    **Range**: N/A
  spec.schedule_policy.required_affinity.affinity_type
    string    **Definition**: Affinity scheduling policy.
    **Range**:
    - **cabinet**: strong cabinet scheduling
    - **hyperinstance**: supernode affinity scheduling
  spec.schedule_policy.required_affinity.job_level
    string    **Definition**: Overall network topology constraints of a job.
    **Constraints**: This parameter is valid only when **affinity_type** is set to **networkTopology**. The system schedules all tasks of a job to a node group whose level is no higher than **job_level**.
    When a user delivers a training job to the supernode resource pool, if the overall network topology constraints of the job are not set, the system sets the value to **cluster** by default.
    **Range**
    - **cluster**: resource pool
    - **hyperinstanceGroup**: supernode
    
    **Default Value**: **cluster**
  spec.schedule_policy.required_affinity.affinity_group_size
    integer    **Definition**: Size of an affinity group.
    **Range**: N/A
  spec.schedule_policy.required_affinity.affinity_group_level
    string    **Definition**: Network topology constraints of an affinity group.
    **Constraints**: This parameter is valid only when **affinity_type** is set to **networkTopology**. The system schedules the affinity group consisting of **affinity_group_size** tasks to a node group whose level is not higher than **affinity_group_level**.
    When a user delivers a training job to the supernode resource pool, if the network topology constraints of the affinity group are not set, the system sets the value to **hyperinstanceGroup** by default.
    **Range**
    - **hyperinstance**: supernode
    - **slice**: cabinet
    
    **Default Value**: **hyperinstanceGroup**
  spec.schedule_policy.priority
    integer    **Definition**: Priority of a training job.
    **Range**: **0** to **3**
  spec.schedule_policy.preemptible
    boolean    **Definition**: Whether the resource can be preempted.
    **Range**:
    - **true**: The resource can be preempted.
    - **false**: The resource cannot be preempted.
  spec.custom_metrics.[N].exec.command.[N]
    array<string>    **Definition**: Metrics are collected in CLI mode.
    **Range**: N/A.
  spec.custom_metrics.[N].http_get.path
    string    **Definition**: URL for obtaining metrics over HTTP. Both the URL and the port below must either be configured together or remain empty.
    **Range**: N/A
  spec.custom_metrics.[N].http_get.port
    integer    **Definition**: Port for obtaining metrics over HTTP. This parameter and the URL above must be set or left blank at the same time.
    **Range**: N/A
  spec.output_model.obs.obs_path
    string    **Definition**: OBS path for storing custom training jobs, for example, **obs://example/path**.
    **Range**: N/A
  spec.output_model.obs.local_path
    string    **Definition**: Path of the host where custom training jobs are stored, for example, **/example/path**.
    **Range**: N/A
  spec.asset_model.id
    string    **Definition**: Model ID.
    **Range**: N/A
  spec.asset_model.name
    string    **Definition**: Model name.
    **Range**: N/A
  spec.asset_model.code
    string    **Definition**: Model name.
    **Range**: N/A
  spec.asset_model.version
    string    **Definition**: Model version.
    **Range**: N/A
  spec.asset_model.location
    string    **Definition**: Model address.
    **Range**: N/A
  spec.asset_model.desc
    string    **Definition**: Model description.
    **Range**: N/A
  spec.asset_model.series
    string    **Definition**: Model brand.
    **Range**: N/A
  spec.asset_model.type
    string    **Definition**: Model type.
    **Range**: N/A
  endpoints.ssh.key_pair_names.[N]
    array<string>    Specifies the SSH key pair name, which can be created and viewed on the “ Key Pair page of the ECS console.
  endpoints.ssh.task_urls.[N].task
    string    ID of a training job.
  endpoints.ssh.task_urls.[N].url
    string    SSH connection address of a training job.
  endpoints.jupyter_lab.url
    string    JupyterLab address of a training job.
  endpoints.jupyter_lab.token
    string    JupyterLab token of a training job.
  endpoints.tensorboard.url
    string    **Definition**: TensorBoard address of a training job.
    **Range**: N/A
  endpoints.tensorboard.token
    string    **Definition**: TensorBoard token of a training job.
    **Range**: N/A
  endpoints.mindstudio_insight.url
    string    **Definition**: MindStudio Insight address of a training job.
    **Range**: N/A
  endpoints.mindstudio_insight.token
    string    **Definition**: MindStudio Insight token of a training job.
    **Range**: N/A
  ftjob_config.ft_job_uuid
    string    Model ID
  ftjob_config.ft_train_type
    string    Model training type
  ftjob_config.model_type
    string    Model type
  ftjob_config.train_output_path
    string    Output path of a training job
  ftjob_config.train_process
    number    Output path of job training
  ftjob_config.checkpoint_id
    string    Breakpoint ID
  ftjob_config.task_env.envs.[N].label
    string    Label
  ftjob_config.task_env.envs.[N].des
    string    Description
  ftjob_config.task_env.envs.[N].env_name
    string    Environment variable name
  ftjob_config.task_env.envs.[N].env_type
    string    Environment variable type
  ftjob_config.task_env.envs.[N].value
    string    Environment variable value
  ftjob_config.task_env.envs.[N].modifiable
    boolean    Whether the environment variable can be modified
  ftjob_config.task_env.envs.[N].displayable
    boolean    Whether the environment variable is displayed
  ftjob_config.task_env.envs.[N].used_steps.[N]
    array<string>    Environment variable usage phase
  ftjob_config.checkpoint_config.checkpoint_id
    string    Breakpoint ID
  ftjob_config.checkpoint_config.save_checkpoints_max
    integer    Number of steps saved for the resumable training task.
    **0**: disabled, **-1**: automatically unlimited
  ftjob_config.checkpoint_config.skipped_steps
    integer    Number of steps to be skipped. **0** indicates that no step is skipped.
  ftjob_config.checkpoint_config.restore_training
    integer    Whether the task is a resumable training task.
    **0**: non-resumable training, **1**: resumable training
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "algorithm": {
    "boot_file": "/cn-north-4-rse/test/moxingtest-code/test_obs_gpu.py",
    "code_dir": "/cn-north-4-rse/test/moxingtest-code/",
    "engine": {
      "engine_id": "horovod-cp36-tf-1.16.2",
      "engine_name": "Horovod",
      "engine_version": "0.16.2-TF-1.13.1-python3.6"
    },
    "id": "3f5d6706-7b67-408d-8ba0-ec08048c45ed",
    "name": "ttt-obs-gpu",
    "parameters": [
      {
        "constraint": {
          "editable": true,
          "required": true,
          "sensitive": false,
          "type": "String",
          "valid_range": [],
          "valid_type": "None"
        },
        "description": "",
        "i18n_description": null,
        "name": "input_dir",
        "value": "obs://cn-north-4-rse/test/moxingtest-dir/"
      },
      {
        "constraint": {
          "editable": true,
          "required": true,
          "sensitive": false,
          "type": "String",
          "valid_range": [],
          "valid_type": "None"
        },
        "description": "",
        "i18n_description": null,
        "name": "input_file",
        "value": "obs://cn-north-4-rse/test/moxingtest/"
      },
      {
        "constraint": {
          "editable": true,
          "required": true,
          "sensitive": false,
          "type": "Integer",
          "valid_range": [],
          "valid_type": "None"
        },
        "description": "",
        "i18n_description": null,
        "name": "large_file_method",
        "value": "1"
      }
    ],
    "policies": {}
  },
  "kind": "job",
  "metadata": {
    "create_time": 1637045545982,
    "description": "This is a ModelArts job",
    "id": "425b7087-83de-49ed-9e40-5bb642be956f",
    "name": "TestModelArtsJob",
    "user_name": "",
    "workspace_id": "0"
  },
  "spec": {
    "log_export_path": {},
    "resource": {
      "flavor_detail": {
        "billing": {
          "code": "modelarts.vm.gpu.free",
          "unit_num": 1
        },
        "flavor_info": {
          "cpu": {
            "arch": "x86",
            "core_num": 8
          },
          "gpu": {
            "memory": "32GB",
            "product_name": "GP-Vnt1",
            "unit_num": 1
          },
          "memory": {
            "size": 64,
            "unit": "GB"
          }
        },
        "flavor_type": "GPU"
      },
      "flavor_id": "modelarts.p3.large.public.free",
      "flavor_name": "Computing GPU(Vnt1) instance",
      "node_count": 1,
      "policy": "regular"
    }
  },
  "status": {
    "duration": 0,
    "node_count_metrics": null,
    "phase": "Creating",
    "secondary_phase": "Creating",
    "start_time": 0,
    "tasks": [
      "worker-0",
      "server-0"
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "algorithm not found.",
  "error_solution": "Check whether the training project information in the request is valid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
