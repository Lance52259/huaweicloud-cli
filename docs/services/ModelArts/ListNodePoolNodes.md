# ListNodePoolNodes

查询节点池的节点列表接口用于获取指定节点池中所有节点的详细信息。该接口适用于以下场景：当需要查看节点池的节点状态、资源使用情况或管理节点资源时，用户可通过此接口获取节点池中节点的详细信息。使用该接口的前提条件是节点池已存在且用户具有访问该节点池的权限。调用接口成功后，系统将返回节点池中所有节点的列表，包括节点ID、名称、状态、IP地址、资源使用情况等详细信息。若节点池不存在、用户无权限访问或节点池当前不可用，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/pools/{{pool_name}}/nodepools/{{nodepool_name}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --nodepool_name
    required    string    path    **参数解释**：节点池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --pool_name
    required    string    path    **参数解释**：资源池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --continue
    optional    string    query    **参数解释**：分页查询时上一页位置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    string    query    **参数解释**：分页单次查询返回数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListNodePoolNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListNodePoolNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "nodepool_name": "value",
    "pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "continue": "value",
    "limit": "value"
  }
}
```

```bash
hcloud ModelArts ListNodePoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
    - NodeList：节点列表。
  metadata.continue
    string    **参数解释**：分页查询的偏移标志。
    **取值范围**：取值来自用户上一次分页查询响应结果中metadata.continue中的值，值为空默认无偏移。
  metadata.remainingItemCount
    integer    **参数解释**：分页查询中剩余资源的数量。
    **默认取值**：不涉及。
  items.[N].apiVersion
    string    **参数解释**：资源的API版本。
    **取值范围**：可选值如下：
    - v2：当前资源版本为v2。
  items.[N].kind
    string    **参数解释**：资源的类型。
    **取值范围**：可选值如下：
    - Node：节点。
  items.[N].metadata.name
    string    **参数解释**：节点名称。
    **取值范围**：不涉及。
  items.[N].metadata.creationTimestamp
    string    **参数解释**：创建时间。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/cluster
    string    **参数解释**：节点所在的集群名称。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/elastic.quota
    string    **参数解释**：节点绑定的逻辑池。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/nodepool
    string    **参数解释**：节点所在的节点池id。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/batch.uid
    string    **参数解释**：批量创建批次标识。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/batch.name
    string    **参数解释**：批量创建批次名称。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/batch.type
    string    **参数解释**：批量创建批次类型。
    **取值范围**：可选值如下：
      - hyperinstance：超节点。
  items.[N].metadata.labels.os.modelarts.node/batch.count
    string    **参数解释**：批量创建的节点个数。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/spod.id
    string    **参数解释**：HPS超节点ID。该值相同的节点，A5代表在同一框内，A3代表在同一个超节点内。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts/resource.id
    string    **参数解释**：节点的资源id。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts/tenant.domain.id
    string    **参数解释**：节点的租户id，记录节点创建在哪个租户账号下。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts/tenant.project.id
    string    **参数解释**：节点的项目id，记录节点创建在租户账号下哪个项目中。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts/billing.status
    string    **参数解释**：节点计费状态。
    **取值范围**：可选值如下：
    - 0：正常状态。
    - 1：冻结状态。
    - 2：删除状态或者终止状态。
  items.[N].metadata.labels.os.modelarts.node/volcano.scheduler.cabinet-exclusive
    string    **参数解释**：标识该节点是否被整柜作业独占。当被某个整柜作业独占时，该标签存在，标签的值为独占的训练作业ID。
    **取值范围**：不涉及。
  items.[N].metadata.labels.cce.kubectl.kubernetes.io/cabinet
    string    **参数解释**：节点所在tor交换机ip。多个tor交换机ip之间以中划线-分隔。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/underlying.instance.id
    string    **参数解释**：节点底层资源的实例ID，如超节点的ECS实例ID。
    **取值范围**：不涉及。
  items.[N].metadata.labels.os.modelarts.node/ha.redundant.enabled
    string    **参数解释**：节点是否启用高可用冗余。
    **取值范围**：
      - true：开启
      - false：未开启
  items.[N].metadata.labels.os.modelarts.node/nodepoolname
    string    **参数解释**：节点所在的节点池名称,最小长度为2，最大长度为50的小写字母、中划线-、数字组成，由小写字母开头，不能 以-，-default结尾。
    **取值范围**：不涉及。
  items.[N].metadata.annotations.os.modelarts/npu-topology-placement
    string    **参数解释**：NPU卡的资源使用拓扑信息，长度为16的二进制编码，右起第一位编码代表卡1。其中，1表示占用，0表示空闲。例如，16卡的机型中卡1和卡15被占用，值为0100000000000001；8卡的机型中卡1和卡7被占用，返回值为0000000001000001。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  items.[N].spec.flavor
    string    **参数解释**：节点资源规格ID。
    **取值范围**：不涉及。
  items.[N].spec.os.name
    string    **参数解释**：操作系统名称和版本，如EulorOS 2.5。指定私有镜像时可不指定。
    **取值范围**：不涉及。
  items.[N].spec.os.imageId
    string    **参数解释**：操作系统镜像id。
    **取值范围**：不涉及。
  items.[N].spec.os.imageType
    string    **参数解释**：操作系统镜像类型。设置私有镜像时必须指定。默认为预置镜像，无需指定该字段。
    **取值范围**：可选值如下：
    - private：私有镜像
    - ""：不指定类型即预置镜像。
  items.[N].spec.os.autoMatch
    string    **参数解释**：操作系统镜像自动匹配配置。当配置该参数时将会自动选择最优镜像，同时该参数会自动清空。
    **取值范围**：操作系统名称和版本，如EulorOS 2.5。
  items.[N].spec.hostNetwork.vpc
    string    **参数解释**：vpc id。
    **取值范围**：不涉及。
  items.[N].spec.hostNetwork.subnet
    string    **参数解释**：子网id。
    **取值范围**：不涉及。
  items.[N].spec.hostNetwork.securityGroups.[N]
    array<string>    **参数解释**：安全组id集合。
  items.[N].spec.rootVolume.volumeType
    string    **参数解释**：磁盘类型[，具体内容可参考磁盘类型及性能介绍](tag:hc)。
    **取值范围**：
      - SSD：超高IO硬盘
      - GPSSD：通用型SSD
  items.[N].spec.rootVolume.size
    string    **参数解释**：磁盘大小，单位为Gi。
    **取值范围**：不涉及。
  items.[N].spec.rootVolume.count
    integer    **参数解释**：磁盘个数。不指定默认值为1。
    **取值范围**：不涉及。
  items.[N].spec.dataVolumes.[N].volumeType
    string    **参数解释**：磁盘类型[，具体内容可参考磁盘类型及性能介绍](tag:hc)。
    **取值范围**：
      - SSD：超高IO硬盘
      - GPSSD：通用型SSD
  items.[N].spec.dataVolumes.[N].size
    string    **参数解释**：磁盘大小，单位为Gi。
    **取值范围**：不涉及。
  items.[N].spec.dataVolumes.[N].count
    integer    **参数解释**：磁盘个数。不指定默认值为1。
    **取值范围**：不涉及。
  items.[N].spec.extendParams.dockerBaseSize
    string    **参数解释**：节点的容器镜像空间大小。
    **取值范围**：可选值如下：
    - 指定大小：dockerBaseSize的大小范围默认为50-500，但实际上限受到节点的容器数据盘大小约束。
    - 不限制：dockerBaseSize=\"0\"，表示不限制容器镜像空间大小。
  items.[N].spec.extendParams.postInstall
    string    **参数解释**：安装后执行脚本，输入的值需要经过Base64编码。
    **取值范围**：不涉及。
  items.[N].spec.extendParams.runtime
    string    **参数解释**：容器运行时。
    **取值范围**：可选值如下：
    - docker：容器运行时，是目前最常用的容器化引擎，基于容器镜像创建和管理容器实例。
    - containerd：工业级的容器运行时，专注于容器的生命周期管理，是 Docker 底层核心组件之一，也可独立部署使用。
  items.[N].spec.extendParams.labelPolicyOnExistingNodes
    string    **参数解释**：存量节点k8s标签更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  items.[N].spec.extendParams.taintPolicyOnExistingNodes
    string    **参数解释**：存量节点k8s污点更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  items.[N].spec.extendParams.tagPolicyOnExistingNodes
    string    **参数解释**：存量节点资源标签更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  items.[N].spec.extendParams.XParameterPlaneSubnet
    string    **参数解释**：跨物理集群之间进行参数面数据传输使用的子网id。不可与节点子网和容器子网重复。
    **取值范围**：不涉及。
  items.[N].spec.extendParams.nodePoolName
    string    **参数解释**：用户指定的节点池名称。最小长度为2，最大长度为50的小写字母、中划线-、数字组成，由小写字母开头，不能以-，-default结尾。
    **取值范围**：不涉及
  items.[N].status.phase
    string    **参数解释**：节点当前状态。
    **取值范围**：可选值如下：
    - Available：节点可用。
    - Creating：节点创建中。
    - Deleting：节点删除中。
    - Abnormal：节点异常。
    - Checking: 节点自检中。
  items.[N].status.az
    string    **参数解释**：节点所在的az。
    **取值范围**：不涉及。
  items.[N].status.privateIp
    string    **参数解释**：节点的IP地址。
    **取值范围**：不涉及。
  items.[N].status.resources.cpu
    string    **参数解释**：节点的CPU核心数量。
    **取值范围**：不涉及。
  items.[N].status.resources.memory
    string    **参数解释**：节点的内存大小。以Gi为单位。
    **取值范围**：不涉及。
  items.[N].status.resources.nvidia.com/gpu
    string    **参数解释**：节点的GPU卡数。
    **取值范围**：不涉及。
  items.[N].status.resources.huawei.com/ascend-snt3
    string    **参数解释**：节点的snt3型NPU卡数量。
    **取值范围**：不涉及。
  items.[N].status.resources.huawei.com/ascend-snt9
    string    **参数解释**：节点的snt9型NPU卡数量。
    **取值范围**：不涉及。
  items.[N].status.availableResources.cpu
    string    **参数解释**：节点的CPU核心数量。
    **取值范围**：不涉及。
  items.[N].status.availableResources.memory
    string    **参数解释**：节点的内存大小。以Gi为单位。
    **取值范围**：不涉及。
  items.[N].status.availableResources.nvidia.com/gpu
    string    **参数解释**：节点的GPU卡数。
    **取值范围**：不涉及。
  items.[N].status.availableResources.huawei.com/ascend-snt3
    string    **参数解释**：节点的snt3型NPU卡数量。
    **取值范围**：不涉及。
  items.[N].status.availableResources.huawei.com/ascend-snt9
    string    **参数解释**：节点的snt9型NPU卡数量。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v2",
  "items": [
    {
      "apiVersion": "v2",
      "kind": "Node",
      "metadata": {
        "creationTimestamp": "2024-01-29T09:28:26Z",
        "name": "node-dly-4"
      },
      "spec": {
        "flavor": "modelarts.vm.2u4g.dcc"
      },
      "status": {
        "az": "cn-north-7c",
        "phase": "Available",
        "privateIp": "192.168.1.132",
        "resources": {
          "cpu": "1930m",
          "memory": "1912Mi"
        }
      }
    }
  ],
  "kind": "NodeList",
  "metadata": {}
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request. invalid nodepool name"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
