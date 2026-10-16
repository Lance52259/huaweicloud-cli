# CreateService

将模型部署为服务。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config.[N].instance_count
    required    integer    body    公共参数。模型部署的实例数，当前限制最大实例数为128，如需使用更多的实例数，需提交工单申请。
  --config.[N].model_id
    required    string    body    公共参数。模型ID。通过调用查询AI应用列表接口可以获取。
  --config.[N].specification
    required    string    body    公共参数。资源规格，可通过查询支持的服务部署规格可获取规格列表。当前版本可选modelarts.vm.cpu.2u/modelarts.vm.gpu.pnt004(需申请)/modelarts.vm.ai1.snt3(需申请)/custom(仅支持在部署到专属资源池时使用)，需申请的规格[请提交工单，](tag:hc,hk)由ModelArts运维工程师添加权限。若配置为custom，需同时指定custom_spec参数。
  --infer_type
    required    string    body    推理方式，取值为real-time/batch[/edge](tag:hc,hk)。
    - real-time代表在线服务，将模型部署为一个Web
    Service，并且提供在线的测试UI与监控能力，服务一直保持运行。
    - batch为批量服务，批量服务可对批量数据进行推理，完成数据处理后自动停止。
    - [edge表示边缘服务，通过华为云智能边缘平台，在边缘节点将模型部署为一个Web
    Service，需提前在IEF（智能边缘服务）创建好节点](tag:hc,hk)。
  --service_name
    required    string    body    服务名称，支持1-64位字符[，可包含字母、中文、数字、中划线、下划线](tag:hc,hk)。
  --additional_properties.{*}.log_report_channels.[N].configuration.files.[N].file_pattern
    optional    string    body    **参数解释：**
    日志文件名称。
    **约束限制：**
    只能包含大写字母，小写字母，数字或特殊字符-_*?，不支持.gz .tar .zip后缀类型，长度不能超过 255 个字符。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及。
  --additional_properties.{*}.log_report_channels.[N].configuration.files.[N].log_path
    optional    string    body    **参数解释：**
    日志文件路径。
    **约束限制：**
    1.路径必须以 / 开头，且第一级目录不能使用通配符，只能包含大写字母，小写字母，数字或特殊符号-_/*?，长度不能超过 512 个字符。
    2.最多允许三级目录使用通配符进行匹配。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及。
  --additional_properties.{*}.log_report_channels.[N].configuration.log_group_id
    optional    string    body    **参数解释：**
    日志组ID，用户选择自己已有的日志组，不填时，会自动创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --additional_properties.{*}.log_report_channels.[N].configuration.log_stream_id
    optional    string    body    **参数解释：**
    日志流id，用户选择自己已有的日志组。不填时，会自动创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --additional_properties.{*}.log_report_channels.[N].configuration.status
    optional    string    body    **参数解释：**
    日志服务状态。
    **取值范围：**
    - ON：开启。
    - OFF：关闭。
    **默认取值：**
    ON。
  --additional_properties.{*}.log_report_channels.[N].configuration.type
    optional    string    body    **参数解释：**
    LTS日志类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - STDOUT：容器标准输出
    - EVENT：Kubernetes事件
    - FILE：容器日志文件
    **默认取值：**
    不涉及。
  --additional_properties.{*}.log_report_channels.[N].type
    optional    string    body    日志通道类型（目前支持LTS）。
  --additional_properties.{*}.smn_notification.{*}.events.[N]
    optional    array<integer>    body    事件ID，目前已有事件ID如下：
    - 1：failed
    - 3：running
    - 7：concerning
    - 11：pending
  --additional_properties.{*}.smn_notification.{*}.topic_urn
    optional    string    body    smn主题urn地址。
  --additional_properties.{*}.websocket_upgrade
    optional    boolean    body    服务接口是否升级为WebSocket。部署服务时，默认值为false；更新服务配置时，默认值为上一次设置的值。
    - false：不升级为WebSocket。
    - true：升级为WebSocket。开启后，不支持修改。开启WebSocket时，不支持同时设置“服务流量限制”。
  --cluster_id
    optional    string    body    可选，部署服务时使用的资源池ID。对于rel-time和batch服务类型，为旧版专属资源池ID，配置此参数后，则使用集群的网络配置，vpc_id参数不生效，使用专属资源池部署服务时需确保集群状态正常，若要使用专属资源池，需配置cluster_id或pool_name两个参数中任意一个，且pool_name优先级高于cluster_id，均不配置时则使用共享资源池，当与下方 config中的cluster_id或pool_name同时配置时，优先使用config中的cluster_id及pool_name参数；对于edge服务类型，为边缘资源池ID，使用边缘资源池部署服务时需确保资源池状态正常，当与下方 config中的cluster_id同时配置时，优先使用config中的cluster_id参数。
  --config.[N].additional_properties.{*}.log_volume.[N].host_path
    optional    string    body    主机上要映射的日志路径。
  --config.[N].additional_properties.{*}.log_volume.[N].mount_path
    optional    string    body    容器中的日志路径。
  --config.[N].additional_properties.{*}.max_surge
    optional    number    body    必须大于0，不配置默认值为1。当小于1时，代表滚动升级时增加的实例数的百分比；当大于1时，代表滚动升级时最大扩容的实例数。
  --config.[N].additional_properties.{*}.max_unavailable
    optional    number    body    必须大于0，不配置默认值为0。当小于1时，代表滚动升级时允许缩容的实例数的百分比；当大于1时，代表滚动升级时允许缩容的实例数。
  --config.[N].additional_properties.{*}.persistent_volumes.[N].mount_path
    optional    string    body    存储卷在容器中的挂载路径。如：/tmp。请不要挂载在系统目录下，如“/”、“/var/run”等，会导致容器异常。建议挂载在空目录下，若目录不为空，请确保目录下无影响容器启动的文件，否则文件会被替换，导致容器启动异常，工作负载创建失败。
  --config.[N].additional_properties.{*}.persistent_volumes.[N].name
    optional    string    body    存储卷的名称。
  --config.[N].additional_properties.{*}.persistent_volumes.[N].source_address
    optional    string    body    挂载源路径，挂载为极速文件时为sfs turbo id。
  --config.[N].additional_properties.{*}.persistent_volumes.[N].storage_type
    optional    string    body    挂载类型sfs_turbo极速文件系统挂载。
  --config.[N].additional_properties.{*}.termination_grace_period_seconds
    optional    integer    body    容器优雅停止时间。
  --config.[N].affinity.node_affinity.mode
    optional    string    body    节点亲和的方式，required表示强亲和，服务实例只能调度到指定节点，指定节点不存在则失败。preferred表示弱亲和，服务实例倾向于调度到指定节点，指定节点不满足调度条件，则会调度到其他节点。
  --config.[N].affinity.node_affinity.pool_infos.[N].nodes.[N].name
    optional    string    body    节点名称，实际上对应的是节点的私有ip
  --config.[N].affinity.node_affinity.pool_infos.[N].pool_name
    optional    string    body    集群名称，集群名称必须在外层pool_name中
  --config.[N].cluster_id
    optional    string    body    可选，部署服务时使用的资源池ID。对于rel-time和batch服务类型，为旧版专属资源池ID，配置此参数后，则使用集群的网络配置，vpc_id参数不生效，使用专属资源池部署服务时需确保集群状态正常，该参数优先级高于cluster_id，配置该参数时需要同时配置服务层级的cluster_id或pool_name参数，且该参数优先级高于服务层级的cluster_id及pool_name，当config内的cluster_id与pool_name均未配置时，会使用服务层级的cluster_id及pool_name参数，均不配置时则会使用共享资源池；对于edge服务类型，为边缘资源池ID，使用边缘资源池部署服务时需确保资源池状态正常，配置该参数时需要同时配置服务层级的cluster_id参数，且该参数优先级高于服务层级的cluster_id；当该参数未配置时，会使用服务层级的cluster_id参数。
  --config.[N].custom_spec.ascend_a310
    optional    integer    body    Ascend芯片个数，可选，默认不使用，不支持与gpu同时配置。
  --config.[N].custom_spec.cpu
    optional    number    body    CPU核数，支持配置小数，输入值不能小于0.01（最多支持2位小数，小数点后第3位做四舍五入处理）。
  --config.[N].custom_spec.gpu_p4
    optional    number    body    GPU个数，可选，默认不使用，支持配置小数，输入值不能小于0（最多支持2位小数，小数点后第3位做四舍五入处理）。
  --config.[N].custom_spec.memory
    optional    integer    body    内存，单位为MB，仅支持整数。
  --config.[N].deploy_timeout_in_seconds
    optional    integer    body    单个模型实例部署的超时时间。
  --config.[N].dest_path
    optional    string    body    batch服务类型必选。批量任务输出结果的OBS路径。
  --config.[N].envs.{*}
    optional    string    body    公共参数。运行模型需要的环境变量键值对，可选填，默认为空。
  --config.[N].mapping_rule
    optional    object    body    batch服务类型可选。输入参数与csv数据的映射关系，仅当mapping_type为csv时需要填写。映射规则与模型配置文件config.json中输入参数的定义方式相似，只需要在每一个基本类型（string/number/integer/boolean）的参数下配置index参数，指定使用csv数据中对应索引下标的数据作为此参数的值去发送推理请求，csv数据必须以英文半角逗号分隔，index从0开始计数，特殊地，当index为-1时忽略此参数。具体可参考创建批量服务的样例。
  --config.[N].mapping_type
    optional    string    body    batch服务类型必选。输入数据的映射类型，可选file或csv。
    - 选择file时，指每个推理请求对应到输入数据目录下的一个文件，当使用此方式时，此模型对应req_uri只能有一个输入参数且此参数的类型是file。
    - 选择csv时，指每个推理请求对应到csv里的一行数据，当使用此方式时，输入数据目录下的文件只能以.csv为后缀，且需配置mapping_rule参数，以表达推理请求体中各个参数对应到csv的索引。
  --config.[N].nodes.[N]
    optional    array<string>    body    edge服务类型可选。边缘节点ID数组，节点ID为IEF（智能边缘平台）的边缘节点ID，在IEF上创建边缘节点后可得到。
  --config.[N].pool_name
    optional    string    body    real-time和batch服务类型可选。部署服务时使用的AI专属资源池弹性集群的资源池ID，使用专属资源池部署服务时需确保集群状态正常；该参数优先级高于cluster_id，配置该参数时需要同时配置服务层级的cluster_id或pool_name参数，且该参数优先级高于服务层级的cluster_id及pool_name；当config内的cluster_id与pool_name均未配置时，会使用服务层级的cluster_id及pool_name参数，均不配置时则会使用共享资源池。
  --config.[N].req_uri
    optional    string    body    batch服务类型必选。批量任务中调用的推理接口，即模型镜像中暴露的REST接口，需要从模型的config.json文件中选取一个api路径用于此次推理；如使用ModelArts提供的预置推理镜像，则此接口为/。
  --config.[N].src_path
    optional    string    body    batch服务类型必选。批量任务输入数据的OBS路径。
  --config.[N].src_type
    optional    string    body    batch服务类型必选。数据来源类型，可选填ManifestFile；默认为空，表示只读取src_path目录下的文件；当取值为ManifestFile时，src_path必须为具体的manifest路径，在manifest文件中可指定多个数据路径（参考推理manifest规范）。
  --config.[N].weight
    optional    integer    body    real-time类型必选。权重百分比，分配到此模型的流量权重，仅当infer_type为real-time时需要配置，多个权重相加必须等于100；当在一个在线服务中同时配置了多个模型版本且设置不同的流量权重比例时，持续地访问此服务的预测接口，ModelArts会按此权重比例将预测请求转发到对应的模型版本实例。
  --description
    optional    string    body    服务描述，默认为空，不超过100个字符，不能包含!<>+&"'符号。
  --pool_name
    optional    string    body    real-time和batch服务类型可选。部署服务时使用的AI专属资源池弹性集群的资源池ID；使用专属资源池部署服务时需确保集群状态正常；当与下方 config中的cluster_id或pool_name同时配置时，优先使用config中的cluster_id及pool_name参数；若要使用专属资源池，需配置cluster_id或pool_name两个参数中任意一个，且pool_name优先级高于cluster_id，均不配置时则使用共享资源池。
  --schedule.[N].duration
    optional    integer    body    对应时间单位的数值，比如2小时后停止，则time_unit填HOURS，duration填2。
  --schedule.[N].time_unit
    optional    string    body    调度时间单位，可选DAYS/HOURS/MINUTES。
  --schedule.[N].type
    optional    string    body    调度类型，当前仅支持取值为stop，即运行指定时间后自动停止。
  --security_group_id
    optional    string    body    安全组，默认为空，当配置了vpc_id则此参数必填。安全组起着虚拟防火墙的作用，为服务实例提供安全的网络访问控制策略。安全组须包含至少一条入方向规则，对协议为TCP、源地址为0.0.0.0/0、端口为8080的请求放行。
  --subnet_network_id
    optional    string    body    子网的网络ID，默认为空，当配置了vpc_id则此参数必填。需填写虚拟私有云控制台子网详情中显示的“网络ID”。通过子网可提供与其他网络隔离的、可以独享的网络资源。
  --vpc_id
    optional    string    body    在线服务实例部署的虚拟私有云ID，默认为空，此时ModelArts会为每个用户分配一个专属的VPC，用户之间隔离；如需要在服务实例中访问名下VPC内的其他服务组件，则可配置此参数为对应VPC的ID。VPC一旦配置，不支持修改。当vpc_id与cluster_id一同配置时，只有专属资源池参数生效。
  --workspace_id
    optional    string    body    服务所属的工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

1. 执行 `hcloud ModelArts CreateService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "additional_properties": {
      "{*}": {
        "log_report_channels": [
          {
            "configuration": {
              "files": [
                {
                  "file_pattern": "value",
                  "log_path": "value"
                }
              ],
              "log_group_id": "value",
              "log_stream_id": "value",
              "status": "value",
              "type": "value"
            },
            "type": "value"
          }
        ],
        "smn_notification": {
          "{*}": {
            "events": [
              {}
            ],
            "topic_urn": "value"
          }
        },
        "websocket_upgrade": true
      }
    },
    "cluster_id": "value",
    "config": [
      {
        "additional_properties": {
          "{*}": {
            "log_volume": [
              {
                "host_path": "value",
                "mount_path": "value"
              }
            ],
            "max_surge": 1,
            "max_unavailable": 1,
            "persistent_volumes": [
              {
                "mount_path": "value",
                "name": "value",
                "source_address": "value",
                "storage_type": "value"
              }
            ],
            "termination_grace_period_seconds": 1
          }
        },
        "affinity": {
          "node_affinity": {
            "mode": "value",
            "pool_infos": [
              {
                "nodes": [
                  {
                    "name": "value"
                  }
                ],
                "pool_name": "value"
              }
            ]
          }
        },
        "cluster_id": "value",
        "custom_spec": {
          "ascend_a310": 1,
          "cpu": 1,
          "gpu_p4": 1,
          "memory": 1
        },
        "deploy_timeout_in_seconds": 1,
        "dest_path": "value",
        "envs": {
          "{*}": "value"
        },
        "instance_count": 1,
        "mapping_rule": "value",
        "mapping_type": "value",
        "model_id": "value",
        "nodes": [
          {}
        ],
        "pool_name": "value",
        "req_uri": "value",
        "specification": "value",
        "src_path": "value",
        "src_type": "value",
        "weight": 1
      }
    ],
    "description": "value",
    "infer_type": "value",
    "pool_name": "value",
    "schedule": [
      {
        "duration": 1,
        "time_unit": "value",
        "type": "value"
      }
    ],
    "security_group_id": "value",
    "service_name": "value",
    "subnet_network_id": "value",
    "vpc_id": "value",
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_id
    string    服务id。
  resource_ids.[N]
    array<string>    资源id数组，服务对应的模型生成的资源ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_ids": [
    "INF-f878991839647358@1598319442708"
  ],
  "service_id": "10eb0091-887f-4839-9929-cbc884f1e20e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
