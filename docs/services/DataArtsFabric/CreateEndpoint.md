# CreateEndpoint

创建Endpoint

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --name
    required    string    body    一个Endpoint名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  --type
    required    string    body    **参数解释**：Endpoint的类型。
    **约束限制**：不涉及。
    **取值范围**：
      - service：Service EP，代表一个可接收Service请求资源组；
      - ray：RayCluter on k8s的EP，代表一个Ray集群；
      - inference：推理的EP，代表一个推理函数实例；
      - job：Job EP，代表一个可接收Job请求资源组；
      - ray_service：RayService on k8s的EP，代表一个RayService。
      - sql：SQL EP，代表一个可接收SQL请求资源组。
      - container_job：容器类型job的EP，代表一个可接收容器类型Job请求的资源组。
      - notebook：Notebook EP，代表一个notebook运行资源组。
    **默认取值**：不涉及。
  --cache_list.[N].cache_ins_id
    optional    string    body    **参数解释**：分布式缓存id。
    **约束限制**：不涉及。
    **取值范围**：已创建的分布式缓存资源id。
    **默认取值**：不涉及。
  --cache_list.[N].mnt_path
    optional    string    body    **参数解释**：挂载路径。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --cap.cap_id
    optional    string    body    CapId，32~36位的英文、数字、短横组合
  --cap.version_id
    optional    string    body    CapVersionId，32~36位的英文、数字、短横组合
  --config.ray_service_config.agency_config.agency_name
    optional    string    body    - **参数解释**：授予Ray Service的委托名称。
    - **约束限制**：不超过64位。
    - **取值范围**：不涉及。
    - **默认取值**：null。
  --config.ray_service_config.agency_config.enable_agency
    optional    boolean    body    - **参数解释**：是否开启Ray Service委托授权功能。
    - **约束限制**：不涉及。
    - **取值范围**：开启true，关闭false。
    - **默认取值**：false。
  --config.ray_service_config.api_config.backend_timeout
    optional    integer    body    - **参数解释**：Ray Service独立Api设置的接口超时时间。
    - **约束限制**：不涉及。
    - **取值范围**：[0,600000]。
    - **默认取值**：60000。
  --config.ray_service_config.api_config.enable_independent_api
    optional    boolean    body    - **参数解释**：是否开启Ray Service独立Api功能。
    - **约束限制**：不涉及。
    - **取值范围**：开启true，关闭false。
    - **默认取值**：false。
  --config.ray_service_config.data_infos.[N].input_path
    optional    string    body    **参数解释**：地址。
    **约束限制**：不涉及。
    **取值范围**：长度[4,1024]。
    **默认取值**：不涉及。
  --config.ray_service_config.data_infos.[N].input_path
    optional    string    body    输入路径
  --config.ray_service_config.log_config.lts.enabled
    optional    boolean    body    **参数解释**：是否开启RayService日志转储到LTS。
    **约束限制**：不涉及。
    **取值范围**：true，false。
    **默认取值**：false。
  --config.ray_service_config.log_config.lts.log_group_id
    optional    string    body    **参数解释**：RayService日志转储到的LTS日志组id。
    **约束限制**：需要是已经存在的LTS日志组id。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --config.ray_service_config.log_config.lts.log_stream_id
    optional    string    body    **参数解释**：RayService日志转储到的LTS日志流id。
    **约束限制**：需要是已经存在的LTS日志流id。
    **取值范围**：不涉及。
    **默认取值**：不涉及
  --config.ray_service_config.oidc_config.client_id
    optional    string    body    - **参数解释**：客户端ID。
    - **约束限制**：不涉及。
    - **取值范围**：长度为[1,64]的字母、数字、下划线(_)、中划线(-)、点(.)的组合。
    - **默认取值**：null。
  --config.ray_service_config.oidc_config.enable_oidc
    optional    boolean    body    - **参数解释**：是否开启oidc功能。
    - **约束限制**：不涉及。
    - **取值范围**：开启true，关闭false。
    - **默认取值**：false。
  --config.ray_service_config.oidc_config.namespace
    optional    string    body    - **参数解释**：RayService命名空间。
    - **约束限制**：不涉及。
    - **取值范围**：长度为16位，均为ray-svc-xxx格式。
    - **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.enable_custom
    optional    boolean    body    **参数解释**：是否开启资源自定义。
    **约束限制**：不涉及。
    **取值范围**：开启true，关闭false。
    **默认取值**：false。
  --config.ray_service_config.ray_cluster_config.head_group_spec.limits.cpu_resource
    optional    integer    body    **参数解释**：cpu核数量。
    **约束限制**：不涉及。
    **取值范围**：[0,192]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.head_group_spec.limits.memory_resource
    optional    integer    body    **参数解释**：内存大小。
    **约束限制**：不涉及。
    **取值范围**：[0,1536]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.head_group_spec.limits.npu_resource
    optional    integer    body    **参数解释**：昇腾卡数量。
    **约束限制**：不涉及。
    **取值范围**：[0,8]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.head_group_spec.limits.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --config.ray_service_config.ray_cluster_config.head_group_spec.requests.cpu_resource
    optional    integer    body    **参数解释**：cpu核数量。
    **约束限制**：不涉及。
    **取值范围**：[0,192]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.head_group_spec.requests.memory_resource
    optional    integer    body    **参数解释**：内存大小。
    **约束限制**：不涉及。
    **取值范围**：[0,1536]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.head_group_spec.requests.npu_resource
    optional    integer    body    **参数解释**：昇腾卡数量。
    **约束限制**：不涉及。
    **取值范围**：[0,8]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.head_group_spec.requests.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits
    optional    string    body    **参数解释**：资源限制。
    **约束限制**：不涉及。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits.cpu_resource
    optional    integer    body    **参数解释**：cpu核数量。
    **约束限制**：不涉及。
    **取值范围**：[0,192]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits.memory_resource
    optional    integer    body    **参数解释**：内存大小。
    **约束限制**：不涉及。
    **取值范围**：[0,1536]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits.npu_resource
    optional    integer    body    **参数解释**：昇腾卡数量。
    **约束限制**：不涉及。
    **取值范围**：[0,8]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].max_replicas
    optional    integer    body    **参数解释**：最大副本数。
    **约束限制**：不涉及。
    **取值范围**：[1,10000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].min_replicas
    optional    integer    body    **参数解释**：最小副本数。
    **约束限制**：不涉及。
    **取值范围**：[0,10000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].name
    optional    string    body    **参数解释**：名称。
    **约束限制**：不涉及。
    **取值范围**：长度[0,128]字母、数字、下划线(_)、中划线(-)的组合。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests
    optional    string    body    **参数解释**：最小资源数。
    **约束限制**：不涉及。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests.cpu_resource
    optional    integer    body    **参数解释**：cpu核数量。
    **约束限制**：不涉及。
    **取值范围**：[0,192]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests.memory_resource
    optional    integer    body    **参数解释**：内存大小。
    **约束限制**：不涉及。
    **取值范围**：[0,1536]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests.npu_resource
    optional    integer    body    **参数解释**：昇腾卡数量。
    **约束限制**：不涉及。
    **取值范围**：[0,8]。
    **默认取值**：null。
  --config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.downscale_delay_s
    optional    integer    body    **参数解释**：缩容之前的等待时间。
    **约束限制**：不涉及。
    **取值范围**：[0,86400]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.initial_replicas
    optional    integer    body    **参数解释**：初始副本数。
    **约束限制**：不涉及。
    **取值范围**：[0,1000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.max_replicas
    optional    integer    body    **参数解释**：最大副本数。
    **约束限制**：不涉及。
    **取值范围**：[0,1000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.min_replicas
    optional    integer    body    **参数解释**：最小副本数。
    **约束限制**：不涉及。
    **取值范围**：[0,1000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.target_ongoing_requests
    optional    integer    body    **参数解释**：每个副本单位时间能提供的平均请求数。
    **约束限制**：不涉及。
    **取值范围**：[1,1000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.upscale_delay_s
    optional    integer    body    **参数解释**：扩容之前的等待时间。
    **约束限制**：不涉及。
    **取值范围**：[0,86400]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].max_ongoing_requests
    optional    integer    body    **参数解释**：每个副本可接受的最大并发请求数。
    **约束限制**：不涉及。
    **取值范围**：[1,100000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].max_queued_requests
    optional    integer    body    **参数解释**：deployment可接受的排队的最大请求数。-1时表示无限制。
    **约束限制**：不涉及。
    **取值范围**：[-1,100000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].max_replicas_per_node
    optional    integer    body    **参数解释**：每个节点允许的最大副本数。
    **约束限制**：不涉及。
    **取值范围**：[1,100]。
    **默认取值**：1。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].name
    optional    string    body    名称
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].name
    optional    string    body    **参数解释**：Deployment的名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的中文、字母、数字、下划线、中划线、半角句号（.）、空格的组合。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].num_replicas
    optional    integer    body    **参数解释**：副本数量。
    **约束限制**：不涉及。
    **取值范围**：[0,1000]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].ray_actor_options.memory
    optional    number    body    **参数解释**：内存数量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].ray_actor_options.num_cpus
    optional    number    body    **参数解释**：CPU数量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].ray_actor_options.resources
    optional    string    body    **参数解释**：资源配置。
    **约束限制**：不涉及。
    **取值范围**：长度[0,1024]。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].user_config
    optional    object    body    **参数解释**：用户自定义配置。
    **约束限制**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].import_path
    optional    string    body    **参数解释**：输入路径。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].name
    optional    string    body    **参数解释**：Application的名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的中文、字母、数字、下划线、中划线、半角句号（.）、空格的组合。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].route_prefix
    optional    string    body    **参数解释**：路由前缀。
    **约束限制**：要求在RayServe中具有唯一性，不能跟其他的Application的前缀重复。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].runtime_env.env_vars.{*}
    optional    string    body    **参数解释**：要设置的环境变量。
    **约束限制**：不涉及。
  --config.ray_service_config.ray_serve_config.applications.[N].runtime_env.working_dir
    optional    string    body    **参数解释**：代码将在其中运行的工作目录。
    **约束限制**：必须是远程URI，如s3或本地路径。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --custom_image_id
    optional    string    body    自定义镜像ID
  --description
    optional    string    body    描述信息
  --public_access
    optional    boolean    body    **参数解释**：是否开启公网访问。
    **约束限制**：不涉及。
    **取值范围**：开启true，关闭false。
    **默认取值**：false。
  --ray_resource.head_node_resource.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --ray_resource.work_node_resources.[N].name
    optional    string    body    资源配置名称
  --ray_resource.work_node_resources.[N].resource.max
    optional    integer    body    最大数
  --ray_resource.work_node_resources.[N].resource.min
    optional    integer    body    最小数
  --ray_resource.work_node_resources.[N].resource.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --reserved_resource.apu.max_num
    optional    integer    body    最大资源量，不填默认为预热资源量，即不使用弹性资源
  --reserved_resource.apu.spec_code
    optional    string    body    资源规格编码,从查询规格列表ListSpecs接口获取
  --reserved_resource.apu.warm_up_num
    optional    integer    body    预热资源量
  --reserved_resource.dpu.max_num
    optional    integer    body    最大资源量，不填默认为预热资源量，即不使用弹性资源
  --reserved_resource.dpu.spec_code
    optional    string    body    资源规格编码,从查询规格列表ListSpecs接口获取
  --reserved_resource.dpu.warm_up_num
    optional    integer    body    预热资源量
  --reserved_resource.mu.max
    optional    integer    body    最大数
  --reserved_resource.mu.min
    optional    integer    body    最小数
  --reserved_resource.mu.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric CreateEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric CreateEndpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cache_list": [
      {
        "cache_ins_id": "string",
        "mnt_path": "string"
      }
    ],
    "cap": {
      "cap_id": "0b5633ba2b904511ad514346f4d23d4b",
      "version_id": "0b5633ba2b904511ad514346f4d23d4b"
    },
    "config": {
      "ray_service_config": {
        "agency_config": {
          "agency_name": "csms-agency",
          "enable_agency": true
        },
        "api_config": {
          "backend_timeout": 0,
          "enable_independent_api": true
        },
        "data_infos": [
          {
            "input_path": {}
          }
        ],
        "log_config": {
          "lts": {
            "enabled": true,
            "log_group_id": "string",
            "log_stream_id": "string"
          }
        },
        "oidc_config": {
          "client_id": "client_id",
          "enable_oidc": true,
          "namespace": "ray-svc-abcdefgh"
        },
        "ray_cluster_config": {
          "enable_custom": true,
          "head_group_spec": {
            "limits": {
              "cpu_resource": 0,
              "memory_resource": 0,
              "npu_resource": 0,
              "spec_code": "string"
            },
            "requests": {
              "cpu_resource": 0,
              "memory_resource": 0,
              "npu_resource": 0,
              "spec_code": "string"
            }
          },
          "worker_group_specs": [
            {
              "limits": {
                "cpu_resource": 0,
                "memory_resource": 0,
                "npu_resource": 0,
                "spec_code": "string"
              },
              "max_replicas": 0,
              "min_replicas": 0,
              "name": "string",
              "requests": {
                "cpu_resource": 0,
                "memory_resource": 0,
                "npu_resource": 0,
                "spec_code": "string"
              }
            }
          ]
        },
        "ray_serve_config": {
          "applications": [
            {
              "deployments": [
                {
                  "autoscaling_config": {
                    "downscale_delay_s": 0,
                    "initial_replicas": 0,
                    "max_replicas": 0,
                    "min_replicas": 0,
                    "target_ongoing_requests": 0,
                    "upscale_delay_s": 0
                  },
                  "max_ongoing_requests": 0,
                  "max_queued_requests": 0,
                  "max_replicas_per_node": 0,
                  "name": {},
                  "num_replicas": 0,
                  "ray_actor_options": {
                    "memory": 0,
                    "num_cpus": 0,
                    "resources": "string"
                  },
                  "user_config": {}
                }
              ],
              "import_path": "string",
              "name": "string",
              "route_prefix": "string",
              "runtime_env": {
                "env_vars": {
                  "{*}": "value"
                },
                "working_dir": "string"
              }
            }
          ]
        }
      }
    },
    "custom_image_id": "0b5633ba2b904511ad514346f4d23d4b",
    "description": "description",
    "name": "endpoint1",
    "public_access": true,
    "ray_resource": {
      "head_node_resource": {
        "spec_code": "string"
      },
      "work_node_resources": [
        {
          "name": "cpuGroup1",
          "resource": {
            "max": 0,
            "min": 0,
            "spec_code": "string"
          }
        }
      ]
    },
    "reserved_resource": {
      "apu": {
        "max_num": 100,
        "spec_code": "dpu.d1x",
        "warm_up_num": 1
      },
      "dpu": {
        "max_num": 100,
        "spec_code": "dpu.d1x",
        "warm_up_num": 1
      },
      "mu": {
        "max": 0,
        "min": 0,
        "spec_code": "string"
      }
    },
    "type": "job"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  visibility
    string    可见性：
     - PRIVATE：私有
     - PUBLIC：公共
     默认为PRIVATE
  id
    string    Endpoint Id，32~36位的英文、数字、短横组合。
  name
    string    一个Endpoint名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  type
    string    **参数解释**：Endpoint的类型。
    **约束限制**：不涉及。
    **取值范围**：
      - service：Service EP，代表一个可接收Service请求资源组；
      - ray：RayCluter on k8s的EP，代表一个Ray集群；
      - inference：推理的EP，代表一个推理函数实例；
      - job：Job EP，代表一个可接收Job请求资源组；
      - ray_service：RayService on k8s的EP，代表一个RayService。
      - sql：SQL EP，代表一个可接收SQL请求资源组。
      - container_job：容器类型job的EP，代表一个可接收容器类型Job请求的资源组。
      - notebook：Notebook EP，代表一个notebook运行资源组。
    **默认取值**：不涉及。
  status
    string    状态。可选值如下：
    CREATING：创建中
    RUNNING：运行中
    CREATE_FAILED：创建失败
    DELETING：删除中
    DELETED：已删除
    UPDATING: 更新中
    UPDATE_FAILED:升级失败
    DELETE_FAILED：创建失败
    FROZEN:冻结
    INACTIVE:未开通（公共EP）
  description
    string    描述信息
  create_time
    string    创建时间
  update_time
    string    更新时间
  owner.domain_name
    string    账户名称
  owner.domain_id
    string    账号ID
  owner.user_name
    string    用户名称
  owner.user_id
    string    用户ID
  cap.cap_id
    string    CapId，32~36位的英文、数字、短横组合
  cap.version_id
    string    CapVersionId，32~36位的英文、数字、短横组合
  custom_image_id
    string    - **参数解释**：CustomImageId。
    - **约束限制**：不涉及。
    - **取值范围**：长度为[32,36]的英文字符、数字和中划线(-)的组合。
    - **默认取值**：不涉及。
  reserved_resource.apu.spec_code
    string    资源规格编码,从查询规格列表ListSpecs接口获取
  reserved_resource.apu.warm_up_num
    integer    预热资源量
  reserved_resource.apu.max_num
    integer    最大资源量，不填默认为预热资源量，即不使用弹性资源
  reserved_resource.dpu.spec_code
    string    资源规格编码,从查询规格列表ListSpecs接口获取
  reserved_resource.dpu.warm_up_num
    integer    预热资源量
  reserved_resource.dpu.max_num
    integer    最大资源量，不填默认为预热资源量，即不使用弹性资源
  reserved_resource.mu.spec_code
    string    资源规格，从规格列表查询获取。
  reserved_resource.mu.min
    integer    最小数
  reserved_resource.mu.max
    integer    最大数
  ray_resource.head_group_spec.spec_code
    string    资源规格，从规格列表查询获取。
  ray_resource.worker_group_spec.[N].name
    string    名称
  ray_resource.worker_group_spec.[N].spec_code
    string    资源规格，从规格列表查询获取。
  ray_resource.worker_group_spec.[N].min_replicas
    integer    最小副本数
  ray_resource.worker_group_spec.[N].max_replicas
    integer    最大副本数
  error_code
    string    失败状态时的错误编码
  error_msg
    string    失败状态时的错误信息
  urls.[N].name
    string    Url名称，其中ApiInvoke表示endpoint相关功能restful接口，其他名称的意义可以从cap信息中获取
  urls.[N].address
    string    Url地址
  urls.[N].type
    string    类型，PUBLIC为公网地址，PRIVATE为内网地址
  urls.[N].token
    string    Token
  business_engine_instance_ids.[N]
    array<string>    引擎实例id列表
  tokens_quota
    string    Tokens配额信息。
  tokens_quota.total
    integer    总配额。
  tokens_quota.used
    integer    已使用配额。
  tokens_quota.expire_time
    string    **参数解释**：到期时间。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  runtime_env_type
    string    运行环境
  runtime_env_type
    string    **参数解释**：运行环境。
    **约束限制**：不涉及。
    **取值范围**：
      - RELEASE：表示运行在生产引擎实例环境中；
      - GRAY：表示运行在灰度引擎实例环境中。
    **默认取值**：不涉及。
  config
    string    配置
  config.ray_service_config.ray_serve_config.applications.[N].name
    string    **参数解释**：Application的名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的中文、字母、数字、下划线、中划线、半角句号（.）、空格的组合。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].import_path
    string    **参数解释**：输入路径。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].name
    string    名称
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].name
    string    **参数解释**：Deployment的名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,64]的中文、字母、数字、下划线、中划线、半角句号（.）、空格的组合。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].ray_actor_options.num_cpus
    number    **参数解释**：CPU数量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].ray_actor_options.memory
    number    **参数解释**：内存数量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].ray_actor_options.resources
    string    **参数解释**：资源配置。
    **约束限制**：不涉及。
    **取值范围**：长度[0,1024]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.target_ongoing_requests
    integer    **参数解释**：每个副本单位时间能提供的平均请求数。
    **约束限制**：不涉及。
    **取值范围**：[1,1000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.min_replicas
    integer    **参数解释**：最小副本数。
    **约束限制**：不涉及。
    **取值范围**：[0,1000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.max_replicas
    integer    **参数解释**：最大副本数。
    **约束限制**：不涉及。
    **取值范围**：[0,1000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.initial_replicas
    integer    **参数解释**：初始副本数。
    **约束限制**：不涉及。
    **取值范围**：[0,1000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.upscale_delay_s
    integer    **参数解释**：扩容之前的等待时间。
    **约束限制**：不涉及。
    **取值范围**：[0,86400]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].autoscaling_config.downscale_delay_s
    integer    **参数解释**：缩容之前的等待时间。
    **约束限制**：不涉及。
    **取值范围**：[0,86400]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].num_replicas
    integer    **参数解释**：副本数量。
    **约束限制**：不涉及。
    **取值范围**：[0,1000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].user_config
    object    **参数解释**：用户自定义配置。
    **约束限制**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].max_replicas_per_node
    integer    **参数解释**：每个节点允许的最大副本数。
    **约束限制**：不涉及。
    **取值范围**：[1,100]。
    **默认取值**：1。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].max_ongoing_requests
    integer    **参数解释**：每个副本可接受的最大并发请求数。
    **约束限制**：不涉及。
    **取值范围**：[1,100000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].deployments.[N].max_queued_requests
    integer    **参数解释**：deployment可接受的排队的最大请求数。-1时表示无限制。
    **约束限制**：不涉及。
    **取值范围**：[-1,100000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].runtime_env.working_dir
    string    **参数解释**：代码将在其中运行的工作目录。
    **约束限制**：必须是远程URI，如s3或本地路径。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].runtime_env.env_vars.{*}
    string    **参数解释**：要设置的环境变量。
    **约束限制**：不涉及。
  config.ray_service_config.ray_serve_config.applications.[N].route_prefix
    string    **参数解释**：路由前缀。
    **约束限制**：要求在RayServe中具有唯一性，不能跟其他的Application的前缀重复。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  config.ray_service_config.ray_cluster_config.enable_custom
    boolean    **参数解释**：是否开启资源自定义。
    **约束限制**：不涉及。
    **取值范围**：开启true，关闭false。
    **默认取值**：false。
  config.ray_service_config.ray_cluster_config.head_group_spec.limits.spec_code
    string    资源规格，从规格列表查询获取。
  config.ray_service_config.ray_cluster_config.head_group_spec.limits.cpu_resource
    integer    **参数解释**：cpu核数量。
    **约束限制**：不涉及。
    **取值范围**：[0,192]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.head_group_spec.limits.memory_resource
    integer    **参数解释**：内存大小。
    **约束限制**：不涉及。
    **取值范围**：[0,1536]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.head_group_spec.limits.npu_resource
    integer    **参数解释**：昇腾卡数量。
    **约束限制**：不涉及。
    **取值范围**：[0,8]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.head_group_spec.requests.spec_code
    string    资源规格，从规格列表查询获取。
  config.ray_service_config.ray_cluster_config.head_group_spec.requests.cpu_resource
    integer    **参数解释**：cpu核数量。
    **约束限制**：不涉及。
    **取值范围**：[0,192]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.head_group_spec.requests.memory_resource
    integer    **参数解释**：内存大小。
    **约束限制**：不涉及。
    **取值范围**：[0,1536]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.head_group_spec.requests.npu_resource
    integer    **参数解释**：昇腾卡数量。
    **约束限制**：不涉及。
    **取值范围**：[0,8]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].name
    string    **参数解释**：名称。
    **约束限制**：不涉及。
    **取值范围**：长度[0,128]字母、数字、下划线(_)、中划线(-)的组合。
    **默认取值**：不涉及。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].min_replicas
    integer    **参数解释**：最小副本数。
    **约束限制**：不涉及。
    **取值范围**：[0,10000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].max_replicas
    integer    **参数解释**：最大副本数。
    **约束限制**：不涉及。
    **取值范围**：[1,10000]。
    **默认取值**：不涉及。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits
    string    **参数解释**：资源限制。
    **约束限制**：不涉及。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits.spec_code
    string    资源规格，从规格列表查询获取。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits.cpu_resource
    integer    **参数解释**：cpu核数量。
    **约束限制**：不涉及。
    **取值范围**：[0,192]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits.memory_resource
    integer    **参数解释**：内存大小。
    **约束限制**：不涉及。
    **取值范围**：[0,1536]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].limits.npu_resource
    integer    **参数解释**：昇腾卡数量。
    **约束限制**：不涉及。
    **取值范围**：[0,8]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests
    string    **参数解释**：最小资源数。
    **约束限制**：不涉及。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests.spec_code
    string    资源规格，从规格列表查询获取。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests.cpu_resource
    integer    **参数解释**：cpu核数量。
    **约束限制**：不涉及。
    **取值范围**：[0,192]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests.memory_resource
    integer    **参数解释**：内存大小。
    **约束限制**：不涉及。
    **取值范围**：[0,1536]。
    **默认取值**：null。
  config.ray_service_config.ray_cluster_config.worker_group_specs.[N].requests.npu_resource
    integer    **参数解释**：昇腾卡数量。
    **约束限制**：不涉及。
    **取值范围**：[0,8]。
    **默认取值**：null。
  config.ray_service_config.log_config.lts.enabled
    boolean    **参数解释**：是否开启RayService日志转储到LTS。
    **约束限制**：不涉及。
    **取值范围**：true，false。
    **默认取值**：false。
  config.ray_service_config.log_config.lts.log_group_id
    string    **参数解释**：RayService日志转储到的LTS日志组id。
    **约束限制**：需要是已经存在的LTS日志组id。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  config.ray_service_config.log_config.lts.log_stream_id
    string    **参数解释**：RayService日志转储到的LTS日志流id。
    **约束限制**：需要是已经存在的LTS日志流id。
    **取值范围**：不涉及。
    **默认取值**：不涉及
  config.ray_service_config.oidc_config.enable_oidc
    boolean    - **参数解释**：是否开启oidc功能。
    - **约束限制**：不涉及。
    - **取值范围**：开启true，关闭false。
    - **默认取值**：false。
  config.ray_service_config.oidc_config.client_id
    string    - **参数解释**：客户端ID。
    - **约束限制**：不涉及。
    - **取值范围**：长度为[1,64]的字母、数字、下划线(_)、中划线(-)、点(.)的组合。
    - **默认取值**：null。
  config.ray_service_config.oidc_config.namespace
    string    - **参数解释**：RayService命名空间。
    - **约束限制**：不涉及。
    - **取值范围**：长度为16位，均为ray-svc-xxx格式。
    - **默认取值**：null。
  config.ray_service_config.api_config.enable_independent_api
    boolean    - **参数解释**：是否开启Ray Service独立Api功能。
    - **约束限制**：不涉及。
    - **取值范围**：开启true，关闭false。
    - **默认取值**：false。
  config.ray_service_config.api_config.backend_timeout
    integer    - **参数解释**：Ray Service独立Api设置的接口超时时间。
    - **约束限制**：不涉及。
    - **取值范围**：[0,600000]。
    - **默认取值**：60000。
  config.ray_service_config.agency_config.enable_agency
    boolean    - **参数解释**：是否开启Ray Service委托授权功能。
    - **约束限制**：不涉及。
    - **取值范围**：开启true，关闭false。
    - **默认取值**：false。
  config.ray_service_config.agency_config.agency_name
    string    - **参数解释**：授予Ray Service的委托名称。
    - **约束限制**：不超过64位。
    - **取值范围**：不涉及。
    - **默认取值**：null。
  config.ray_service_config.data_infos.[N]
    array<string>    **参数解释**：数据信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "business_engine_instance_ids": [
    "string"
  ],
  "cap": {
    "cap_id": "0b5633ba2b904511ad514346f4d23d4b",
    "version_id": "0b5633ba2b904511ad514346f4d23d4b"
  },
  "config": {
    "ray_service_config": {
      "agency_config": {
        "agency_name": "csms-agency",
        "enable_agency": true
      },
      "api_config": {
        "backend_timeout": 0,
        "enable_independent_api": true
      },
      "data_infos": [
        {
          "env_var_name": "string",
          "input_path": {},
          "output_path": "OBS://bucket/dir/"
        }
      ],
      "log_config": {
        "lts": {
          "enabled": true,
          "log_group_id": "string",
          "log_stream_id": "string"
        }
      },
      "oidc_config": {
        "client_id": "client_id",
        "enable_oidc": true,
        "namespace": "ray-svc-abcdefgh"
      },
      "ray_cluster_config": {
        "enable_custom": true,
        "head_group_spec": {
          "limits": {
            "cpu_resource": 0,
            "memory_resource": 0,
            "npu_resource": 0,
            "spec_code": "string"
          },
          "requests": {
            "cpu_resource": 0,
            "memory_resource": 0,
            "npu_resource": 0,
            "spec_code": "string"
          }
        },
        "worker_group_specs": [
          {
            "limits": {
              "cpu_resource": 0,
              "memory_resource": 0,
              "npu_resource": 0,
              "spec_code": "string"
            },
            "max_replicas": 0,
            "min_replicas": 0,
            "name": "string",
            "requests": {
              "cpu_resource": 0,
              "memory_resource": 0,
              "npu_resource": 0,
              "spec_code": "string"
            }
          }
        ]
      },
      "ray_serve_config": {
        "applications": [
          {
            "deployments": [
              {
                "autoscaling_config": {
                  "downscale_delay_s": 0,
                  "initial_replicas": 0,
                  "max_replicas": 0,
                  "min_replicas": 0,
                  "target_ongoing_requests": 0,
                  "upscale_delay_s": 0
                },
                "max_ongoing_requests": 0,
                "max_queued_requests": 0,
                "max_replicas_per_node": 0,
                "name": {},
                "num_replicas": 0,
                "ray_actor_options": {
                  "memory": 0,
                  "num_cpus": 0,
                  "resources": "string"
                },
                "user_config": {}
              }
            ],
            "import_path": "string",
            "name": "string",
            "route_prefix": "string",
            "runtime_env": {
              "env_vars": {
                "{*}": "string"
              },
              "working_dir": "string"
            }
          }
        ]
      }
    }
  },
  "create_time": "2023-05-30T12:24:30.401Z",
  "custom_image_id": "0b5633ba2b904511ad514346f4d23d4b",
  "description": "description",
  "error_code": "string",
  "error_msg": "string",
  "id": "0b5633ba2b904511ad514346f4d23d4b",
  "name": "endpoint1",
  "owner": {
    "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
    "domain_name": "string",
    "user_id": "0b5633ba2b904511ad514346f4d23d4b",
    "user_name": "string"
  },
  "ray_resource": {
    "head_group_spec": {
      "spec_code": "string"
    },
    "worker_group_spec": [
      {
        "max_replicas": 0,
        "min_replicas": 0,
        "name": "string",
        "spec_code": "string"
      }
    ]
  },
  "reserved_resource": {
    "apu": {
      "max_num": 100,
      "spec_code": "dpu.d1x",
      "warm_up_num": 1
    },
    "dpu": {
      "max_num": 100,
      "spec_code": "dpu.d1x",
      "warm_up_num": 1
    },
    "mu": {
      "max": 0,
      "min": 0,
      "spec_code": "string"
    }
  },
  "runtime_env_type": {},
  "status": "CREATING",
  "tokens_quota": {
    "expire_time": "string",
    "total": 0,
    "used": 0
  },
  "type": "job",
  "update_time": "2023-05-30T12:24:30.401Z",
  "urls": [
    {
      "address": "string",
      "name": "string",
      "token": "string",
      "type": "PRIVATE"
    }
  ],
  "visibility": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
