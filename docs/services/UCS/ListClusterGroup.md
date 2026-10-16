# ListClusterGroup

获取所有容器舰队信息

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/clustergroups`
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
  --order
    optional    string    query    分页获取列表时，排序方向，支持 desc 和 asc
  --order_by
    optional    string    query    分页获取列表时，排序参数，支持 create_at 和 update_at
```

## 请求示例

1. 执行 `hcloud UCS ListClusterGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS ListClusterGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud UCS ListClusterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].kind
    string    API类型，固定值"ClusterGroup"，该值不可修改。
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
  items.[N].spec.ruleNamespaces.[N]
    array<string>    权限策略关联的命名空间列表
  items.[N].spec.federationId
    string    舰队启用联邦ID
  items.[N].spec.description
    string    描述信息
  items.[N].spec.dnsSuffix.[N]
    array<string>    舰队对应联邦的DNS后缀，开启联邦后可见
  items.[N].spec.federationExpirationTimestamp
    string    联邦到期时间戳
  items.[N].spec.policyId
    string    策略管理id
  items.[N].spec.federationVersion
    string    舰队启用联邦的版本
  items.[N].spec.connectGatewayEndpoints.[N].type
    string    取值：当前仅支持 VPCEP
  items.[N].spec.connectGatewayEndpoints.[N].name
    string    资源名称，当type是VPCEP时为VPCEP Service的名称
  items.[N].spec.connectGatewayEndpoints.[N].id
    string    资源id，当type是VPCEP时为VPCEP Service的id
  items.[N].spec.connectGatewayEndpoints.[N].region
    string    资源所在的region
  items.[N].status.conditions.[N].type
    string    类型。
    - Federation：舰队启用联邦状态类型
    - Policy：权限策略
  items.[N].status.conditions.[N].status
    string    舰队启用的联邦或权限策略的状态
  items.[N].status.conditions.[N].reason
    string    状态原因
  items.[N].status.conditions.[N].message
    string    状态信息
  items.[N].status.conditions.[N].lastTransitionTime
    string    状态更新时间
  total
    integer    所有页的结果的总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "apiVersion": "v1",
      "kind": "ClusterGroup",
      "metadata": {
        "creationTimestamp": "2023-11-02 06:33:35.558128 +0000 UTC",
        "name": "cluster-test",
        "uid": "bffbb35b-7949-11ee-886c-0255ac100037",
        "updateTimestamp": "2023-11-14 06:20:20.446476 +0000 UTC"
      },
      "spec": {
        "connectGatewayEndpoints": [
          {
            "id": "5fc05258-f125-48f5-8a0a-a724a37f5ff1",
            "name": "cn-north-4.5fc05258-f125-48f5-8a0a-a724a37f5ff1",
            "region": "cn-north-4",
            "type": "VPCEP"
          }
        ],
        "dnsSuffix": [
          "www.oidc.com"
        ],
        "federationId": "e2f27cc6-82b5-11ee-84e3-0255ac100032",
        "federationVersion": "v1.7.0-t1109"
      },
      "status": {
        "conditions": [
          {
            "lastTransitionTime": "0001-01-01T00:00:00Z",
            "message": "component volcano-scheduler is unhealthy",
            "reason": "FederationUnavailable",
            "status": "Unavailable",
            "type": "Federation"
          }
        ]
      }
    },
    {
      "apiVersion": "v1",
      "kind": "ClusterGroup",
      "metadata": {
        "creationTimestamp": "2023-07-15 03:25:39.253589 +0000 UTC",
        "name": "cluster-dev",
        "uid": "4557ad49-22bf-11ee-b0c9-0255ac10004b",
        "updateTimestamp": "2023-10-19 11:52:14.509405 +0000 UTC"
      },
      "spec": {},
      "status": {}
    },
    {
      "apiVersion": "v1",
      "kind": "ClusterGroup",
      "metadata": {
        "creationTimestamp": "2023-01-31 01:17:44.309185 +0000 UTC",
        "name": "test0131",
        "uid": "108f5981-a105-11ed-a23e-0255ac100032",
        "updateTimestamp": "2023-06-29 01:02:28.78095 +0000 UTC"
      },
      "spec": {},
      "status": {}
    }
  ],
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
