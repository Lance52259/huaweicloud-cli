# CreatePool

创建资源池接口用于在系统中创建新的资源池。该接口适用于以下场景：当需要为新业务分配资源、优化资源管理或进行资源隔离时，用户可通过此接口创建新的资源池，用于管理计算、存储、网络等资源。使用该接口的前提条件是用户具有管理员权限，并且系统中具备足够的资源支持新资源池的创建。创建操作完成后，新的资源池将被成功添加到系统中，并处于可用状态，可支持后续的资源分配和管理。若用户无权限、系统资源不足或输入参数有误，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-ModelArts-User-ID
    optional    string    header    **参数解释**：实际的外部租户ID，如果有的话，工作空间鉴权以该ID为准。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --apiVersion
    required    string    body    **参数解释**：API版本。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - v2
    **默认取值**：不涉及。
  --kind
    required    string    body    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - Pool：资源池
    **默认取值**：不涉及。
  --metadata.labels.os.modelarts/name
    required    string    body    **参数解释**：用户指定的资源池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts.pool/scheduler.queue.strategy
    optional    string    body    **参数解释**：资源池的调度算法。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - FIFO：先进先出，默认值
    - Range：遍历调度
    - Step: 阶梯轮询
    - Rank: 分级调度
    **默认取值**：FIFO。
  --metadata.annotations.os.modelarts.pool/scheduler.queue.strategy.config
    optional    string    body    **参数解释**：资源池的调度策略配置。
    **约束限制**：仅当调度策略为Step或Rank时生效。
    **取值范围**：Json字符串，自行配置，示例如下：
    - Step: {"step_config":{"timeout":300}}
    - Rank: {"rank_config":[{"max_priority":3,"min_priority":3,"rank_strategy":"Step","step_config":{"timeout":300}},{"max_priority":2,"min_priority":1,"rank_strategy":"Range"}]}
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/auto.pay
    optional    string    body    **参数解释**：是否自动付费，仅在用户购买包周期资源时生效。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - true：自动付费
    - false：手动付费，默认值
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/auto.renew
    optional    string    body    **参数解释**：是否自动续费。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 0：不自动续费
     - 1：自动续费
    **默认取值**：0。
  --metadata.annotations.os.modelarts/billing.mode
    optional    string    body    **参数解释**：计费模式。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 0：按需计费
    - 1：包周期计费
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/description
    optional    string    body    **参数解释**：资源池的描述信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/order.id
    optional    string    body    **参数解释**：订单id，包周期资源池创建或者计费模式变更的时候该参数必需。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/period.num
    optional    string    body    **参数解释**：包周期订购周期，比如2。当计费模式为包周期时该参数必传。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/period.type
    optional    string    body    **参数解释**：包周期订购类型。当计费模式为包周期时该参数必传。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 2：月
    - 3：年
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/promotion.info
    optional    string    body    **参数解释**：用户在cbc选择的折扣信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/service.console.url
    optional    string    body    **参数解释**：订购订单支付完成后跳转的url地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.labels.os.modelarts/node.prefix
    optional    string    body    **参数解释**：自定义节点名称前缀。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.labels.os.modelarts/workspace.id
    optional    string    body    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)
    **约束限制**：不涉及。
    **取值范围**：未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **默认取值**：不涉及。
  --spec.driver.gpuVersion
    optional    string    body    **参数解释**：资源池默认的GPU驱动版本。物理资源池中包含GPU规格时有效。
    **取值范围**：不涉及。
  --spec.driver.npuVersion
    optional    string    body    **参数解释**：资源池默认的NPU驱动版本。物理资源池中包含NPU规格时有效。
    **取值范围**：不涉及。
  --spec.driver.updateStrategy
    optional    string    body    **参数解释**：资源池驱动升级策略。
    **取值范围**：可选值如下：
    - force：强制升级，立即升级节点驱动，可能影响节点上正在运行的作业。
    - idle：安全升级，待节点上没有作业运行时进行驱动升级。
  --spec.jobFlavors.[N]
    optional    array<string>    body    **参数解释**：资源池支持的作业规格信息列表，内容为作业规格名称。
    **约束限制**：不涉及。
  --spec.network.name
    optional    string    body    **参数解释**：网络名称，即网络详情中的metadata.name字段的值。用户接口通过指定网络名称创建网络，系统会自动创建子网，用户无法创建子网。默认将创建在第一个子网下。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.resources.[N].count
    optional    integer    body    **参数解释**：资源规格的保障资源量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.resources.[N].extendParams.dockerBaseSize
    optional    string    body    **参数解释**：指定资源池节点的容器引擎空间大小。值为0时表示不限制大小。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.resources.[N].flavor
    optional    string    body    **参数解释**：资源规格，比如：modelarts.vm.gpu.tnt004。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.resources.[N].maxCount
    optional    integer    body    **参数解释**：资源规格的弹性资源量。物理池中该值和count必须一致。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.resources.[N].os.autoMatch
    optional    string    body    **参数解释**：操作系统镜像自动匹配配置。当配置该参数时将会自动选择最优镜像，同时该参数会自动清空。
    **取值范围**：操作系统名称和版本，如EulorOS 2.5。
  --spec.resources.[N].os.imageId
    optional    string    body    **参数解释**：操作系统镜像id。
    **取值范围**：不涉及。
  --spec.resources.[N].os.imageType
    optional    string    body    **参数解释**：操作系统镜像类型。设置私有镜像时必须指定。默认为预置镜像，无需指定该字段。
    **取值范围**：可选值如下：
    - private：私有镜像
    - ""：不指定类型即预置镜像。
  --spec.resources.[N].os.name
    optional    string    body    **参数解释**：操作系统名称和版本，如EulorOS 2.5。指定私有镜像时可不指定。
    **取值范围**：不涉及。
  --spec.scope.[N]
    optional    array<string>    body    **参数解释**：资源池支持的作业类型。
    **约束限制**：不涉及。
    **取值范围**：用户创建标准资源池时至少选择一种，物理资源池支持全部选择。可选值如下：
    - Train：训练作业
    - Infer：推理作业
    - Notebook：Notebook作业
    **默认取值**：不涉及。
  --spec.type
    optional    string    body    **参数解释**：资源池类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - Dedicate：物理资源池，独立的网络，支持网络打通，定制驱动，定制作业类型
    - Logical：逻辑资源池。没有独立的网络，不支持网络打通，资源池创建和扩缩容相较物理资源池更快。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreatePool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreatePool --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "v2",
    "kind": "Pool",
    "metadata": {
      "annotations": {
        "os": {
          "modelarts": {
            "pool/scheduler": {
              "queue": {
                "strategy": {
                  "config": "string"
                }
              }
            }
          },
          "modelarts/auto": {
            "pay": "string",
            "renew": "string"
          },
          "modelarts/billing": {
            "mode": "string"
          },
          "modelarts/description": "测试用资源池",
          "modelarts/order": {
            "id": "string"
          },
          "modelarts/period": {
            "num": "string",
            "type": "string"
          },
          "modelarts/promotion": {
            "info": "string"
          },
          "modelarts/service": {
            "console": {
              "url": "string"
            }
          }
        }
      },
      "labels": {
        "os": {
          "modelarts/name": "pool-01",
          "modelarts/node": {
            "prefix": "string"
          },
          "modelarts/workspace": {
            "id": "ccd05d1a553b4e188ea878e7dcb65e47"
          }
        }
      }
    },
    "spec": {
      "driver": {
        "gpuVersion": "string",
        "npuVersion": "string",
        "updateStrategy": "string"
      },
      "jobFlavors": [
        {}
      ],
      "network": {
        "name": "string"
      },
      "resources": [
        {
          "count": 0,
          "extendParams": {
            "dockerBaseSize": "string"
          },
          "flavor": "string",
          "maxCount": 0,
          "os": {
            "autoMatch": "string",
            "imageId": "string",
            "imageType": "string",
            "name": "string"
          }
        }
      ],
      "scope": [
        {}
      ],
      "type": "Dedicate"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreatePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：资源的API版本。
    **取值范围**：可选值如下：
    - v2：当前资源版本为v2。
  kind
    string    **参数解释**：资源的类型。
    **取值范围**：可选值如下：
    - Pool：资源池。
  metadata.name
    string    **参数解释**：资源池的ID。
    **取值范围**：不涉及。
  metadata.creationTimestamp
    string    **参数解释**：资源池的创建时间。例如"2025-11-01T03:49:41Z"。
    **取值范围**：不涉及。
  metadata.labels.os.modelarts/name
    string    **参数解释**：资源池的显示名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/workspace.id
    string    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
  metadata.labels.os.modelarts/node.prefix
    string    **参数解释**：自定义节点前缀，可选值。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/resource.id
    string    **参数解释**：资源池计费使用的资源ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/tenant.domain.id
    string    **参数解释**：资源池所属的租户ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/tenant.project.id
    string    **参数解释**：资源池所属的租户项目ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/enterprise.project.id
    string    **参数解释**：资源池所属的企业项目ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts.pool/biz
    string    **参数解释**：资源池商业类型，public是公共池，private个人专属池。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/create-from
    string    **参数解释**：资源池创建来源，比如admin-console，标记来自admin创建，console标记来自ma console。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/nobilling
    string    **参数解释**：资源池是否计费。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/order.name
    string    **参数解释**：资源池关联的上一次订单作业记录。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.labels.os.modelarts/region
    string    **参数解释**：资源池所属区域。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/description
    string    **参数解释**：资源池的描述信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/billing.mode
    string    **参数解释**：计费模式。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 0：按需计费
    - 1：包周期计费
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/period.num
    string    **参数解释**：包周期资源池的订购周期。
    **约束限制**：和os.modelarts/period.type字段配合使用。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/period.type
    string    **参数解释**：包周期资源池的订购类型。
    **约束限制**：和os.modelarts/period.num字段配合使用。
    **取值范围**：可选值如下：
    - 2：包月。
    - 3：包年。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/auto.renew
    string    **参数解释**：包周期资源池的自动续费类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 0：不自动续费。
    - 1：自动续费。
    **默认取值**：0。
  metadata.annotations.os.modelarts/promotion.info
    string    **参数解释**：包周期资源池购买时选择的折扣信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/service.console.url
    string    **参数解释**：购买包周期资源在订单支付完成后跳转地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/order.id
    string    **参数解释**：包周期资源池购买时传递的订单ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/flavor.resource.ids
    string    **参数解释**：包周期资源池中资源规格对应的资源ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/tms.tags
    string    **参数解释**：资源池上的资源标签。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts.pool/scheduler.queue.strategy
    string    **参数解释**：资源池调度队列的策略，用于定义任务调度的规则。
    **取值范围**：枚举：FIFO、Range、Step、Rank。
  metadata.annotations.os.modelarts.pool/scheduler.queue.strategy.config
    string    **参数解释**：资源池的调度策略配置。
    **约束限制**：仅当调度策略为Step或Rank时生效。
    **取值范围**：Json字符串，自行配置，示例如下：
    - Step: {"step_config":{"timeout":300}}
    - Rank: {"rank_config":[{"max_priority":3,"min_priority":3,"rank_strategy":"Step","step_config":{"timeout":300}},{"max_priority":2,"min_priority":1,"rank_strategy":"Range"}]}
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts.pool/subpools.count
    string    **参数解释**：资源池包含的逻辑子池的数量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/tenant.domain.name
    string    **参数解释**：资源池的租户账号
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts.pool/scope.external.dependency.train
    string    **参数解释**：训练外部依赖标识
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  spec.type
    string    **参数解释**：资源池类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - Dedicate：物理资源池，独立的网络，支持网络打通，定制驱动，定制作业类型。
    - Logical：逻辑资源池。没有独立的网络，不支持网络打通，资源池创建和扩缩容相较物理资源池更快。
    **默认取值**：不涉及。
  spec.scope.[N]
    array<string>    **参数解释**：资源池支持的作业类型。
  spec.resources.[N].flavor
    string    **参数解释**：资源规格ID。
    **取值范围**：不涉及。
  spec.resources.[N].count
    integer    **参数解释**：资源池中资源规格实例数量。
    **取值范围**：不涉及。
  spec.resources.[N].maxCount
    integer    **参数解释**：资源规格的弹性资源量。物理池中该值和count必须一致。
    **取值范围**：不涉及。
  spec.resources.[N].azs.[N].az
    string    **参数解释**：可用区名称。
    **取值范围**：不涉及。
  spec.resources.[N].azs.[N].count
    integer    **参数解释**：可用区资源实例的数量。
    **取值范围**：不涉及。
  spec.resources.[N].extendParams.dockerBaseSize
    string    **参数解释**：资源池创建的节点的容器引擎空间大小。值为0时表示不限制大小。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  spec.resources.[N].extendParams.volumeGroup
    string    **参数描述**：磁盘分组名称。
    **取值范围**：不涉及。
  spec.resources.[N].extendParams.runtime
    string    **参数描述**：模型运行时环境。
    **取值范围**：不涉及。
  spec.resources.[N].os.name
    string    **参数解释**：操作系统名称和版本，如EulorOS 2.5。指定私有镜像时可不指定。
    **取值范围**：不涉及。
  spec.resources.[N].os.imageId
    string    **参数解释**：操作系统镜像id。
    **取值范围**：不涉及。
  spec.resources.[N].os.imageType
    string    **参数解释**：操作系统镜像类型。设置私有镜像时必须指定。默认为预置镜像，无需指定该字段。
    **取值范围**：可选值如下：
    - private：私有镜像
    - ""：不指定类型即预置镜像。
  spec.resources.[N].os.autoMatch
    string    **参数解释**：操作系统镜像自动匹配配置。当配置该参数时将会自动选择最优镜像，同时该参数会自动清空。
    **取值范围**：操作系统名称和版本，如EulorOS 2.5。
  spec.resources.[N].dataVolumes.volumeType
    string    **参数解释**：磁盘类型，具体内容可参考磁盘类型及性能介绍。
    **取值范围**：可选值如下：
    - SSD：超高IO硬盘
    - GPSSD：通用型SSD
    - SAS：高IO硬盘
  spec.resources.[N].dataVolumes.size
    string    **参数解释**：磁盘大小，单位为Gi。
    **取值范围**：不涉及。
  spec.resources.[N].dataVolumes.count
    string    **参数解释**：磁盘个数。
    **取值范围**：不涉及。
  spec.resources.[N].dataVolumes.extendParams.billing
    string    **参数解释**：标识存储实例是否计费。为空则表示不计费。该字段用户不可指定或修改。
    **取值范围**：不涉及。
  spec.resources.[N].dataVolumes.extendParams.volumeGroup
    string    **参数解释**：磁盘分组名称，用于各个存储空间的划分。
    **取值范围**：可选项如下：
    - vgpaas：容器盘。
    - default：普通数据盘，以默认方式挂载。
    - vguser{num}：普通数据盘，指定挂载路径，不同路径的分组名称不同，如vguser1，vguser2。
    - vg-everest-localvolume-persistent：普通数据盘，作为持久存储卷
    - vg-everest-localvolume-ephemeral：普通数据盘，作为临时存储卷
  spec.resources.[N].volumeGroupConfigs.volumeGroup
    string    **参数解释**：磁盘分组名称。作为dataVolumes中volumeGroup的索引。
    **取值范围**：不涉及。
  spec.resources.[N].volumeGroupConfigs.dockerThinPool
    integer    **参数解释**：资源池节点容器盘占数据盘的百分比。仅磁盘分组名称为vgpaas时，即容器盘，才可指定此参数。
    **取值范围**：不涉及。
  spec.resources.[N].volumeGroupConfigs.lvmConfig.lvType
    string    **参数解释**：LVM写入模式
    **取值范围**：可选项如下：
    - linear：线性模式。
    - striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  spec.containernetwork.mode
    string    **参数解释**：容器网络模型。
    **取值范围**：可选值如下：
    - overlay_l2：容器隧道网络，通过OVS（OpenVSwitch）为容器构建的overlay_l2网络。
    - vpc-router：VPC网络，使用ipvlan和自定义VPC路由为容器构建的Underlay的l2网络。
    - eni：云原生网络2.0，深度整合VPC原生ENI弹性网卡能力，采用VPC网段分配容器地址，支持ELB直通容器，享有高性能，创建CCE Turbo集群时指定。
  spec.network.name
    string    **参数解释**：网络ID。
    **取值范围**：不涉及。
  spec.jobFlavors.[N]
    array<string>    **参数解释**：资源池支持的作业规格列表。参数为作业规格名称。
  spec.driver.gpuVersion
    string    **参数解释**：资源池默认的GPU驱动版本。物理资源池中包含GPU规格时有效。
    **取值范围**：不涉及。
  spec.driver.npuVersion
    string    **参数解释**：资源池默认的NPU驱动版本。物理资源池中包含NPU规格时有效。
    **取值范围**：不涉及。
  spec.driver.updateStrategy
    string    **参数解释**：资源池驱动升级策略。
    **取值范围**：可选值如下：
    - force：强制升级，立即升级节点驱动，可能影响节点上正在运行的作业。
    - idle：安全升级，待节点上没有作业运行时进行驱动升级。
  spec.controlMode
    integer    **参数解释**：资源池的受限状态。状态可以叠加，比如9代表转包周期受限和冻结状态。
    **取值范围**：可选值如下：
    - 0：代表不受限
    - 1：转包周期受限
    - 2：规格变更受限
    - 4：服务受限
    - 8：冻结
    - 16：公安冻结（不可退订）
  status.phase
    string    **参数解释**：资源池的状态。
    **取值范围**：可选值如下：
    - Creating：资源池在创建中。
    - Running：资源池在运行中。
    - Abnormal：资源池异常。
    - Deleting：资源池在删除中。
    - Error：资源池错误。
  status.message
    string    **参数解释**：资源池当前状态的提示信息。
    **取值范围**：不涉及。
  status.resources.creating.flavor
    string    **参数解释**：资源规格ID。
    **取值范围**：不涉及。
  status.resources.creating.count
    integer    **参数解释**：资源池中资源规格实例数量。
    **取值范围**：不涉及。
  status.resources.creating.maxCount
    integer    **参数解释**：资源池中资源规格实例弹性数量。物理池中该值和count相同。
    **取值范围**：不涉及。
  status.resources.creating.azs.[N].az
    string    **参数解释**：可用区名称。
    **取值范围**：不涉及。
  status.resources.creating.azs.[N].count
    integer    **参数解释**：可用区资源实例的数量。
    **取值范围**：不涉及。
  status.resources.creating.nodePool
    string    **参数解释**：节点池ID。
    **取值范围**：不涉及。
  status.resources.available.flavor
    string    **参数解释**：资源规格ID。
    **取值范围**：不涉及。
  status.resources.available.count
    integer    **参数解释**：资源池中资源规格实例数量。
    **取值范围**：不涉及。
  status.resources.available.maxCount
    integer    **参数解释**：资源池中资源规格实例弹性数量。物理池中该值和count相同。
    **取值范围**：不涉及。
  status.resources.available.azs.[N].az
    string    **参数解释**：可用区名称。
    **取值范围**：不涉及。
  status.resources.available.azs.[N].count
    integer    **参数解释**：可用区资源实例的数量。
    **取值范围**：不涉及。
  status.resources.available.nodePool
    string    **参数解释**：节点池ID。
    **取值范围**：不涉及。
  status.resources.abnormal.flavor
    string    **参数解释**：资源规格ID。
    **取值范围**：不涉及。
  status.resources.abnormal.count
    integer    **参数解释**：资源池中资源规格实例数量。
    **取值范围**：不涉及。
  status.resources.abnormal.maxCount
    integer    **参数解释**：资源池中资源规格实例弹性数量。物理池中该值和count相同。
    **取值范围**：不涉及。
  status.resources.abnormal.azs.[N].az
    string    **参数解释**：可用区名称。
    **取值范围**：不涉及。
  status.resources.abnormal.azs.[N].count
    integer    **参数解释**：可用区资源实例的数量。
    **取值范围**：不涉及。
  status.resources.abnormal.nodePool
    string    **参数解释**：节点池ID。
    **取值范围**：不涉及。
  status.resources.deleting.flavor
    string    **参数解释**：资源规格ID。
    **取值范围**：不涉及。
  status.resources.deleting.count
    integer    **参数解释**：资源池中资源规格实例数量。
    **取值范围**：不涉及。
  status.resources.deleting.maxCount
    integer    **参数解释**：资源池中资源规格实例弹性数量。物理池中该值和count相同。
    **取值范围**：不涉及。
  status.resources.deleting.azs.[N].az
    string    **参数解释**：可用区名称。
    **取值范围**：不涉及。
  status.resources.deleting.azs.[N].count
    integer    **参数解释**：可用区资源实例的数量。
    **取值范围**：不涉及。
  status.resources.deleting.nodePool
    string    **参数解释**：节点池ID。
    **取值范围**：不涉及。
  status.scope.[N].scopeType
    string    **参数解释**：资源池的业务类型。
    **取值范围**：可选值如下：
    - Train：训练任务。
    - Infer：推理任务。
    - Notebook：Notebook作业。
  status.scope.[N].state
    string    **参数解释**：资源池业务类型状态。
    **取值范围**：可选值如下：
    - Enabling：启动中。
    - Enabled：已启动。
    - Disabling：关闭中。
    - Disabled：已关闭。
  status.driver.gpu.version
    string    **参数解释**：资源池当前驱动版本。
    **取值范围**：不涉及。
  status.driver.gpu.state
    string    **参数解释**：资源池当前驱动状态。
    **取值范围**：可选值如下：
    - Creating：驱动安装中。
    - Upgrading：驱动升级中。
    - Running：驱动运行中。
    - Abnormal：驱动异常。
  status.driver.npu.version
    string    **参数解释**：资源池当前驱动版本。
    **取值范围**：不涉及。
  status.driver.npu.state
    string    **参数解释**：资源池当前驱动状态。
    **取值范围**：可选值如下：
    - Creating：驱动安装中。
    - Upgrading：驱动升级中。
    - Running：驱动运行中。
    - Abnormal：驱动异常。
  status.parent
    string    **参数解释**：资源池所属父资源池的ID。物理池为空。
    **取值范围**：不涉及。
  status.root
    string    **参数解释**：资源池根资源池的ID。
    **取值范围**：不涉及。
  status.clusters.name
    string    **参数解释**：集群名称。
    **取值范围**：不涉及。
  status.clusters.clusterFlavor
    string    **参数解释**：标准池的集群规格。
    **取值范围**：不涉及。
  status.clusters.type
    string    **参数解释**：资源池集群的类型。
    **取值范围**：不涉及。
  status.clusters.version
    string    **参数解释**：集群的版本号。
    **取值范围**：不涉及。
  status.clusters.plugins.name
    string    **参数解释**：集群支持的插件名称。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v2",
  "kind": "Pool",
  "metadata": {
    "annotations": {
      "os.modelarts.pool/scheduler.queue.strategy": "string",
      "os.modelarts.pool/scheduler.queue.strategy.config": "string",
      "os.modelarts.pool/scope.external.dependency.train": "string",
      "os.modelarts.pool/subpools.count": "string",
      "os.modelarts/auto.renew": "string",
      "os.modelarts/billing.mode": "string",
      "os.modelarts/description": "测试用资源池",
      "os.modelarts/flavor.resource.ids": "string",
      "os.modelarts/order.id": "string",
      "os.modelarts/period.num": "string",
      "os.modelarts/period.type": "string",
      "os.modelarts/promotion.info": "string",
      "os.modelarts/service.console.url": "string",
      "os.modelarts/tenant.domain.name": "string",
      "os.modelarts/tms.tags": "string"
    },
    "creationTimestamp": "2021-11-01T03:49:41Z",
    "labels": {
      "os.modelarts.pool/biz": "string",
      "os.modelarts/create-from": "string",
      "os.modelarts/enterprise.project.id": "string",
      "os.modelarts/name": "pool-01",
      "os.modelarts/nobilling": "string",
      "os.modelarts/node.prefix": "string",
      "os.modelarts/order.name": "string",
      "os.modelarts/region": "string",
      "os.modelarts/resource.id": "string",
      "os.modelarts/tenant.domain.id": "string",
      "os.modelarts/tenant.project.id": "string",
      "os.modelarts/workspace.id": ""
    },
    "name": "pool-01abcd"
  },
  "spec": {
    "containernetwork": "string",
    "controlMode": 0,
    "driver": {
      "gpuVersion": "string",
      "npuVersion": "string",
      "updateStrategy": "string"
    },
    "jobFlavors": "",
    "network": "string",
    "resources": [
      "string"
    ],
    "scope": "Train",
    "type": "Dedicate"
  },
  "status": {
    "clusters": "string",
    "driver": "string",
    "message": "pool is running",
    "parent": null,
    "phase": "Running",
    "resources": "string",
    "root": null,
    "scope": [
      "string"
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "ModelArts.50015000",
  "error_msg": "Pool already exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
