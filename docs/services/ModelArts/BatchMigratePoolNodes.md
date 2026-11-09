# BatchMigratePoolNodes

批量迁移节点接口用于在资源池之间批量迁移节点，将节点从一个资源池迁移到另一个资源池。该接口适用于以下场景：当资源池的节点分布不均衡、需要进行集群维护或业务扩展时，用户可通过此接口将指定节点从一个资源池迁移到另一个资源池。使用该接口的前提条件是资源池中至少包含两个节点，且目标资源池具备足够的资源容量（如IP地址等）以接收迁移节点。若资源池只有一个节点、目标集群资源不足、节点状态不支持迁移或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-migrate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：资源池名称。该字段取自资源池metadata.name字段的值。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --fromClusterName
    required    string    body    **参数解释**：迁移起始集群名称。
    专属算力资源时该字段与源资源池名称相同，取自源资源池metadata.name字段的值；
    轻量算力集群时该字段取自迁移节点metadata.labels[os.modelarts.node/cluster]字段的值。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --migrateNodeNames.[N]
    required    array<string>    body    **参数解释**：待迁移的节点名称列表。
    **约束限制**：不涉及。
  --toClusterName
    required    string    body    **参数解释**：迁移目标集群名称。
    专属算力资源时该字段与源资源池名称相同，取自目标资源池metadata.name字段的值；
    轻量算力集群时该字段取自目标资源池内节点metadata.labels[os.modelarts.node/cluster]字段的值。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --resourceSpec.creatingStep.step
    optional    integer    body    **参数解释**：超节点的步长。仅支持资源规格详情中包含的步长。
    **取值范围**：不涉及。
  --resourceSpec.creatingStep.type
    optional    string    body    **参数解释**：批量创建类型。
    **取值范围**：可选值如下：
    - hyperinstance：超节点。
  --resourceSpec.dataVolumes.[N].count
    optional    integer    body    **参数解释**：磁盘个数。
    **取值范围**：不涉及。
  --resourceSpec.dataVolumes.[N].extendParams.volumeGroup
    optional    string    body    **参数解释**：磁盘分组名称，用于各个存储空间的划分。
    **取值范围**：可选项如下：
    - vgpaas：容器盘。
    - default：普通数据盘，以默认方式挂载。
    - vguser：普通数据盘，指定挂载路径，不同路径的分组名称不同，如vguser1，vguser2。
    - vg-everest-localvolume-persistent：普通数据盘，作为持久存储卷
    - vg-everest-localvolume-ephemeral：普通数据盘，作为临时存储卷
  --resourceSpec.dataVolumes.[N].size
    optional    string    body    **参数解释**：磁盘大小，单位为GiB。
    **取值范围**：不涉及。
  --resourceSpec.dataVolumes.[N].volumeType
    optional    string    body    **参数解释**：磁盘类型[，具体内容可参考磁盘类型及性能介绍](tag:hc)。
    **取值范围**：可选值如下：
    - SSD：超高IO硬盘
    - GPSSD：通用型SSD
    - SAS：高IO硬盘
  --resourceSpec.extendParams.XParameterPlaneSubnet
    optional    string    body    **参数解释**：跨物理集群之间进行参数面数据传输使用的子网id。不可与节点子网和容器子网重复。
    **取值范围**：不涉及。
  --resourceSpec.extendParams.dockerBaseSize
    optional    string    body    **参数解释**：节点的容器镜像空间大小。
    **取值范围**：可选值如下：
    - 指定大小：dockerBaseSize的大小范围默认为50-500，但实际上限受到节点的容器数据盘大小约束。
    - 不限制：dockerBaseSize=\"0\"，表示不限制容器镜像空间大小。
  --resourceSpec.extendParams.labelPolicyOnExistingNodes
    optional    string    body    **参数解释**：存量节点k8s标签更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  --resourceSpec.extendParams.nodePoolName
    optional    string    body    **参数解释**：用户指定的节点池名称。最小长度为2，最大长度为50的小写字母、中划线-、数字组成，由小写字母开头，不能以-，-default结尾。
    **取值范围**：不涉及
  --resourceSpec.extendParams.postInstall
    optional    string    body    **参数解释**：安装后执行脚本，输入的值需要经过Base64编码。
    **取值范围**：不涉及。
  --resourceSpec.extendParams.runtime
    optional    string    body    **参数解释**：容器运行时。
    **取值范围**：可选值如下：
    - docker：容器运行时，是目前最常用的容器化引擎，基于容器镜像创建和管理容器实例。
    - containerd：工业级的容器运行时，专注于容器的生命周期管理，是 Docker 底层核心组件之一，也可独立部署使用。
  --resourceSpec.extendParams.tagPolicyOnExistingNodes
    optional    string    body    **参数解释**：存量节点资源标签更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  --resourceSpec.extendParams.taintPolicyOnExistingNodes
    optional    string    body    **参数解释**：存量节点k8s污点更新策略，值为空时默认更新存量节点。
    **取值范围**：可选值如下：
    - refresh：更新。
    - ignore：不更新。
  --resourceSpec.flavor
    optional    string    body    **参数解释**：资源规格名称，跨资源池迁移时该参数必传。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --resourceSpec.labels.{*}
    optional    string    body    **参数解释**：k8s标签，格式为key/value键值对，非特权池不能指定。新建节点池时有效。
    **约束限制**：不涉及。
  --resourceSpec.network.securityGroups.[N]
    optional    array<string>    body    **参数解释**：安全组id集合。
  --resourceSpec.network.subnet
    optional    string    body    **参数解释**：子网id。
    **取值范围**：不涉及。
  --resourceSpec.network.vpc
    optional    string    body    **参数解释**：vpc id。
    **取值范围**：不涉及。
  --resourceSpec.nodePool
    optional    string    body    **参数解释**：资源迁移的目标节点池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --resourceSpec.rootVolume.size
    optional    string    body    **参数解释**：磁盘大小，单位为GiB。
    **取值范围**：不涉及。
  --resourceSpec.rootVolume.volumeType
    optional    string    body    **参数解释**：磁盘类型[，具体内容可参考磁盘类型及性能介绍](tag:hc)。
    **取值范围**：可选值如下：
    - SSD：超高IO硬盘
    - GPSSD：通用型SSD
    - SAS：高IO硬盘
  --resourceSpec.tags.[N].key
    optional    string    body    **参数解释**：键。不得以"CCE-"或"__type_baremetal"开头"。
    **取值范围**：不涉及。
  --resourceSpec.tags.[N].value
    optional    string    body    **参数解释**：值。
    **取值范围**：不涉及。
  --resourceSpec.taints.[N].effect
    optional    string    body    **参数解释**：作用效果。
    **取值范围**：不涉及。
  --resourceSpec.taints.[N].key
    optional    string    body    **参数解释**：键。
    **取值范围**：不涉及。
  --resourceSpec.taints.[N].value
    optional    string    body    **参数解释**：值。
    **取值范围**：不涉及。
  --resourceSpec.volumeGroupConfigs.[N].dockerThinPool
    optional    integer    body    **参数解释**：资源池节点容器盘占数据盘的百分比。仅磁盘分组名称为vgpaas时，即容器盘，才可指定此参数。
    **取值范围**：不涉及。
  --resourceSpec.volumeGroupConfigs.[N].lvmConfig.lvType
    optional    string    body    **参数解释**：LVM写入模式。
    **取值范围**：可选项如下：
    - linear：线性模式。
    - striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能。
  --resourceSpec.volumeGroupConfigs.[N].lvmConfig.path
    optional    string    body    **参数解释**：磁盘挂载路径。仅在用户配置中生效。支持包含：数字、大小写字母、点、中划线、下划线的绝对路径。
    **取值范围**：不涉及。
  --resourceSpec.volumeGroupConfigs.[N].types.[N]
    optional    array<string>    body    **参数解释**：存储类型。可选项如下：
    - volume：云硬盘。当指定dataVolumes时，该值为缺省值。
    - local：本地盘。使用本地盘必须指定该字段。
  --resourceSpec.volumeGroupConfigs.[N].volumeGroup
    optional    string    body    **参数解释**：磁盘分组名称。作为dataVolumes中volumeGroup的索引。
    **取值范围**：不涉及。
  --toPoolName
    optional    string    body    **参数解释**：迁移目标资源池名称。该字段取自目标资源池metadata.name字段的值。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts BatchMigratePoolNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts BatchMigratePoolNodes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "fromClusterName": "cluster-origin",
    "migrateNodeNames": [
      {}
    ],
    "resourceSpec": {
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
      "network": {
        "securityGroups": [
          {}
        ],
        "subnet": "string",
        "vpc": "string"
      },
      "nodePool": "string",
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
    },
    "toClusterName": "cluster-destination",
    "toPoolName": "string"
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
hcloud ModelArts BatchMigratePoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：异步任务的ID。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "66798666-6778-443f-9f8a-56c9ea6d719c"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "pool not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
