# CreateV2Endpoint

Create endpoint in the workspace Endpoint. Users can use this API to create an endpoint in the specified workspace Endpoint, inputting name, description, engine configuration, capacity, etc., returning endpoint information. This API is asynchronous. Can be obtained through Show Endpoint API to get operation results, see Show Endpoint。

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --capacity.[N].maximum_capacity
    required    integer    body    **Parameter Description**: Resource count.
    **Constraints**: N/A.
    **Value Range**: 1~10000。
    **Default Value**: N/A.
  --capacity.[N].minimum_capacity
    required    integer    body    **Parameter Description**: Minimum resource count.
    **Constraints**: N/A.
    **Value Range**: 0-10000, less than or equal to maximum_capacity。
    **Default Value**: N/A.
  --capacity.[N].type
    required    string    body    **Parameter Description**: Resource type.
    **Constraints**: N/A.
    **Value Range**: 
      - CPU: CPU resource.
      - GPU: GPU resource.
      - NPU: NPU resource.
    **Default Value**: N/A.
  --engine
    required    object    body    **Parameter Description**: Engine configuration.
    **Constraints**: type values: SparkJob, SparkSql, RayJob, RayCluster, FlinkJob, AuraJob, AuraJobV2, RayService.
  --engine.cluster_config.driver_resource_spec.cpu
    required    integer    body    **Parameter Description**: Spark Driver CPU, in millicores.
    **Constraints**: N/A.
    **Value Range**: 1000~48000。
    **Default Value**: N/A.
  --engine.cluster_config.driver_resource_spec.memory
    required    integer    body    **Parameter Description**: Spark Driver memory size, in MB, 1GB=1024MB。
    **Constraints**: N/A.
    **Value Range**: 1024~393216。
    **Default Value**: N/A.
  --engine.cluster_config.executor_resource_spec.cpu
    required    integer    body    **Parameter Description**: Spark Executor CPU, in millicores.
    **Constraints**: N/A.
    **Value Range**: 1000~48000。
    **Default Value**: N/A.
  --engine.cluster_config.executor_resource_spec.max_executor_numbers
    required    integer    body    **Parameter Description**: Spark Maximum executor count.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
    **Default Value**: N/A.
  --engine.cluster_config.executor_resource_spec.memory
    required    integer    body    **Parameter Description**: Spark Executor memory size, in MB, 1GB=1024MB。
    **Constraints**: N/A.
    **Value Range**: 1024~393216。
    **Default Value**: N/A.
  --engine.cluster_config.executor_resource_spec.min_executor_numbers
    required    integer    body    **Parameter Description**: Spark Minimum executor count.
    **Constraints**: N/A.
    **Value Range**: Greater than or equal to 1.
    **Default Value**: N/A.
  --engine.cluster_config.head_group_spec.resource.cpu
    required    integer    body    **Parameter Description**: CPU core count, in millicores.
    **Constraints**: N/A.
    **Value Range**: 0~1000000。
    **Default Value**: 0。
  --engine.cluster_config.head_group_spec.resource.memory
    required    integer    body    **Parameter Description**: Memory size, in MB.
    **Constraints**: N/A.
    **Value Range**: 0~10000000。
    **Default Value**: 0。
  --engine.cluster_config.head_group_spec.resource.spec_code
    required    string    body    **Parameter Description**: Specification code.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.cluster_config.worker_group_specs.[N].max_replicas
    required    integer    body    **Parameter Description**: Maximum replica count.
    **Constraints**: N/A.
    **Value Range**: 1~10000。
    **Default Value**: N/A.
  --engine.cluster_config.worker_group_specs.[N].min_replicas
    required    integer    body    **Parameter Description**: Minimum replica count.
    **Constraints**: N/A.
    **Value Range**: 0~10000。
    **Default Value**: N/A.
  --engine.cluster_config.worker_group_specs.[N].name
    required    string    body    **Parameter Description**: Name.
    **Constraints**: N/A.
    **Value Range**: Length 0-128 characters, combination of letters, numbers and hyphens.
    **Default Value**: N/A.
  --engine.cluster_config.worker_group_specs.[N].resource.cpu
    required    integer    body    **Parameter Description**: CPU core count, in millicores.
    **Constraints**: N/A.
    **Value Range**: 0~1000000。
    **Default Value**: 0。
  --engine.cluster_config.worker_group_specs.[N].resource.memory
    required    integer    body    **Parameter Description**: Memory size, in MB.
    **Constraints**: N/A.
    **Value Range**: 0~10000000。
    **Default Value**: 0。
  --engine.cluster_config.worker_group_specs.[N].resource.spec_code
    required    string    body    **Parameter Description**: Specification code.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.image.id
    required    string    body    **Parameter Description**: Image ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --engine.image.version_id
    required    string    body    **Parameter Description**: Image version ID.
    **Constraints**: N/A.
    **Value Range**: Length is 32-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].deployments.[N].name
    required    string    body    **Parameter Description**: Deployment Name.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].deployments.[N].num_replicas
    required    integer    body    **Parameter Description**: Replica count.
    **Constraints**: N/A.
    **Value Range**: Not less than 1.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].import_path
    required    string    body    **Parameter Description**: Python Import path (module:object), e.g. voc_deepseek_server_v4:app。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].name
    required    string    body    **Parameter Description**: Application name (L7 routing/billing dimension).
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].route_prefix
    required    string    body    **Parameter Description**: Route prefix, cannot be duplicated within the endpoint.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].runtime_env.working_dir
    required    string    body    **Parameter Description**: Working directory, e.g. file:///home/service/works/code/.../xxx.zip。
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.staging_config.obs.bucket_name
    required    string    body    **Parameter Description**: OBS bucket name.
    **Constraints**: N/A.
    **Value Range**: Length is 3-63 characters, supports lowercase letters, numbers, hyphens and periods.
    **Default Value**: N/A.
  --engine.worker_group_config.[N].name
    required    string    body    **Parameter Description**: Workgroup name.
    **Constraints**: Existing workgroup names cannot be modified and must be consistent with the current workgroup name; for new workgroups this field is required.
    **Value Range**: Length is 1-63 characters, supports letters, numbers and hyphens.
    **Default Value**: N/A.
  --engine.worker_group_config.[N].spec_code
    required    string    body    **Parameter Description**: Node specification.
    **Constraints**: N/A.
    **Value Range**: Obtained from the specification list query.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: Endpoint name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
    **Default Value**: N/A.
  --resource_type
    required    string    body    **Parameter Description**: Resource usage mode.
    **Constraints**: N/A.
    **Value Range**: 
      - RESERVED: Reserved resources.
      - ONDEMAND: On-demand elastic.
      - HYBRID: Hybrid mode.
    **Default Value**: N/A.
  --capacity.[N].spec_code
    optional    string    body    **Parameter Description**: Resource specification.
    **Constraints**: Update Endpoint, this parameter cannot be changed, required for reserved resource and hybrid mode endpoints.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  --capacity.[N].use_ondemand_resource
    optional    boolean    body    **Parameter Description**: Whether capacity uses elastic resources.
    **Constraints**: Update Endpoint, this parameter cannot be changed.
    **Value Range**: 
      - true: Uses elastic resources.
      - false: Does not use elastic resources.
    **Default Value**: false。
  --compute_id
    optional    string    body    **Parameter Description**: Compute resource ID.
    **Constraints**: Required for reserved mode and hybrid mode endpoints.
    **Value Range**: Length is 36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --credential.agency_name
    optional    string    body    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  --description
    optional    string    body    **Parameter Description**: Engine endpoint description information.
    **Constraints**: N/A.
    **Value Range**: Length is 0-1000 characters, supports Chinese characters, English letters, numbers and special characters.
    **Default Value**: N/A.
  --display_name
    optional    string    body    **Parameter Description**: Endpoint display name.
    **Constraints**: N/A.
    **Value Range**: Length is 1-63 characters, supports letters, numbers, hyphens, and Chinese characters.
    **Default Value**: N/A.
  --engine.cluster_config.aging_time
    optional    integer    body    **Parameter Description**: Cluster aging time (hours).
    **Constraints**: N/A.
    **Value Range**: 1~12。
    **Default Value**: 6。
  --engine.cluster_config.auto_stop_config.enabled
    optional    boolean    body    **Parameter Description**: Auto-stop cluster switch.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enable auto-stop cluster.
      - false: Disable auto-stop cluster.
    **Default Value**: N/A.
  --engine.cluster_config.auto_stop_config.idle_timeout_minutes
    optional    integer    body    **Parameter Description**: Automatically stop cluster after specified inactivity time,Unit is minutes.
    **Constraints**: N/A.
    **Value Range**: 5~360。
    **Default Value**: 10。
  --engine.cluster_config.head_group_spec.resource.gpu
    optional    number    body    **Parameter Description**: GPU card count.
    **Constraints**: Currently only supports integers.
    **Value Range**: 0~100。
    **Default Value**: 0。
  --engine.cluster_config.head_group_spec.resource.npu
    optional    number    body    **Parameter Description**: Ascend card count.
    **Constraints**: Currently only supports integers.
    **Value Range**: 0~100。
    **Default Value**: 0。
  --engine.cluster_config.max_cluster_concurrent_queries
    optional    integer    body    **Parameter Description**: Maximum concurrent SQL count for the cluster.
    **Constraints**: N/A.
    **Value Range**: 1~30。
    **Default Value**: 16。
  --engine.cluster_config.max_clusters
    optional    integer    body    **Parameter Description**: Maximum cluster count.
    **Constraints**: N/A.
    **Value Range**: 2~20。
    **Default Value**: 6。
  --engine.cluster_config.min_clusters
    optional    integer    body    **Parameter Description**: Minimum cluster count.
    **Constraints**: N/A.
    **Value Range**: Less than or equal to 20.
    **Default Value**: 2。
  --engine.cluster_config.worker_group_specs.[N].resource.gpu
    optional    number    body    **Parameter Description**: GPU card count.
    **Constraints**: Currently only supports integers.
    **Value Range**: 0~100。
    **Default Value**: 0。
  --engine.cluster_config.worker_group_specs.[N].resource.npu
    optional    number    body    **Parameter Description**: Ascend card count.
    **Constraints**: Currently only supports integers.
    **Value Range**: 0~100。
    **Default Value**: 0。
  --engine.data_infos.[N].input_path
    optional    string    body    **Parameter Description**: OBS Model input path (model location in OBS location).
    **Constraints**: N/A.
    **Value Range**: Length is 1-1024 characters.
    **Default Value**: N/A.
  --engine.expand_cpu_resource
    optional    boolean    body    **Parameter Description**: When enabled, general compute workgroup jobs can use the idle CPU and memory resources of the intelligent compute workgroup. This operation may cause intelligent compute tasks to be queued due to insufficient resources.
    **Constraints**: N/A.
    **Value Range**: 
      - TRUE: Enable general compute workgroup jobs to use idle CPU and memory resources of the intelligent compute workgroup.
      - false: Disable general compute workgroup jobs from using idle CPU and memory resources of the intelligent compute workgroup.
    **Default Value**: false。
  --engine.flink_config.{*}
    optional    string    body    **Parameter Description**: Flink parameter configuration.
    **Constraints**: N/A.
  --engine.history_server_config.enabled
    optional    boolean    body    **Parameter Description**: Enable/disable status of the storage history server function. Must be set to “true” to enable this function.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enabled.
      - false: Disabled.
    **Default Value**: false。
  --engine.history_server_config.flow_insight_enabled
    optional    boolean    body    **Parameter Description**: Flow Insight is a diagnostic and observability feature that collects metrics, logs, and workflow execution data from Ray clusters, and transmits them to configured OBS storage through History Server collector. This feature only takes effect when updating existing endpoints, and must be enabled when “enabled” is set to “true”.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enabled.
      - false: Disabled.
    **Default Value**: false。
  --engine.history_server_config.obs.agency_name
    optional    string    body    **Parameter Description**: Agency name. The cloud service will use this agency to operate the OBS bucket.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.history_server_config.obs.bucket_name
    optional    string    body    **Parameter Description**: OBS bucket name. The bucket type must be a parallel file system.
    **Constraints**: N/A.
    **Value Range**: Length is 3-63 characters, supports lowercase letters, numbers, hyphens and periods.
    **Default Value**: N/A.
  --engine.max_endpoint_concurrent_queries
    optional    integer    body    **Parameter Description**: Maximum concurrent SQL count for the endpoint.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
    **Default Value**: 300。
  --engine.redis_config.dcs_id
    optional    string    body    **Parameter Description**: DCS instance ID.
    **Constraints**: N/A.
    **Value Range**: 4~1024。
    **Default Value**: N/A.
  --engine.redis_config.dew_secret_name
    optional    string    body    **Parameter Description**: DEW credential name. Stores the DCS account password, format: credential key is password, value is the actual password.
    **Constraints**: N/A.
    **Value Range**: 1~64。
    **Default Value**: N/A.
  --engine.redis_config.ssl_enable
    optional    boolean    body    **Parameter Description**: Whether to enable SSL.
    **Constraints**: N/A.
    **Value Range**: 
      - TRUE: Enable SSL.
      - false: Disable SSL.
    **Default Value**: true。
  --engine.redis_config.username
    optional    string    body    **Parameter Description**: Account name.
    **Constraints**: N/A.
    **Value Range**: Length range 1-64 characters.
    **Default Value**: default。
  --engine.redis_config.vpcep_service_id
    optional    string    body    **Parameter Description**: VPCEP server ID, used for connecting to the customer-side network. Required when GCS high availability is enabled, used to connect to the customer-side DCS through VPCEP.
    **Constraints**: Required when GCS high availability is enabled.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.scheduling_config.fifo_tolerance_seconds
    optional    integer    body    **Parameter Description**: FIFO allowed concurrent time (seconds).
    **Constraints**: N/A.
    **Value Range**: 0~3600。
    **Default Value**: 300。
  --engine.scheduling_config.max_concurrent_jobs
    optional    integer    body    **Parameter Description**: Maximum concurrent job count for the endpoint.
    **Constraints**: N/A.
    **Value Range**: 1~1000。
    **Default Value**: 200。
  --engine.scheduling_config.scheduling_policy
    optional    string    body    **Parameter Description**: Job scheduling policy, supports random and FIFO.
    **Constraints**: N/A.
    **Value Range**: 
    - RANDOM: Random.
    - FIFO: First in, first out.
    **Default Value**: RANDOM。
  --engine.serve_config.applications.[N].deployments.[N].max_ongoing_requests
    optional    integer    body    **Parameter Description**: Maximum in-progress requests.
    **Constraints**: N/A.
    **Value Range**: Not less than 1.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].deployments.[N].max_queued_requests
    optional    integer    body    **Parameter Description**: Maximum queued requests.
    **Constraints**: N/A.
    **Value Range**: Not less than 1.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].deployments.[N].max_replicas_per_node
    optional    integer    body    **Parameter Description**: Single node maximum replica count.
    **Constraints**: N/A.
    **Value Range**: Not less than 1.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].deployments.[N].ray_actor_options.num_cpus
    optional    number    body    **Parameter Description**: CPU Core count.
    **Constraints**: N/A.
    **Value Range**: Not less than 0.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].deployments.[N].ray_actor_options.num_gpus
    optional    number    body    **Parameter Description**: GPU Card count.
    **Constraints**: N/A.
    **Value Range**: Not less than 0.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].deployments.[N].ray_actor_options.resources.{*}
    optional    number    body    **Parameter Description**: Custom resource mapping.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.serve_config.applications.[N].runtime_env.env_vars.{*}
    optional    string    body    **Parameter Description**: Environment variable mapping.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.spark_config.{*}
    optional    string    body    **Parameter Description**: SparkSql parameter configuration.
    **Constraints**: Maximum count is 100.
  --engine.staging_config.obs.agency_name
    optional    string    body    **Parameter Description**: Agency name. The cloud service will use this agency to operate the OBS bucket.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --engine.storages_config.files.[N].mount_path
    optional    string    body    **Parameter Description**: Path mounted to the container.
    **Constraints**: Formats supported by the container locally, and cannot overwrite system paths, restricted to be mounted under /home/service/.
    **Value Range**: Minimum length is 1, maximum length is 1024.
    **Default Value**: Default value: /home/service/works.
  --engine.storages_config.files.[N].storage_id
    optional    string    body    **Parameter Description**: Storage ID.
    **Constraints**: N/A.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
    **Default Value**: N/A.
  --engine.storages_config.files.[N].storage_name
    optional    string    body    **Parameter Description**: Storage name, corresponding to the PVC name.
    **Value Range**: Minimum length is 1, maximum length is 63.
  --engine.storages_config.files.[N].storage_path
    optional    string    body    **Parameter Description**: Path on the storage.
    **Constraints**: Supported storage formats.
    **Value Range**: Minimum length is 1, maximum length is 1024.
    **Default Value**: Default value: /.
  --engine.type
    optional    string    body    **Parameter Description**: Engine Type.
    **Constraints and Limitations**: N/A.
    **Value Range**：RayService。
    **Default value**: N/A.
  --engine.worker_group_config.[N].cpu
    optional    integer    body    **Parameter Description**: General compute CPU size, in millicores.
    **Constraints**: N/A.
    **Value Range**: Greater than or equal to 0.
    **Default Value**: N/A.
  --engine.worker_group_config.[N].gpu
    optional    number    body    **Parameter Description**: GPU card count.
    **Constraints**: Currently only supports integers.
    **Value Range**: Greater than or equal to 0.
    **Default Value**: N/A.
  --engine.worker_group_config.[N].image.id
    optional    string    body    **Parameter Description**: Image version ID.
    **Value Range**: N/A.
  --engine.worker_group_config.[N].image.version_id
    optional    string    body    **Parameter Description**: Custom image version ID.
    **Value Range**: N/A.
  --engine.worker_group_config.[N].memory
    optional    integer    body    **Parameter Description**: General compute memory size, in MB.
    **Constraints**: N/A.
    **Value Range**: Greater than or equal to 0.
    **Default Value**: N/A.
  --engine.worker_group_config.[N].npu
    optional    number    body    **Parameter Description**: NPU card count.
    **Constraints**: Currently only supports integers.
    **Value Range**: Greater than or equal to 0.
    **Default Value**: N/A.
  --lts_config.enable
    optional    boolean    body    **Parameter Description**: Whether to enable LTS logs.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enabled.
      - false: Not enabled.
    **Default Value**: false。
  --lts_config.lts_group_id
    optional    string    body    **Parameter Description**: LTS log group ID.
    **Constraints**: Needs to be configured when enable is true.
    **Value Range**: Length is 1-36 characters, supports English letters, numbers and hyphens.
    **Default Value**: N/A.
  --lts_config.lts_stream_id
    optional    string    body    **Parameter Description**: LTS log stream ID.
    **Constraints**: Needs to be configured when enable is true.
    **Value Range**: Length is 1-36 characters, supports English letters, numbers and hyphens.
    **Default Value**: N/A.
  --prometheus_config.aom_prometheus_id
    optional    string    body    **Parameter Description**: AOM Prometheus instance ID.
    **Constraints**: N/A.
    **Value Range**: Length is 0-256 characters, supports English letters, numbers, hyphens and underscores.
    **Default Value**: N/A.
  --prometheus_config.enable
    optional    boolean    body    **Parameter Description**: Whether to connect to AOM.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Connect to AOM.
      - false: Do not connect to AOM.
    **Default Value**: false。
  --tags.[N].key
    optional    string    body    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  --tags.[N].value
    optional    string    body    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateV2Endpoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateV2Endpoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "capacity": [
      {
        "maximum_capacity": 1,
        "minimum_capacity": 1,
        "spec_code": "value",
        "type": "value",
        "use_ondemand_resource": true
      }
    ],
    "compute_id": "value",
    "credential": {
      "agency_name": "value"
    },
    "description": "value",
    "display_name": "value",
    "engine": {
      "cluster_config": {
        "aging_time": 1,
        "auto_stop_config": {
          "enabled": true,
          "idle_timeout_minutes": 1
        },
        "driver_resource_spec": {
          "cpu": 1,
          "memory": 1
        },
        "executor_resource_spec": {
          "cpu": 1,
          "max_executor_numbers": 1,
          "memory": 1,
          "min_executor_numbers": 1
        },
        "head_group_spec": {
          "resource": {
            "cpu": 1,
            "gpu": 1,
            "memory": 1,
            "npu": 1,
            "spec_code": "value"
          }
        },
        "max_cluster_concurrent_queries": 1,
        "max_clusters": 1,
        "min_clusters": 1,
        "worker_group_specs": [
          {
            "max_replicas": 1,
            "min_replicas": 1,
            "name": "value",
            "resource": {
              "cpu": 1,
              "gpu": 1,
              "memory": 1,
              "npu": 1,
              "spec_code": "value"
            }
          }
        ]
      },
      "data_infos": [
        {
          "input_path": "value"
        }
      ],
      "expand_cpu_resource": true,
      "flink_config": {
        "{*}": "value"
      },
      "history_server_config": {
        "enabled": true,
        "flow_insight_enabled": true,
        "obs": {
          "agency_name": "value",
          "bucket_name": "value"
        }
      },
      "image": {
        "id": "value",
        "version_id": "value"
      },
      "max_endpoint_concurrent_queries": 1,
      "redis_config": {
        "dcs_id": "value",
        "dew_secret_name": "value",
        "ssl_enable": true,
        "username": "value",
        "vpcep_service_id": "value"
      },
      "scheduling_config": {
        "fifo_tolerance_seconds": 1,
        "max_concurrent_jobs": 1,
        "scheduling_policy": "value"
      },
      "serve_config": {
        "applications": [
          {
            "deployments": [
              {
                "max_ongoing_requests": 1,
                "max_queued_requests": 1,
                "max_replicas_per_node": 1,
                "name": "value",
                "num_replicas": 1,
                "ray_actor_options": {
                  "num_cpus": 1,
                  "num_gpus": 1,
                  "resources": {
                    "{*}": 1
                  }
                }
              }
            ],
            "import_path": "value",
            "name": "value",
            "route_prefix": "value",
            "runtime_env": {
              "env_vars": {
                "{*}": "value"
              },
              "working_dir": "value"
            }
          }
        ]
      },
      "spark_config": {
        "{*}": "value"
      },
      "staging_config": {
        "obs": {
          "agency_name": "value",
          "bucket_name": "value"
        }
      },
      "storages_config": {
        "files": [
          {
            "mount_path": "value",
            "storage_id": "value",
            "storage_name": "value",
            "storage_path": "value"
          }
        ]
      },
      "type": "value",
      "worker_group_config": [
        {
          "cpu": 1,
          "gpu": 1,
          "image": {
            "id": "value",
            "version_id": "value"
          },
          "memory": 1,
          "name": "value",
          "npu": 1,
          "spec_code": "value"
        }
      ]
    },
    "lts_config": {
      "enable": true,
      "lts_group_id": "value",
      "lts_stream_id": "value"
    },
    "name": "value",
    "prometheus_config": {
      "aom_prometheus_id": "value",
      "enable": true
    },
    "resource_type": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateV2Endpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  capacity
    string    **Parameter Description**: Compute resource capacity configuration.
  capacity.maximum_capacity
    integer    **Parameter Description**: Resource count.
    **Constraints**: N/A.
    **Value Range**: 1~10000。
    **Default Value**: N/A.
  capacity.minimum_capacity
    integer    **Parameter Description**: Minimum resource count.
    **Constraints**: N/A.
    **Value Range**: 0-10000, less than or equal to maximum_capacity。
    **Default Value**: N/A.
  capacity.spec_code
    string    **Parameter Description**: Resource specification.
    **Constraints**: Update Endpoint, this parameter cannot be changed, required for reserved resource and hybrid mode endpoints.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  capacity.type
    string    **Parameter Description**: Resource type.
    **Constraints**: N/A.
    **Value Range**: 
      - CPU: CPU resource.
      - GPU: GPU resource.
      - NPU: NPU resource.
    **Default Value**: N/A.
  capacity.use_ondemand_resource
    boolean    **Parameter Description**: Whether capacity uses elastic resources.
    **Constraints**: Update Endpoint, this parameter cannot be changed.
    **Value Range**: 
      - true: Uses elastic resources.
      - false: Does not use elastic resources.
    **Default Value**: false。
  compute_id
    string    -
  create_time
    string    -
  creator
    string    **Parameter Description**: Resource owner information.
  creator.domain_id
    string    **Parameter Description**: Tenant ID.
    **Value Range**: Length is 1-64 characters.
  creator.domain_name
    string    **Parameter Description**: Tenant name.
    **Value Range**: Length is 1-64 characters.
  creator.user_id
    string    **Parameter Description**: User ID.
    **Value Range**: Length is 1-64 characters.
  creator.user_name
    string    **Parameter Description**: User name.
    **Value Range**: Length is 1-64 characters.
  credential
    string    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
  credential.agency_name
    string    **Parameter Description**: Endpoint-level user agency name, used for endpoint storage configuration permission authentication, and as the default agency when running jobs.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters.
    **Default Value**: N/A.
  description
    string    **Parameter Description**: Resource description information.
    **Value Range**: Length is 0-1000 characters, supports Chinese characters, English letters, numbers and special characters.
  display_name
    string    **Parameter Description**: Endpoint display name.
    **Value Range**: Length is 1-63 characters, supports lowercase letters, numbers, hyphens, and Chinese characters.
  engine
    object    **Parameter Description**: Engine configuration.
  error
    string    **Parameter Description**: Text message content returned on failure, including error code and error description.
  error.error_code
    string    **Parameter Description**: Error code when status is failed.
    **Value Range**: Length is0~36characters.
  error.error_msg
    string    **Parameter Description**: Error when status is failed message.
    **Value Range**: Length is 0-1024 characters.
  id
    string    **Parameter Description**: Endpoint ID.
    **Value Range**: Length is 1-36 characters, combination of English letters, numbers and hyphens.
  name
    string    **Parameter Description**: Endpoint name.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
  resource_type
    string    **Parameter Description**: Resource usage mode.
    **Value Range**: 
      - RESERVED: Reserved resources.
      - ONDEMAND: On-demand elastic.
      - HYBRID: Hybrid mode.
  status
    string    **Parameter Description**: Endpoint status.
    **Constraints**: N/A.
    **Value Range**: 
      - CREATING: Creating.
      - RUNNING: Running.
      - CREATE_FAILED: Creation failed.
      - DELETING: Deleting.
      - DELETED: Deleted.
      - UPDATING: Updating.
      - UPDATE_FAILED: Update failed.
      - DELETE_FAILED: Deletion failed.
      - FROZEN：Frozen.
      - TRIAL_ENDED: Trial ended.
      - ON_DEMAND_FROZEN: On-demand frozen.
    **Default Value**: N/A.
  tags
    array    **Parameter Description**: Resource tag list.
  tags.key
    string    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  tags.value
    string    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  update_time
    string    -
  lts_config
    string    **Parameter Description**: LTS (Cloud Log Service) configuration.
  lts_config.enable
    boolean    **Parameter Description**: Whether to enable LTS logs.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Enabled.
      - false: Not enabled.
    **Default Value**: false。
  lts_config.lts_group_id
    string    **Parameter Description**: LTS log group ID.
    **Constraints**: Needs to be configured when enable is true.
    **Value Range**: Length is 1-36 characters, supports English letters, numbers and hyphens.
    **Default Value**: N/A.
  lts_config.lts_stream_id
    string    **Parameter Description**: LTS log stream ID.
    **Constraints**: Needs to be configured when enable is true.
    **Value Range**: Length is 1-36 characters, supports English letters, numbers and hyphens.
    **Default Value**: N/A.
  prometheus_config
    string    **Parameter Description**: AOM access configuration.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  prometheus_config.aom_prometheus_id
    string    **Parameter Description**: AOM Prometheus instance ID.
    **Constraints**: N/A.
    **Value Range**: Length is 0-256 characters, supports English letters, numbers, hyphens and underscores.
    **Default Value**: N/A.
  prometheus_config.enable
    boolean    **Parameter Description**: Whether to connect to AOM.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Connect to AOM.
      - false: Do not connect to AOM.
    **Default Value**: false。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capacity": [
    {
      "maximum_capacity": 1000,
      "minimum_capacity": 0,
      "spec_code": "xxx",
      "type": "CPU",
      "use_ondemand_resource": true
    }
  ],
  "compute_id": "03141229-84cd-4b1b-9733-dd124320c125",
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "creator": {
    "domain_id": "string",
    "domain_name": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "credential": {
    "agency_name": ""
  },
  "description": "This is a test resource",
  "display_name": "endpoint1",
  "engine": {},
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
  "lts_config": {
    "enable": true,
    "lts_group_id": "log-group-001",
    "lts_stream_id": "log-stream-001"
  },
  "name": "endpoint1",
  "prometheus_config": {
    "aom_prometheus_id": "prometheus-001",
    "enable": false
  },
  "resource_type": "RESERVED",
  "status": "string",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ],
  "update_time": "2025-01-10T03:37:12.000+00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
