# ShowService

查询模型服务详情，根据服务ID查询服务详情。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/{{service_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务ID，在创建服务时即可在返回体中获取，也可通过查询服务列表接口获取当前用户拥有的服务，其中service_id字段即为服务ID。
```

## 请求示例

```bash
hcloud ModelArts ShowService --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_id
    string    服务ID。
  service_name
    string    服务名称。
  description
    string    服务描述。
  tenant
    string    服务归属租户。
  project
    string    服务归属项目。
  owner
    string    服务归属用户。
  publish_at
    number    服务最新的发布时间，距“1970.1.1 0:0:0 UTC”的毫秒数。
  infer_type
    string    推理方式，取值包含：
    - real-time：在线服务
    - batch：批量服务
    - [edge: 边缘服务](tag:hc,hk)
  workspace_id
    string    工作空间ID。
  cluster_id
    string    在线/批量服务使用的专属资源池ID或边缘服务使用的边缘资源池ID，仅当配置专属资源池或边缘资源池时返回。
  vpc_id
    string    在线服务实例所在的虚拟私有云ID，服务自定义网络配置时返回。
  subnet_network_id
    string    在线服务实例所在的子网的网络ID，服务自定义网络配置时返回。
  security_group_id
    string    在线服务实例所在的安全组，服务自定义网络配置时返回。
  status
    string    服务状态，取值包含：
    - running：运行中，服务正常运行。
    - deploying：部署中，服务正在部署，包含打镜像和调度资源部署。
    - concerning：告警，后端实例部分存在异常。
    - failed：失败，服务部署失败，失败原因可以看事件和日志标签页。
    - stopped：停止。
    - finished：只有批量服务会有这个状态，表示运行完成。
    - stopping: 停止中。
    - deleting: 删除中。
    - pending: 待启动，仅在线有这个状态。
    - waiting: 资源排队中，仅在线服务有这个状态。
  progress
    integer    部署进度，当状态是deploying时返回。
  error_msg
    string    错误信息，当status为failed时，返回这个信息注明失败原因。
  config.[N].model_version
    string    模型版本。
  config.[N].finished_time
    number    任务完成时间，距“1970.1.1 0:0:0 UTC”的毫秒数；任务未结束时不返回。
  config.[N].custom_spec.gpu_p4
    number    GPU个数，可选，默认不使用，支持配置小数，输入值不能小于0（最多支持2位小数，小数点后第3位做四舍五入处理）。
  config.[N].custom_spec.memory
    integer    内存，单位为MB，仅支持整数。
  config.[N].custom_spec.cpu
    number    CPU核数，支持配置小数，输入值不能小于0.01（最多支持2位小数，小数点后第3位做四舍五入处理）。
  config.[N].custom_spec.ascend_a310
    integer    Ascend芯片个数，可选，默认不使用，不支持与gpu同时配置。
  config.[N].envs.{*}
    string    运行模型需要的环境变量键值对。
  config.[N].specification
    string    资源规格，例如：modelarts.vm.cpu.2u/modelarts.vm.gpu.pnt004/modelarts.vm.ai1.snt3等。特别的，当取值为custom时，代表使用自定义规格，与custom_spec字段配套。
  config.[N].weight
    integer    权重，分配到此模型的流量权重。
  config.[N].source_type
    string    模型来源，当模型是由自动学习产生时返回此字段，取值为auto。
  config.[N].model_id
    string    模型ID。
  config.[N].src_path
    string    批量任务输入数据的OBS路径，例如：“https://xxx.obs.myhwclouds.com/image/”。
  config.[N].req_uri
    string    批量任务中调用的推理路径，例如：“/”。
  config.[N].mapping_type
    string    输入数据的映射类型，取值为file或csv。
  config.[N].start_time
    number    任务启动时间，距“1970.1.1 0:0:0 UTC”的毫秒数；任务未开始时不返回。
  config.[N].cluster_id
    string    服务实例使用的专属资源池或边缘资源池ID，仅当配置专属资源池或边缘资源池时返回。
  config.[N].nodes.[N].memory
    integer    内存数(MB)。
  config.[N].nodes.[N].os_version
    string    节点操作系统版本。
  config.[N].nodes.[N].cpu
    integer    CPU核心数。
  config.[N].nodes.[N].created_at
    string    创建时间，格式为YYYY-MM-DDThh:mm:ss，UTC时间。
  config.[N].nodes.[N].description
    string    节点描述信息。
  config.[N].nodes.[N].message
    string    当instance_status为failed或者是notReady时的解释原因。
  config.[N].nodes.[N].predict_url
    string    在该节点的预测URL。
  config.[N].nodes.[N].enable_gpu
    boolean    是否开启GPU。
  config.[N].nodes.[N].gpu_num
    integer    gpu个数。
  config.[N].nodes.[N].host_ips.[N]
    array<string>    节点主机IP。
  config.[N].nodes.[N].updated_at
    string    更新时间，格式为YYYY-MM-DDThh:mm:ss，UTC时间。
  config.[N].nodes.[N].node_label
    string    节点标签。
  config.[N].nodes.[N].os_type
    string    节点操作系统类型。
  config.[N].nodes.[N].name
    string    边缘节点名称。
  config.[N].nodes.[N].os_name
    string    节点操作系统名称。
  config.[N].nodes.[N].arch
    string    节点架构。
  config.[N].nodes.[N].id
    string    边缘节点ID。
  config.[N].nodes.[N].instance_status
    string    模型实例在该节点的运行状态，取值为：
    - running：运行中。
    - stopped：已停止。
    - notReady：未就绪。
    - failed：运行失败。
  config.[N].nodes.[N].state
    string    主机状态，取值为RUNNING/FAIL/UNCONNECTED，表示运行中/故障/未连接。
  config.[N].nodes.[N].deployment_num
    integer    部署在该节点上的应用实例个数。
  config.[N].nodes.[N].host_name
    string    节点主机名。
  config.[N].mapping_rule
    object    输入参数与csv数据的映射关系，仅当mapping_type为csv时会返回。
  config.[N].model_name
    string    模型名称。
  config.[N].src_type
    string    数据来源类型，仅当指定为ManifestFile时返回。
  config.[N].dest_path
    string    批量任务输出结果的OBS路径。例如：“https://xxx.obs.myhwclouds.com/res/”。
  config.[N].instance_count
    integer    模型部署的实例数。
  config.[N].status
    string    服务状态，取值包含：
    - running：运行中，服务正常运行。
    - deploying：部署中，服务正在部署，包含打镜像和调度资源部署。
    - concerning：告警，后端实例部分存在异常。
    - failed：失败，服务部署失败，失败原因可以看事件和日志标签页。
    - stopped：停止。
    - finished：只有批量服务会有这个状态，表示运行完成。
  config.[N].scaling
    boolean    是否启用弹性伸缩。
  config.[N].support_debug
    boolean    模型是否支持在线调试。
  config.[N].additional_properties.{*}
    string    模型部署附加属性。
  config.[N].pool_name
    string    服务实例使用的AI专属资源池弹性集群的资源池ID，仅当配置专属资源池时返回。
  config.[N].affinity.node_affinity.mode
    string    节点亲和的方式，required表示强亲和，服务实例只能调度到指定节点，指定节点不存在则失败。preferred表示弱亲和，服务实例倾向于调度到指定节点，指定节点不满足调度条件，则会调度到其他节点。
  config.[N].affinity.node_affinity.pool_infos.[N].pool_name
    string    集群名称，集群名称必须在外层pool_name中
  config.[N].affinity.node_affinity.pool_infos.[N].nodes.[N].name
    string    节点名称，实际上对应的是节点的私有ip
  access_address
    string    推理请求的访问地址，当infer_type为real-time时会返回此值。
  bind_access_address
    string    自定义域名的推理请求地址，绑定域名后会返回此值。
  invocation_times
    number    服务的总调用次数。
  failed_times
    number    服务调用失败次数。
  is_shared
    boolean    是否是订阅的服务。
  shared_count
    number    订阅的服务数。
  schedule.[N].duration
    integer    对应时间单位的数值，比如2小时后停止，则time_unit填HOURS，duration填2。
  schedule.[N].time_unit
    string    调度时间单位，可选DAYS/HOURS/MINUTES。
  schedule.[N].type
    string    调度类型，当前仅支持取值为stop，即运行指定时间后自动停止。
  update_time
    number    服务当前运行所用配置的更新时间，距“1970.1.1 0:0:0 UTC”的毫秒数。
  debug_url
    string    在线服务在线调试地址，只有当模型支持在线调试且只有一个实例的时候会存在。
  due_time
    number    在线服务自动停止时间，距“1970.1.1 0:0:0 UTC”的毫秒数，未配置自动停止则不返回。
  operation_time
    number    当前请求的操作时间。
  transition_at
    number    服务状态转化时间。
  is_free
    boolean    服务是否是免费规格类型。
  additional_properties.{*}
    string    服务附加属性。
  pool_name
    string    在线/批量服务使用的AI专属资源池弹性集群的资源池ID，仅当配置专属资源池时返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_address": "https://xxxxx.apigw.xxxxx.com/v1/infers/088458d9-5755-4110-97d8-1d21065ea10b/f76f20ba-78f5-44e8-893a-37c8c600c02f",
  "additional_properties": {},
  "cluster_id": "088458d9-5755-4110-97d8-1d21065ea10b",
  "config": [
    {
      "additional_properties": {},
      "custom_spec": {},
      "envs": {},
      "instance_count": 1,
      "model_id": "044ebf3d-8bf4-48df-bf40-bad0e664c1e2",
      "model_name": "jar-model",
      "model_version": "1.0.1",
      "scaling": false,
      "specification": "custom",
      "status": "notReady",
      "support_debug": false,
      "weight": 100
    }
  ],
  "failed_times": 0,
  "infer_type": "real-time",
  "invocation_times": 0,
  "is_free": false,
  "is_shared": false,
  "operation_time": 1586249085447,
  "owner": "xxxxx",
  "progress": 100,
  "project": "xxxxx",
  "publish_at": 1585809231902,
  "service_id": "f76f20ba-78f5-44e8-893a-37c8c600c02f",
  "service_name": "service-demo",
  "shared_count": 0,
  "status": "running",
  "tenant": "xxxxx",
  "transition_at": 1585809231902,
  "update_time": 1585809358259,
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
