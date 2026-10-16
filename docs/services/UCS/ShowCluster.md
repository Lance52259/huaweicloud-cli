# ShowCluster

获取集群信息。传入的cluster ID必须符合k8s UUID的格式规则；同时需要用户有对应集群的获取权限，否则会鉴权失败

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/clusters/{{clusterid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterid
    required    string    path    集群ID
```

## 请求示例

```bash
hcloud UCS ShowCluster --cli-profile=profileName --clusterid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    API类型，固定值“Cluster”，该值不可修改。
  apiVersion
    string    API版本，固定值“v1”，该值不可修改。
  metadata.uid
    string    资源ID
  metadata.name
    string    资源名称
  metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  metadata.namespace
    string    命名空间
  metadata.labels.{*}
    string    标签
  metadata.annotations.{*}
    string    注解
  metadata.creationTimestamp
    string    创建时间
  metadata.updateTimestamp
    string    更新时间
  metadata.resourceVersion
    string    资源内部版本
  metadata.generation
    string    资源期望状态的代数
  metadata.managedFields.[N].manager
    string    管理者的名称
  metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  metadata.ownerReferences.[N].kind
    string    引用对象的类型
  metadata.ownerReferences.[N].name
    string    引用对象的名称
  metadata.ownerReferences.[N].uid
    string    引用对象的uid
  metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  spec.syncMode
    string    集群和karmada控制面之间的同步模式
  spec.clusterGroupID
    string    容器舰队id
  spec.manageType
    string    集群类型，取值如下：
    - grouped：在舰队中纳管的集群
    - discrete：未加入舰队的集群
  spec.ruleNamespaces.[N].rules.[N].ruleID
    string    权限策略id
  spec.ruleNamespaces.[N].rules.[N].ruleName
    string    权限策略名字
  spec.ruleNamespaces.[N].namespaces.[N]
    array<string>    命名空间列表
  spec.apiEndpoint
    string    apiserver地址
  spec.secretRef.namespace
    string    资源的命名空间
  spec.secretRef.name
    string    资源名称
  spec.insecureSkipTLSVerification
    boolean    是否跳过https校验
  spec.proxyURL
    string    代理链接
  spec.provider
    string    提供商
  spec.type
    string    类型
  spec.category
    string    类别
  spec.enableDistMgt
    boolean    CCE Turbo集群是否支持管理边缘基础设施。
  spec.region
    string    区域
  spec.country
    string    国家
  spec.city
    string    城市
  spec.projectID
    string    项目id
  spec.projectName
    string    项目名
  spec.zone
    string    地区
  spec.taints.[N].key
    string    键
  spec.taints.[N].value
    string    值
  spec.taints.[N].effect
    string    effect信息
  spec.taints.[N].timeadded
    string    时间戳信息
  spec.IsDownloadedCert
    boolean    是否已经下载过证书
  spec.policyId
    string    策略管理id
  spec.operatorNamespace
    string    集群所属domainID
  spec.connectProxyEndpoints.[N].type
    string    取值：当前仅支持 VPCEP
  spec.connectProxyEndpoints.[N].name
    string    资源名称，当type是VPCEP时为VPCEP Service的名称
  spec.connectProxyEndpoints.[N].id
    string    资源id，当type是VPCEP时为VPCEP Service的id
  spec.connectProxyEndpoints.[N].region
    string    资源所在的region
  status.kubernetesVersion
    string    kubernetes版本
  status.conditions.[N].type
    string    状态类型
  status.conditions.[N].status
    string    状态
  status.conditions.[N].observedgeneration
    integer    状态对象的版本
  status.conditions.[N].lastTransitionTime
    string    上次状态更新的时间
  status.conditions.[N].reason
    string    状态原因
  status.conditions.[N].message
    string    状态信息
  status.nodeSummary.totalNum
    integer    集群中所有节点的个数。
  status.nodeSummary.readyNum
    integer    集群中已就绪节点的数量。
  status.resourceSummary.allocatable.{*}
    object    可分配的资源
  status.resourceSummary.allocating.{*}
    object    分配中的资源
  status.resourceSummary.allocated.{*}
    object    已分配的资源
  status.resourceSummary.capacity.{*}
    object    资源总量
  status.endpoints
    object    端点
  status.phase
    string    阶段状态信息
  status.reason
    string    表述上次状况变化的原因
  status.message
    string    上次状态转换的详细信息
  status.arrearFreeze
    string    欠费冻结
  status.policeFreeze
    string    公安冻结
  status.apiEnablements.[N].groupVersion
    string    资源组版本
  status.apiEnablements.[N].resources.[N].name
    string    资源名
  status.apiEnablements.[N].resources.[N].kind
    string    资源类别
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "kind": "Cluster",
  "metadata": {
    "creationTimestamp": "2023-11-02T06:36:14Z",
    "labels": {
      "FeatureGates": "elbv3,SupportClientCertificateRevocation,xGPU"
    },
    "name": "test-cluster",
    "uid": "b0d1ecb5-7947-11ee-9467-0255ac1001bf"
  },
  "spec": {
    "IsDownloadedCert": false,
    "category": "self",
    "city": "150900",
    "clusterGroupID": "bffbb35b-7949-11ee-886c-0255ac100037",
    "connectProxyEndpoints": [
      {
        "id": "5fc05258-f125-48f5-8a0a-a724a37f5ff1",
        "name": "cn-north-4.5fc05258-f125-48f5-8a0a-a724a37f5ff1",
        "region": "cn-north-4",
        "type": "VPCEP"
      }
    ],
    "country": "CN",
    "manageType": "grouped",
    "operatorNamespace": "2cd7ebd02e4743eba4e6342c09e49344",
    "projectID": "b6315dd3d0ff4be5b31a963256794989",
    "projectName": "cn-north-4",
    "provider": "huaweicloud",
    "region": "cn-north-4",
    "syncMode": "",
    "type": "cce"
  },
  "status": {
    "arrearFreeze": "false",
    "conditions": [
      {
        "lastTransitionTime": "2023-11-27T11:05:09+08:00",
        "reason": "ClusterAvailable",
        "status": "True",
        "type": "Ready"
      },
      {
        "lastTransitionTime": "2023-11-27T11:05:09+08:00",
        "reason": "ClusterAvailable",
        "status": "Available",
        "type": "Cluster"
      },
      {
        "lastTransitionTime": "2023-11-14T14:31:58.744215+08:00",
        "status": "Federalized",
        "type": "Federation"
      }
    ],
    "endpoints": [
      {
        "type": "Internal",
        "url": "https://192.168.1.251:5443"
      }
    ],
    "kubernetesVersion": "v1.25",
    "phase": "Available",
    "policeFreeze": "false"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
