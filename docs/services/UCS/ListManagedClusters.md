# ListManagedClusters

获取当前租户的CCE集群列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/managedclusters`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    分页获取列表时，页的大小，默认为-1
  --offset
    optional    integer    query    分页获取列表时，起始偏移量，默认为0
  --unimported
    optional    boolean    query    是否已导入到ucs
```

## 请求示例

```bash
hcloud UCS ListManagedClusters --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].kind
    string    API类型，固定值“Cluster”，该值不可修改。
  [N].apiVersion
    string    API版本，固定值“v1”，该值不可修改。
  [N].metadata.uid
    string    资源ID
  [N].metadata.name
    string    资源名称
  [N].metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  [N].metadata.namespace
    string    命名空间
  [N].metadata.labels.{*}
    string    标签
  [N].metadata.annotations.{*}
    string    注解
  [N].metadata.creationTimestamp
    string    创建时间
  [N].metadata.updateTimestamp
    string    更新时间
  [N].metadata.resourceVersion
    string    资源内部版本
  [N].metadata.generation
    string    资源期望状态的代数
  [N].metadata.managedFields.[N].manager
    string    管理者的名称
  [N].metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  [N].metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  [N].metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  [N].metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  [N].metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  [N].metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  [N].metadata.ownerReferences.[N].kind
    string    引用对象的类型
  [N].metadata.ownerReferences.[N].name
    string    引用对象的名称
  [N].metadata.ownerReferences.[N].uid
    string    引用对象的uid
  [N].metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  [N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  [N].spec.syncMode
    string    集群和karmada控制面之间的同步模式
  [N].spec.clusterGroupID
    string    容器舰队id
  [N].spec.manageType
    string    集群类型，取值如下：
    - grouped：在舰队中纳管的集群
    - discrete：未加入舰队的集群
  [N].spec.ruleNamespaces.[N].rules.[N].ruleID
    string    权限策略id
  [N].spec.ruleNamespaces.[N].rules.[N].ruleName
    string    权限策略名字
  [N].spec.ruleNamespaces.[N].namespaces.[N]
    array<string>    命名空间列表
  [N].spec.apiEndpoint
    string    apiserver地址
  [N].spec.secretRef.namespace
    string    资源的命名空间
  [N].spec.secretRef.name
    string    资源名称
  [N].spec.insecureSkipTLSVerification
    boolean    是否跳过https校验
  [N].spec.proxyURL
    string    代理链接
  [N].spec.provider
    string    提供商
  [N].spec.type
    string    类型
  [N].spec.category
    string    类别
  [N].spec.enableDistMgt
    boolean    CCE Turbo集群是否支持管理边缘基础设施。
  [N].spec.region
    string    区域
  [N].spec.country
    string    国家
  [N].spec.city
    string    城市
  [N].spec.projectID
    string    项目id
  [N].spec.projectName
    string    项目名
  [N].spec.zone
    string    地区
  [N].spec.taints.[N].key
    string    键
  [N].spec.taints.[N].value
    string    值
  [N].spec.taints.[N].effect
    string    effect信息
  [N].spec.taints.[N].timeadded
    string    时间戳信息
  [N].spec.IsDownloadedCert
    boolean    是否已经下载过证书
  [N].spec.policyId
    string    策略管理id
  [N].spec.operatorNamespace
    string    集群所属domainID
  [N].spec.connectProxyEndpoints.[N].type
    string    取值：当前仅支持 VPCEP
  [N].spec.connectProxyEndpoints.[N].name
    string    资源名称，当type是VPCEP时为VPCEP Service的名称
  [N].spec.connectProxyEndpoints.[N].id
    string    资源id，当type是VPCEP时为VPCEP Service的id
  [N].spec.connectProxyEndpoints.[N].region
    string    资源所在的region
  [N].status.kubernetesVersion
    string    kubernetes版本
  [N].status.conditions.[N].type
    string    状态类型
  [N].status.conditions.[N].status
    string    状态
  [N].status.conditions.[N].observedgeneration
    integer    状态对象的版本
  [N].status.conditions.[N].lastTransitionTime
    string    上次状态更新的时间
  [N].status.conditions.[N].reason
    string    状态原因
  [N].status.conditions.[N].message
    string    状态信息
  [N].status.nodeSummary.totalNum
    integer    集群中所有节点的个数。
  [N].status.nodeSummary.readyNum
    integer    集群中已就绪节点的数量。
  [N].status.resourceSummary.allocatable.{*}
    object    可分配的资源
  [N].status.resourceSummary.allocating.{*}
    object    分配中的资源
  [N].status.resourceSummary.allocated.{*}
    object    已分配的资源
  [N].status.resourceSummary.capacity.{*}
    object    资源总量
  [N].status.endpoints
    object    端点
  [N].status.phase
    string    阶段状态信息
  [N].status.reason
    string    表述上次状况变化的原因
  [N].status.message
    string    上次状态转换的详细信息
  [N].status.arrearFreeze
    string    欠费冻结
  [N].status.policeFreeze
    string    公安冻结
  [N].status.apiEnablements.[N].groupVersion
    string    资源组版本
  [N].status.apiEnablements.[N].resources.[N].name
    string    资源名
  [N].status.apiEnablements.[N].resources.[N].kind
    string    资源类别
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "apiVersion": "v1",
    "kind": "Cluster",
    "metadata": {
      "creationTimestamp": "2023-11-07T13:34:15Z",
      "labels": {
        "FeatureGates": "elbv3,SupportClientCertificateRevocation,xGPU"
      },
      "name": "cluster-test",
      "uid": "57ef11e7-7d72-11ee-a590-0255ac100b05"
    },
    "spec": {
      "IsDownloadedCert": false,
      "apiEndpoint": "https://cce-internal.cn-north-4.myhuaweicloud.com",
      "category": "self",
      "city": "150900",
      "country": "CN",
      "projectID": "b6315dd3d0ff4be5b31a963256794989",
      "projectName": "cn-north-4",
      "provider": "huaweicloud",
      "region": "cn-north-4",
      "syncMode": "",
      "type": "cce"
    },
    "status": {
      "conditions": [
        {
          "lastTransitionTime": "2023-11-27T12:42:24.182645394+08:00",
          "reason": "ClusterAvailable",
          "status": "True",
          "type": "Ready"
        },
        {
          "lastTransitionTime": "2023-11-27T12:42:24.182646152+08:00",
          "reason": "ClusterAvailable",
          "status": "Available",
          "type": "Cluster"
        }
      ],
      "endpoints": [
        {
          "type": "Internal",
          "url": "https://192.168.1.44:5443"
        }
      ],
      "kubernetesVersion": "v1.27",
      "phase": "Available"
    }
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
