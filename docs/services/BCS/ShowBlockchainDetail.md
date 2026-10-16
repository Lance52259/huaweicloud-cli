# ShowBlockchainDetail

查询指定服务实例详细信息

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/blockchains/{{blockchain_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    blockchainID
```

## 请求示例

```bash
hcloud BCS ShowBlockchainDetail --cli-profile=profileName --project_id=value --blockchain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  basic_info.id
    string    BCS服务ID
  basic_info.name
    string    区块链服务名称，支持英文，数字，中文字符和中划线(-)，不能以中划线(-)开头，长度4-24个字符。
  basic_info.version
    string    BCS服务版本信息
  basic_info.service_type
    string    BCS服务的类型，分为：联盟链（union），私有链（private）
  basic_info.purchase_type
    string    BCS服务部署类型，一键部署（onestep），普通部署（normal）
  basic_info.sign_algorithm
    string    BCS服务安全机制，分为ECDSA（ECDSA），国密算法（sm2）
  basic_info.consensus
    string    BCS服务的共识策略，分为测试策略（solo），快速拜占庭容错算法（sflic）,Kafka(kafka)，raft共识算法（etcdraft）
  basic_info.charging_mode
    integer    BCS服务付费模式，分为按需（1）[包周期（0）](tag:onorder)
  basic_info.version_type
    integer    BCS服务版本类型
  basic_info.database_type
    string    BCS服务数据库类型，包括文件数据库（goleveldb），NoSQL（couchdb）
  basic_info.cluster_id
    string    BCS服务所在集群ID
  basic_info.cluster_name
    string    BCS服务所在集群名称
  basic_info.cluster_type
    string    BCS服务的集群类型，分为CCE集群（CCE），IEF集群（ief）
  basic_info.cluster_az
    string    BCS多可用区标示，分为：多可用区（yes），非多可用区（no）
  basic_info.created_time
    string    BCS服务创建时间
  basic_info.deploy_type
    string    BCS服务联盟链下生效，分为邀请方（create），被邀请方（invite）
  basic_info.order_fade_enabled
    boolean    是否允许order老化
  basic_info.is_cross_region
    boolean    BCS服务是否跨region
  basic_info.is_support_rollback
    boolean    BCS服务升级失败，是否支持回滚
  basic_info.is_support_restful
    boolean    BCS服务是否添加RESTful APIs支持，分为支持（true），不支持（false）
  basic_info.is_support_tc3
    boolean    BCS服务是否支持可信计算平台，分为支持（true），不支持（false）
  basic_info.is_old_service
    boolean    区分BCS是否新服务，分为老服务（true），新服务（false）
  basic_info.old_service_version
    string    BCS服务为老服务时，此字段为老服务版本号
  basic_info.agent_portal_addrs.[N]
    array<string>    BCS服务用户数据面agent地址端口列表
  basic_info.status
    string    BCS服务状态，分为正常（Normal），异常（Abnormal），弹性IP异常（EipAbnormal），已冻结（Freeze），休眠中（Hibernation），未知（其余值）
  basic_info.process_status
    string    BCS服务处理状态，分为创建中（IsCreating），升级中（IsUpgrading），扩缩容中（IsScaling），删除中（IsDeleting），添加中（IsAdding）
  basic_info.order_status
    integer    BCS服务为包周期模式时，返回值为0（订单未成功）,1（订单异常）,2（订单正常）
  basic_info.order_fade_cache
    integer    共识节点的老化阈值
  basic_info.deploy_status
    integer    BCS服务部署状态，分为进行中（0），成功（1），失败（2），结束（3）
  basic_info.block_info.batch_timeout
    integer    区块产生时间（单位：秒），默认2秒
  basic_info.block_info.max_message_count
    integer    区块包含交易数量，默认500
  basic_info.block_info.preferred_maxbytes
    integer    区块容量（单位：MB），默认2MB
  basic_info.cluster_platform_type
    string    集群CPU架构类型：X86（VirtualMachine），ARM（ARM64）
  channels.[N].name
    string    通道名
  channels.[N].org_names.[N]
    array<string>    通道中组织名
  channels.[N].org_name_hash.[N]
    array<string>    通道中组织名的哈希值
  channels.[N].peers.{*}.[N]
    array<string>    key:组织名，value:peer节点数组
  peer_info.[N].name
    string    组织名称
  peer_info.[N].node_cnt
    integer    节点数量
  peer_info.[N].status
    string    节点状态，分为创建中（IsCreating），升级中（IsUpgrading），扩缩容中（Adding/IsScaling），删除中（Isdeleting），正常（Normal），异常（AbNormal），未知（其余值）
  peer_info.[N].status_detail
    string    节点状态，形式如：1/1，分母是该组织下节点总数，分子是正常节点个数
  peer_info.[N].pvc_name
    string    节点对应pvc名称
  peer_info.[N].address.[N].domain_port
    string    域名地址
  peer_info.[N].address.[N].ip_port
    string    IP地址
  light_peer_info.[N].name
    string    组织名称
  light_peer_info.[N].node_cnt
    integer    节点数量
  light_peer_info.[N].status
    string    节点状态，分为创建中（IsCreating），升级中（IsUpgrading），扩缩容中（Adding/IsScaling），删除中（Isdeleting），正常（Normal），异常（AbNormal），未知（其余值）
  light_peer_info.[N].status_detail
    string    节点状态，形式如：1/1，分母是该组织下节点总数，分子是正常节点个数
  light_peer_info.[N].pvc_name
    string    节点对应pvc名称
  light_peer_info.[N].address.[N].domain_port
    string    域名地址
  light_peer_info.[N].address.[N].ip_port
    string    IP地址
  orderer_info.name
    string    组织名称
  orderer_info.node_cnt
    integer    节点数量
  orderer_info.status
    string    节点状态，分为创建中（IsCreating），升级中（IsUpgrading），扩缩容中（Adding/IsScaling），删除中（Isdeleting），正常（Normal），异常（AbNormal），未知（其余值）
  orderer_info.status_detail
    string    节点状态，形式如：1/1，分母是该组织下节点总数，分子是正常节点个数
  orderer_info.pvc_name
    string    节点对应pvc名称
  orderer_info.address.[N].domain_port
    string    域名地址
  orderer_info.address.[N].ip_port
    string    IP地址
  couch_db_info.user
    string    couchDB用户名称
  dms_kafka_info.status
    string    状态
  dms_kafka_info.status_detail
    string    状态详情
  dms_kafka_info.order_fade_enabled
    boolean    是否允许order老化
  dms_kafka_info.addr.[N]
    array<string>    Kafka连接地址
  dms_kafka_info.order_fade_enable
    boolean    Kafka模式下，是否开启共识节点老化
  dms_kafka_info.order_fade_cache
    integer    Kafka模式下，开启共识节点后的老化阈值
  ief_info.deploy_mode
    integer    BCS服务边缘节点部署模式，分为：随机模式（0），绑定模式（1）
  sfs_info.pvc_name
    string    BCS服务下的SFS文件系统名称
  sfs_info.name
    string    BCS服务网络存储名称
  sfs_info.addr
    string    BCS服务网络存储地址
  sfs_info.type
    string    BCS服务网络存储类型
  agent_info.name
    string    组织名称
  agent_info.node_cnt
    integer    节点数量
  agent_info.status
    string    节点状态，分为创建中（IsCreating），升级中（IsUpgrading），扩缩容中（Adding/IsScaling），删除中（Isdeleting），正常（Normal），异常（AbNormal），未知（其余值）
  agent_info.status_detail
    string    节点状态，形式如：1/1，分母是该组织下节点总数，分子是正常节点个数
  agent_info.pvc_name
    string    节点对应pvc名称
  agent_info.address.[N].domain_port
    string    域名地址
  agent_info.address.[N].ip_port
    string    IP地址
  restapi_info.name
    string    组织名称
  restapi_info.node_cnt
    integer    节点数量
  restapi_info.status
    string    节点状态，分为创建中（IsCreating），升级中（IsUpgrading），扩缩容中（Adding/IsScaling），删除中（Isdeleting），正常（Normal），异常（AbNormal），未知（其余值）
  restapi_info.status_detail
    string    节点状态，形式如：1/1，分母是该组织下节点总数，分子是正常节点个数
  restapi_info.pvc_name
    string    节点对应pvc名称
  restapi_info.address.[N].domain_port
    string    域名地址
  restapi_info.address.[N].ip_port
    string    IP地址
  evs_pvc_info.{*}.{*}
    string    key:容器实例名称，value:PVC名称
  tc3_taskserver_info.name
    string    组织名称
  tc3_taskserver_info.node_cnt
    integer    节点数量
  tc3_taskserver_info.status
    string    节点状态，分为创建中（IsCreating），升级中（IsUpgrading），扩缩容中（Adding/IsScaling），删除中（Isdeleting），正常（Normal），异常（AbNormal），未知（其余值）
  tc3_taskserver_info.status_detail
    string    节点状态，形式如：1/1，分母是该组织下节点总数，分子是正常节点个数
  tc3_taskserver_info.pvc_name
    string    节点对应pvc名称
  tc3_taskserver_info.address.[N].domain_port
    string    域名地址
  tc3_taskserver_info.address.[N].ip_port
    string    IP地址
  obs_bucket_info.name
    string    OBS桶名称
  obs_bucket_info.addr
    string    OBS桶地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_info": {
    "name": "baas-agent",
    "node_cnt": 0,
    "pvc_name": "",
    "status": "Normal",
    "status_detail": "1/1"
  },
  "basic_info": {
    "agent_portal_addrs": [
      "24.68.213.148:30603"
    ],
    "block_info": {
      "batch_timeout": 2,
      "max_message_count": 500,
      "preferred_maxbytes": 2
    },
    "charging_mode": 1,
    "cluster_az": "",
    "cluster_id": "aaace2ac-c18b-11ea-aefb-0255ac100022",
    "cluster_name": "roma-cluster",
    "cluster_platform_type": "",
    "cluster_type": "",
    "consensus": "sflic",
    "created_time": "2020-07-22T04:03:44Z",
    "database_type": "goleveldb",
    "deploy_status": 0,
    "deploy_type": "",
    "id": "50ca216f-f0e5-ea05-5aee-de8d8f0fb6fa",
    "is_cross_region": false,
    "is_old_service": false,
    "is_support_restful": false,
    "is_support_rollback": false,
    "is_support_tc3": false,
    "name": "bcs-vqf1x5",
    "old_service_version": "",
    "order_fade_cache": 0,
    "order_fade_enabled": false,
    "order_status": 0,
    "process_status": "",
    "purchase_type": "",
    "service_type": "union",
    "sign_algorithm": "ECDSA",
    "status": "Normal",
    "version": "3.0.7",
    "version_type": 3
  },
  "channels": [
    {
      "name": "channel",
      "org_name_hash": [
        "organization:8ba7c7c2e84e57d1f16bd4739245e78aa2b08d3d"
      ],
      "org_names": [
        "organization"
      ],
      "peers": {
        "8ba7c7c2e84e57d1f16bd4739245e78aa2b08d3d": [
          "peer-8ba7c7c2e84e57d1f16bd4739245e78aa2b08d3d-0.peer-8ba7c7c2e84e57d1f16bd4739245e78aa2b08d3d.default.svc.cluster.local",
          "peer-8ba7c7c2e84e57d1f16bd4739245e78aa2b08d3d-1.peer-8ba7c7c2e84e57d1f16bd4739245e78aa2b08d3d.default.svc.cluster.local"
        ]
      }
    }
  ],
  "couch_db_info": {
    "user": ""
  },
  "dms_kafka_info": {
    "order_fade_cache": 0,
    "order_fade_enable": false,
    "status": "",
    "status_detail": ""
  },
  "ief_info": {
    "deploy_mode": 0
  },
  "light_peer_info": [],
  "obs_bucket_info": {
    "addr": "",
    "name": ""
  },
  "orderer_info": {
    "address": [
      {
        "domain_port": "orderer-7d5c1e483233482cfe8c8b003e003da45f07d545-0.orderer-7d5c1e483233482cfe8c8b003e003da45f07d545.default.svc.cluster.local:7050",
        "ip_port": "24.68.213.148:30835"
      },
      {
        "domain_port": "orderer-7d5c1e483233482cfe8c8b003e003da45f07d545-1.orderer-7d5c1e483233482cfe8c8b003e003da45f07d545.default.svc.cluster.local:7050",
        "ip_port": "24.68.213.148:30836"
      },
      {
        "domain_port": "orderer-7d5c1e483233482cfe8c8b003e003da45f07d545-2.orderer-7d5c1e483233482cfe8c8b003e003da45f07d545.default.svc.cluster.local:7050",
        "ip_port": "24.68.213.148:30837"
      },
      {
        "domain_port": "orderer-7d5c1e483233482cfe8c8b003e003da45f07d545-3.orderer-7d5c1e483233482cfe8c8b003e003da45f07d545.default.svc.cluster.local:7050",
        "ip_port": "24.68.213.148:30838"
      }
    ],
    "name": "bcs-vqf1x5-orderer",
    "node_cnt": 4,
    "pvc_name": "",
    "status": "Normal",
    "status_detail": "4/4"
  },
  "peer_info": [
    {
      "name": "organization",
      "node_cnt": 2,
      "pvc_name": "",
      "status": "Normal",
      "status_detail": "2/2"
    }
  ],
  "restapi_info": {
    "name": "",
    "node_cnt": 0,
    "pvc_name": "",
    "status": "",
    "status_detail": ""
  },
  "sfs_info": {
    "addr": "",
    "name": "",
    "pvc_name": "",
    "type": "host"
  },
  "tc3_taskserver_info": {
    "name": "",
    "node_cnt": 0,
    "pvc_name": "",
    "status": "",
    "status_detail": ""
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006005",
  "error_msg": "keyType error, keyType: blok not supported"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
