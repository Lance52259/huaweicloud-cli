# ShowClusterList

获取集群信息列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/clusters`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --category
    optional    string    query    获取特定category的集群。
  --clustergroupid
    optional    string    query    容器舰队ID。不填会返回用户所有集群，填了之后会返回属于该容器舰队的集群。
  --clusterids
    optional    string    query    集群ID。多个ID以英文逗号分隔。
  --enablestatus
    optional    boolean    query    是否获取集群的资源信息。不填或者填写为true为获取集群资源汇总信息，置为false为不获取集群状态信息；缺省值为true
  --limit
    optional    integer    query    分页获取列表时，页的大小，默认为-1
  --managetype
    optional    string    query    获取集群列表时，根据集群类型筛选，不传参时默认为 all ，支持 all ，grouped，discrete 三种类型。
    - grouped：在舰队中纳管的集群
    - discrete：未加入舰队的集群
    - all：所有集群
  --offset
    optional    integer    query    分页获取列表时，起始偏移量，默认为0
  --order
    optional    string    query    分页获取列表时，排序方向，支持 desc 和 asc
  --order_by
    optional    string    query    分页获取列表时，排序参数，支持 create_at 和 update_at
```

## 请求示例

1. 执行 `hcloud UCS ShowClusterList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS ShowClusterList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "category": "value",
    "clustergroupid": "value",
    "clusterids": "value",
    "enablestatus": true,
    "limit": 1,
    "managetype": "value",
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud UCS ShowClusterList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].kind
    string    API类型，固定值“Cluster”，该值不可修改。
  items.[N].apiVersion
    string    API版本，固定值“v1”，该值不可修改。
  items.[N].metadata.uid
    string    资源ID
  items.[N].metadata.name
    string    资源名称
  items.[N].metadata.generateName
    string    当未提供name时，服务器使用的前缀来生成唯一名称
  items.[N].metadata.namespace
    string    命名空间
  items.[N].metadata.labels.{*}
    string    标签
  items.[N].metadata.annotations.{*}
    string    注解
  items.[N].metadata.creationTimestamp
    string    创建时间
  items.[N].metadata.updateTimestamp
    string    更新时间
  items.[N].metadata.resourceVersion
    string    资源内部版本
  items.[N].metadata.generation
    string    资源期望状态的代数
  items.[N].metadata.managedFields.[N].manager
    string    管理者的名称
  items.[N].metadata.managedFields.[N].operation
    string    记录导致此条目创建的操作类型，只能是 Apply 或 Update 两种操作类型
  items.[N].metadata.managedFields.[N].apiVersion
    string    该管理者定义字段时所依据的资源 API 版本
  items.[N].metadata.managedFields.[N].time
    string    此管理条目被创建或最后一次更新的时间戳
  items.[N].metadata.managedFields.[N].fieldsType
    string    固定为 "FieldsV1"，标记字段结构格式
  items.[N].metadata.managedFields.[N].fieldsV1
    object    用于存储实际被管理的字段信息
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    标识引用对象的API版本
  items.[N].metadata.ownerReferences.[N].kind
    string    引用对象的类型
  items.[N].metadata.ownerReferences.[N].name
    string    引用对象的名称
  items.[N].metadata.ownerReferences.[N].uid
    string    引用对象的uid
  items.[N].metadata.ownerReferences.[N].controller
    boolean    如果为true，表示该引用指向管理该资源的控制器
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    当为true且拥有者有名为"foregroundDeletion"的finalizer 时，会阻止拥有者被删除，直到这个引用被移除
  items.[N].spec.syncMode
    string    集群和karmada控制面之间的同步模式
  items.[N].spec.clusterGroupID
    string    容器舰队id
  items.[N].spec.manageType
    string    集群类型，取值如下：
    - grouped：在舰队中纳管的集群
    - discrete：未加入舰队的集群
  items.[N].spec.ruleNamespaces.[N].rules.[N].ruleID
    string    权限策略id
  items.[N].spec.ruleNamespaces.[N].rules.[N].ruleName
    string    权限策略名字
  items.[N].spec.ruleNamespaces.[N].namespaces.[N]
    array<string>    命名空间列表
  items.[N].spec.apiEndpoint
    string    apiserver地址
  items.[N].spec.secretRef.namespace
    string    资源的命名空间
  items.[N].spec.secretRef.name
    string    资源名称
  items.[N].spec.insecureSkipTLSVerification
    boolean    是否跳过https校验
  items.[N].spec.proxyURL
    string    代理链接
  items.[N].spec.provider
    string    提供商
  items.[N].spec.type
    string    类型
  items.[N].spec.category
    string    类别
  items.[N].spec.enableDistMgt
    boolean    CCE Turbo集群是否支持管理边缘基础设施。
  items.[N].spec.region
    string    区域
  items.[N].spec.country
    string    国家
  items.[N].spec.city
    string    城市
  items.[N].spec.projectID
    string    项目id
  items.[N].spec.projectName
    string    项目名
  items.[N].spec.zone
    string    地区
  items.[N].spec.taints.[N].key
    string    键
  items.[N].spec.taints.[N].value
    string    值
  items.[N].spec.taints.[N].effect
    string    effect信息
  items.[N].spec.taints.[N].timeadded
    string    时间戳信息
  items.[N].spec.IsDownloadedCert
    boolean    是否已经下载过证书
  items.[N].spec.policyId
    string    策略管理id
  items.[N].spec.operatorNamespace
    string    集群所属domainID
  items.[N].spec.connectProxyEndpoints.[N].type
    string    取值：当前仅支持 VPCEP
  items.[N].spec.connectProxyEndpoints.[N].name
    string    资源名称，当type是VPCEP时为VPCEP Service的名称
  items.[N].spec.connectProxyEndpoints.[N].id
    string    资源id，当type是VPCEP时为VPCEP Service的id
  items.[N].spec.connectProxyEndpoints.[N].region
    string    资源所在的region
  items.[N].status.kubernetesVersion
    string    kubernetes版本
  items.[N].status.conditions.[N].type
    string    状态类型
  items.[N].status.conditions.[N].status
    string    状态
  items.[N].status.conditions.[N].observedgeneration
    integer    状态对象的版本
  items.[N].status.conditions.[N].lastTransitionTime
    string    上次状态更新的时间
  items.[N].status.conditions.[N].reason
    string    状态原因
  items.[N].status.conditions.[N].message
    string    状态信息
  items.[N].status.nodeSummary.totalNum
    integer    集群中所有节点的个数。
  items.[N].status.nodeSummary.readyNum
    integer    集群中已就绪节点的数量。
  items.[N].status.resourceSummary.allocatable.{*}
    object    可分配的资源
  items.[N].status.resourceSummary.allocating.{*}
    object    分配中的资源
  items.[N].status.resourceSummary.allocated.{*}
    object    已分配的资源
  items.[N].status.resourceSummary.capacity.{*}
    object    资源总量
  items.[N].status.endpoints
    object    端点
  items.[N].status.phase
    string    阶段状态信息
  items.[N].status.reason
    string    表述上次状况变化的原因
  items.[N].status.message
    string    上次状态转换的详细信息
  items.[N].status.arrearFreeze
    string    欠费冻结
  items.[N].status.policeFreeze
    string    公安冻结
  items.[N].status.apiEnablements.[N].groupVersion
    string    资源组版本
  items.[N].status.apiEnablements.[N].resources.[N].name
    string    资源名
  items.[N].status.apiEnablements.[N].resources.[N].kind
    string    资源类别
  total
    integer    集群总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
