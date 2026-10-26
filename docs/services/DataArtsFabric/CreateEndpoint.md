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
  --config.ray_service_config
    optional    object    body    -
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
        "cache_ins_id": "value",
        "mnt_path": "value"
      }
    ],
    "cap": {
      "cap_id": "value",
      "version_id": "value"
    },
    "config": {
      "ray_service_config": {
        "agency_config": {
          "agency_name": "value",
          "enable_agency": true
        },
        "api_config": {
          "backend_timeout": 1,
          "enable_independent_api": true
        },
        "data_infos": [
          {
            "input_path": "value"
          }
        ],
        "log_config": {
          "lts": {
            "enabled": true,
            "log_group_id": "value",
            "log_stream_id": "value"
          }
        },
        "oidc_config": {
          "client_id": "value",
          "enable_oidc": true,
          "namespace": "value"
        },
        "ray_cluster_config": {
          "enable_custom": true,
          "head_group_spec": {
            "limits": {
              "cpu_resource": 1,
              "memory_resource": 1,
              "npu_resource": 1,
              "spec_code": "value"
            },
            "requests": {
              "cpu_resource": 1,
              "memory_resource": 1,
              "npu_resource": 1,
              "spec_code": "value"
            }
          },
          "worker_group_specs": [
            {
              "limits": {
                "cpu_resource": 1,
                "memory_resource": 1,
                "npu_resource": 1,
                "spec_code": "value"
              },
              "max_replicas": 1,
              "min_replicas": 1,
              "name": "value",
              "requests": {
                "cpu_resource": 1,
                "memory_resource": 1,
                "npu_resource": 1,
                "spec_code": "value"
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
                    "downscale_delay_s": 1,
                    "initial_replicas": 1,
                    "max_replicas": 1,
                    "min_replicas": 1,
                    "target_ongoing_requests": 1,
                    "upscale_delay_s": 1
                  },
                  "max_ongoing_requests": 1,
                  "max_queued_requests": 1,
                  "max_replicas_per_node": 1,
                  "name": "value",
                  "num_replicas": 1,
                  "ray_actor_options": {
                    "memory": 1,
                    "num_cpus": 1,
                    "resources": "value"
                  },
                  "user_config": "value"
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
        }
      }
    },
    "custom_image_id": "value",
    "description": "value",
    "name": "value",
    "public_access": true,
    "ray_resource": {
      "head_node_resource": {
        "spec_code": "value"
      },
      "work_node_resources": [
        {
          "name": "value",
          "resource": {
            "max": 1,
            "min": 1,
            "spec_code": "value"
          }
        }
      ]
    },
    "reserved_resource": {
      "apu": {
        "max_num": 1,
        "spec_code": "value",
        "warm_up_num": 1
      },
      "dpu": {
        "max_num": 1,
        "spec_code": "value",
        "warm_up_num": 1
      },
      "mu": {
        "max": 1,
        "min": 1,
        "spec_code": "value"
      }
    },
    "type": "value"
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


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
