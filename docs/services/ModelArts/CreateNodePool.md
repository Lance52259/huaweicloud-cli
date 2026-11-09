# CreateNodePool

创建节点池接口用于创建新的节点池。该接口适用于以下场景：当需要扩展计算资源、优化资源分配或部署新的服务时，用户可通过此接口创建指定配置的节点池。使用该接口的前提条件是用户具有管理员权限且节点池的配置参数（如节点数量、规格、网络配置等）已正确设置。创建操作完成后，节点池将被成功创建并处于可用状态，相关节点信息将被记录。若用户无权限操作、配置参数错误或系统资源不足，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_name}}/nodepools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：资源池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --apiVersion
    required    string    body    **参数解释**：API版本。
    **取值范围**：可选值如下：
    - v2
  --kind
    required    string    body    **参数解释**：节点池类型。
    **取值范围**：可选值如下：
    -  NodePool：节点池
  --metadata.name
    required    string    body    **参数解释**：节点池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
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
  --metadata.annotations.os.modelarts/order.id
    optional    string    body    **参数解释**：订单id，包周期资源创建或者计费模式变更的时候该参数必需。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/period.num
    optional    string    body    **参数解释**：包周期订购周期，比如2。当计费模式为包周期时该参数必传。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/period.type
    optional    string    body    **参数解释**：包周期订购类型。当计费模式为包周期时该参数必传
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 2：月
    - 3：年
    - 4：小时
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/promotion.info
    optional    string    body    **参数解释**：用户在运营平台选择的折扣信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --metadata.annotations.os.modelarts/service.console.url
    optional    string    body    **参数解释**：订购订单支付完成后跳转的url地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --spec.resources.azs.[N].az
    optional    string    body    **参数解释**：可用区名称。
    **取值范围**：不涉及。
  --spec.resources.azs.[N].count
    optional    integer    body    **参数解释**：可用区资源实例的数量。
    **取值范围**：不涉及。
  --spec.resources.count
    optional    integer    body    **参数解释**：规格保障使用量。
    **取值范围**：不涉及。
  --spec.resources.creatingStep.step
    optional    integer    body    **参数解释**：超节点的步长。仅支持资源规格详情中包含的步长。
    **取值范围**：不涉及。
  --spec.resources.creatingStep.type
    optional    string    body    **参数解释**：批量创建类型。
    **取值范围**：可选值如下：
    - hyperinstance：超节点。
  --spec.resources.dataVolumes.[N].count
    optional    integer    body    **参数解释**：磁盘个数。
    **取值范围**：不涉及。
  --spec.resources.dataVolumes.[N].extendParams.volumeGroup
    optional    string    body    **参数解释**：磁盘分组名称，用于各个存储空间的划分。
    **取值范围**：可选项如下：
    - vgpaas：容器盘。
    - default：普通数据盘，以默认方式挂载。
    - vguser：普通数据盘，指定挂载路径，不同路径的分组名称不同，如vguser1，vguser2。
    - vg-everest-localvolume-persistent：普通数据盘，作为持久存储卷
    - vg-everest-localvolume-ephemeral：普通数据盘，作为临时存储卷
  --spec.resources.dataVolumes.[N].size
    optional    string    body    **参数解释**：磁盘大小，单位为GiB。
    **取值范围**：不涉及。
  --spec.resources.dataVolumes.[N].volumeType
    optional    string    body    **参数解释**：磁盘类型[，具体内容可参考磁盘类型及性能介绍](tag:hc)。
    **取值范围**：可选值如下：
    - SSD：超高IO硬盘
    - GPSSD：通用型SSD
    - SAS：高IO硬盘
  --spec.resources.extendParams.XParameterPlaneSubnet
    optional    string    body    **参数解释**：跨物理集群之间进行参数面数据传输使用的子网id。不可与节点子网和容器子网重复。
    **取值范围**：不涉及。
  --spec.resources.extendParams.dockerBaseSize
    optional    string    body    **参数解释**：节点的容器镜像空间大小。
    **取值范围**：可选值如下：
    - 指定大小：dockerBaseSize的大小范围默认为50-500，但实际上限受到节点的容器数据盘大小约束。
    - 不限制：dockerBaseSize=\"0\"，表示不限制容器镜像空间大小。
  --spec.resources.extendParams.labelPolicyOnExistingNodes
    optional    string    body    **参数解释**：存量节点k8s标签更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  --spec.resources.extendParams.nodePoolName
    optional    string    body    **参数解释**：用户指定的节点池名称。最小长度为2，最大长度为50的小写字母、中划线-、数字组成，由小写字母开头，不能以-，-default结尾。
    **取值范围**：不涉及
  --spec.resources.extendParams.postInstall
    optional    string    body    **参数解释**：安装后执行脚本，输入的值需要经过Base64编码。
    **取值范围**：不涉及。
  --spec.resources.extendParams.runtime
    optional    string    body    **参数解释**：容器运行时。
    **取值范围**：可选值如下：
    - docker：容器运行时，是目前最常用的容器化引擎，基于容器镜像创建和管理容器实例。
    - containerd：工业级的容器运行时，专注于容器的生命周期管理，是 Docker 底层核心组件之一，也可独立部署使用。
  --spec.resources.extendParams.tagPolicyOnExistingNodes
    optional    string    body    **参数解释**：存量节点资源标签更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  --spec.resources.extendParams.taintPolicyOnExistingNodes
    optional    string    body    **参数解释**：存量节点k8s污点更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  --spec.resources.flavor
    optional    string    body    **参数解释**：资源规格名称，比如：modelarts.vm.gpu.t4u8。
    **取值范围**：不涉及。
  --spec.resources.labels.{*}
    optional    string    body    **参数解释**：k8s标签，格式为key/value键值对。
  --spec.resources.maxCount
    optional    integer    body    **参数解释**：资源规格的弹性使用量，物理池该值和count相同[，逻辑池该值大于等于count](tag:hcs,hcso)。
    **取值范围**：不涉及。
  --spec.resources.network.securityGroups.[N]
    optional    array<string>    body    **参数解释**：安全组id集合。
  --spec.resources.network.subnet
    optional    string    body    **参数解释**：子网id。
    **取值范围**：不涉及。
  --spec.resources.network.vpc
    optional    string    body    **参数解释**：vpc id。
    **取值范围**：不涉及。
  --spec.resources.nodePool
    optional    string    body    **参数解释**：节点池名称。比如：nodePool-1。
    **取值范围**：不涉及。
  --spec.resources.os.autoMatch
    optional    string    body    **参数解释**：操作系统镜像自动匹配配置。当配置该参数时将会自动选择最优镜像，同时该参数会自动清空。
    **取值范围**：操作系统名称和版本，如EulorOS 2.5。
  --spec.resources.os.imageId
    optional    string    body    **参数解释**：操作系统镜像id。
    **取值范围**：不涉及。
  --spec.resources.os.imageType
    optional    string    body    **参数解释**：操作系统镜像类型。设置私有镜像时必须指定。默认为预置镜像，无需指定该字段。
    **取值范围**：可选值如下：
    - private：私有镜像
    - ""：不指定类型即预置镜像。
  --spec.resources.os.name
    optional    string    body    **参数解释**：操作系统名称和版本，如EulorOS 2.5。指定私有镜像时可不指定。
    **取值范围**：不涉及。
  --spec.resources.rootVolume.size
    optional    string    body    **参数解释**：磁盘大小，单位为GiB。
    **取值范围**：不涉及。
  --spec.resources.rootVolume.volumeType
    optional    string    body    **参数解释**：磁盘类型[，具体内容可参考磁盘类型及性能介绍](tag:hc)。
    **取值范围**：可选值如下：
    - SSD：超高IO硬盘
    - GPSSD：通用型SSD
    - SAS：高IO硬盘
  --spec.resources.tags.[N].key
    optional    string    body    **参数解释**：键。不得以"CCE-"或"__type_baremetal"开头"。
    **取值范围**：不涉及。
  --spec.resources.tags.[N].value
    optional    string    body    **参数解释**：值。
    **取值范围**：不涉及。
  --spec.resources.taints.[N].effect
    optional    string    body    **参数解释**：作用效果。
    **取值范围**：不涉及。
  --spec.resources.taints.[N].key
    optional    string    body    **参数解释**：键。
    **取值范围**：不涉及。
  --spec.resources.taints.[N].value
    optional    string    body    **参数解释**：值。
    **取值范围**：不涉及。
  --spec.resources.volumeGroupConfigs.[N].dockerThinPool
    optional    integer    body    **参数解释**：资源池节点容器盘占数据盘的百分比。仅磁盘分组名称为vgpaas时，即容器盘，才可指定此参数。
    **取值范围**：不涉及。
  --spec.resources.volumeGroupConfigs.[N].lvmConfig.lvType
    optional    string    body    **参数解释**：LVM写入模式。
    **取值范围**：可选项如下：
    - linear：线性模式。
    - striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  --spec.resources.volumeGroupConfigs.[N].lvmConfig.path
    optional    string    body    **参数解释**：磁盘挂载路径。仅在用户配置中生效。支持包含：数字、大小写字母、点、中划线、下划线的绝对路径。
    **取值范围**：不涉及。
  --spec.resources.volumeGroupConfigs.[N].types.[N]
    optional    array<string>    body    **参数解释**：存储类型。可选项如下：
    - volume：云硬盘。当指定dataVolumes时，该值为缺省值。
    - local：本地盘。使用本地盘必须指定该字段。
  --spec.resources.volumeGroupConfigs.[N].volumeGroup
    optional    string    body    **参数解释**：磁盘分组名称。作为dataVolumes中volumeGroup的索引。
    **取值范围**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateNodePool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateNodePool --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "os": {
          "modelarts/auto": {
            "renew": "string"
          },
          "modelarts/billing": {
            "mode": "string"
          },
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
      "name": "string"
    },
    "spec": {
      "resources": {
        "azs": [
          {
            "az": "az1",
            "count": 1
          }
        ],
        "count": 0,
        "creatingStep": {
          "step": 0,
          "type": "string"
        },
        "dataVolumes": [
          {
            "count": 0,
            "extendParams": {
              "volumeGroup": "string"
            },
            "size": "string",
            "volumeType": "string"
          }
        ],
        "extendParams": {
          "XParameterPlaneSubnet": "string",
          "dockerBaseSize": "string",
          "labelPolicyOnExistingNodes": "string",
          "nodePoolName": "string",
          "postInstall": "string",
          "runtime": "string",
          "tagPolicyOnExistingNodes": "string",
          "taintPolicyOnExistingNodes": "string"
        },
        "flavor": "string",
        "labels": {
          "{*}": "value"
        },
        "maxCount": 0,
        "network": {
          "securityGroups": [
            {}
          ],
          "subnet": "string",
          "vpc": "string"
        },
        "nodePool": "string",
        "os": {
          "autoMatch": "string",
          "imageId": "string",
          "imageType": "string",
          "name": "string"
        },
        "rootVolume": {
          "size": "string",
          "volumeType": "string"
        },
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "taints": [
          {
            "effect": "string",
            "key": "string",
            "value": "string"
          }
        ],
        "volumeGroupConfigs": [
          {
            "dockerThinPool": 0,
            "lvmConfig": {
              "lvType": "string",
              "path": "string"
            },
            "types": [
              {}
            ],
            "volumeGroup": "string"
          }
        ]
      }
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateNodePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：API版本。
    **取值范围**：可选值如下：
    - v2
  kind
    string    **参数解释**：节点池类型。
    **取值范围**：可选值如下：
    -  NodePool：节点池
  metadata.name
    string    **参数解释**：节点池名称。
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
    string    **参数解释**：包周期订购周期，比如2。当计费模式为包周期时该参数必传。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/period.type
    string    **参数解释**：包周期订购类型。当计费模式为包周期时该参数必传
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 2：月
    - 3：年
    - 4：小时
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/auto.renew
    string    **参数解释**：是否自动续费。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - 0：不自动续费
    - 1：自动续费
    **默认取值**：0。
  metadata.annotations.os.modelarts/promotion.info
    string    **参数解释**：用户在运营平台选择的折扣信息。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/service.console.url
    string    **参数解释**：订购订单支付完成后跳转的url地址。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  metadata.annotations.os.modelarts/order.id
    string    **参数解释**：订单id，包周期资源创建或者计费模式变更的时候该参数必需。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  spec.resources.flavor
    string    **参数解释**：资源规格名称，比如：modelarts.vm.gpu.t4u8。
    **取值范围**：不涉及。
  spec.resources.count
    integer    **参数解释**：规格保障使用量。
    **取值范围**：不涉及。
  spec.resources.maxCount
    integer    **参数解释**：资源规格的弹性使用量，物理池该值和count相同[，逻辑池该值大于等于count](tag:hcs,hcso)。
    **取值范围**：不涉及。
  spec.resources.azs.[N].az
    string    **参数解释**：可用区名称。
    **取值范围**：不涉及。
  spec.resources.azs.[N].count
    integer    **参数解释**：可用区资源实例的数量。
    **取值范围**：不涉及。
  spec.resources.nodePool
    string    **参数解释**：节点池名称。比如：nodePool-1。
    **取值范围**：不涉及。
  spec.resources.taints.[N].key
    string    **参数解释**：键。
    **取值范围**：不涉及。
  spec.resources.taints.[N].value
    string    **参数解释**：值。
    **取值范围**：不涉及。
  spec.resources.taints.[N].effect
    string    **参数解释**：作用效果。
    **取值范围**：不涉及。
  spec.resources.labels.{*}
    string    **参数解释**：k8s标签，格式为key/value键值对。
  spec.resources.tags.[N].key
    string    **参数解释**：键。不得以"CCE-"或"__type_baremetal"开头"。
    **取值范围**：不涉及。
  spec.resources.tags.[N].value
    string    **参数解释**：值。
    **取值范围**：不涉及。
  spec.resources.network.vpc
    string    **参数解释**：vpc id。
    **取值范围**：不涉及。
  spec.resources.network.subnet
    string    **参数解释**：子网id。
    **取值范围**：不涉及。
  spec.resources.network.securityGroups.[N]
    array<string>    **参数解释**：安全组id集合。
  spec.resources.extendParams.dockerBaseSize
    string    **参数解释**：节点的容器镜像空间大小。
    **取值范围**：可选值如下：
    - 指定大小：dockerBaseSize的大小范围默认为50-500，但实际上限受到节点的容器数据盘大小约束。
    - 不限制：dockerBaseSize=\"0\"，表示不限制容器镜像空间大小。
  spec.resources.extendParams.postInstall
    string    **参数解释**：安装后执行脚本，输入的值需要经过Base64编码。
    **取值范围**：不涉及。
  spec.resources.extendParams.runtime
    string    **参数解释**：容器运行时。
    **取值范围**：可选值如下：
    - docker：容器运行时，是目前最常用的容器化引擎，基于容器镜像创建和管理容器实例。
    - containerd：工业级的容器运行时，专注于容器的生命周期管理，是 Docker 底层核心组件之一，也可独立部署使用。
  spec.resources.extendParams.labelPolicyOnExistingNodes
    string    **参数解释**：存量节点k8s标签更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  spec.resources.extendParams.taintPolicyOnExistingNodes
    string    **参数解释**：存量节点k8s污点更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  spec.resources.extendParams.tagPolicyOnExistingNodes
    string    **参数解释**：存量节点资源标签更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  spec.resources.extendParams.XParameterPlaneSubnet
    string    **参数解释**：跨物理集群之间进行参数面数据传输使用的子网id。不可与节点子网和容器子网重复。
    **取值范围**：不涉及。
  spec.resources.extendParams.nodePoolName
    string    **参数解释**：用户指定的节点池名称。最小长度为2，最大长度为50的小写字母、中划线-、数字组成，由小写字母开头，不能以-，-default结尾。
    **取值范围**：不涉及
  spec.resources.creatingStep.step
    integer    **参数解释**：超节点的步长。仅支持资源规格详情中包含的步长。
    **取值范围**：不涉及。
  spec.resources.creatingStep.type
    string    **参数解释**：批量创建类型。
    **取值范围**：可选值如下：
    - hyperinstance：超节点。
  spec.resources.rootVolume.volumeType
    string    **参数解释**：磁盘类型[，具体内容可参考磁盘类型及性能介绍](tag:hc)。
    **取值范围**：可选值如下：
    - SSD：超高IO硬盘
    - GPSSD：通用型SSD
    - SAS：高IO硬盘
  spec.resources.rootVolume.size
    string    **参数解释**：磁盘大小，单位为GiB。
    **取值范围**：不涉及。
  spec.resources.dataVolumes.[N].volumeType
    string    **参数解释**：磁盘类型[，具体内容可参考磁盘类型及性能介绍](tag:hc)。
    **取值范围**：可选值如下：
    - SSD：超高IO硬盘
    - GPSSD：通用型SSD
    - SAS：高IO硬盘
  spec.resources.dataVolumes.[N].size
    string    **参数解释**：磁盘大小，单位为GiB。
    **取值范围**：不涉及。
  spec.resources.dataVolumes.[N].count
    integer    **参数解释**：磁盘个数。
    **取值范围**：不涉及。
  spec.resources.dataVolumes.[N].extendParams.volumeGroup
    string    **参数解释**：磁盘分组名称，用于各个存储空间的划分。
    **取值范围**：可选项如下：
    - vgpaas：容器盘。
    - default：普通数据盘，以默认方式挂载。
    - vguser：普通数据盘，指定挂载路径，不同路径的分组名称不同，如vguser1，vguser2。
    - vg-everest-localvolume-persistent：普通数据盘，作为持久存储卷
    - vg-everest-localvolume-ephemeral：普通数据盘，作为临时存储卷
  spec.resources.volumeGroupConfigs.[N].volumeGroup
    string    **参数解释**：磁盘分组名称。作为dataVolumes中volumeGroup的索引。
    **取值范围**：不涉及。
  spec.resources.volumeGroupConfigs.[N].dockerThinPool
    integer    **参数解释**：资源池节点容器盘占数据盘的百分比。仅磁盘分组名称为vgpaas时，即容器盘，才可指定此参数。
    **取值范围**：不涉及。
  spec.resources.volumeGroupConfigs.[N].lvmConfig.lvType
    string    **参数解释**：LVM写入模式。
    **取值范围**：可选项如下：
    - linear：线性模式。
    - striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  spec.resources.volumeGroupConfigs.[N].lvmConfig.path
    string    **参数解释**：磁盘挂载路径。仅在用户配置中生效。支持包含：数字、大小写字母、点、中划线、下划线的绝对路径。
    **取值范围**：不涉及。
  spec.resources.volumeGroupConfigs.[N].types.[N]
    array<string>    **参数解释**：存储类型。可选项如下：
    - volume：云硬盘。当指定dataVolumes时，该值为缺省值。
    - local：本地盘。使用本地盘必须指定该字段。
  spec.resources.os.name
    string    **参数解释**：操作系统名称和版本，如EulorOS 2.5。指定私有镜像时可不指定。
    **取值范围**：不涉及。
  spec.resources.os.imageId
    string    **参数解释**：操作系统镜像id。
    **取值范围**：不涉及。
  spec.resources.os.imageType
    string    **参数解释**：操作系统镜像类型。设置私有镜像时必须指定。默认为预置镜像，无需指定该字段。
    **取值范围**：可选值如下：
    - private：私有镜像
    - ""：不指定类型即预置镜像。
  spec.resources.os.autoMatch
    string    **参数解释**：操作系统镜像自动匹配配置。当配置该参数时将会自动选择最优镜像，同时该参数会自动清空。
    **取值范围**：操作系统名称和版本，如EulorOS 2.5。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v2",
  "kind": "NodePool",
  "metadata": {
    "annotations": {},
    "name": "nodepool-1"
  },
  "spec": {
    "resources": {
      "count": 1,
      "flavor": "modelarts.vm.2u4g.dcc",
      "maxCount": 1,
      "network": {
        "securityGroups": [
          "0a15b48d-06f1-41e4-b782-ade90087bf59"
        ],
        "subnet": "03796378-c356-4c14-826b-e4913aa9c8b9",
        "vpc": "277e9abc-0e6b-431a-9232-cfd25d5fc566"
      },
      "nodePool": "nodepool-1"
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
