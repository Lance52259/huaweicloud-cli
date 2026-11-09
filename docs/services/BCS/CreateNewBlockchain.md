# CreateNewBlockchain

创建BCS服务实例,只支持按需创建

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/blockchains`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_type
    required    string    body    集群类型，可选：CCE集群 [,边缘集群ief](tag:hasief)。
  --create_new_cluster
    required    boolean    body    是否创建新集群，使用已有集群需要填写cce_cluster_info字段中的信息，创建新集群需要填写cce_create_info字段中的信息
  --enterprise_project_id
    required    string    body    BCS服务所属企业项目ID
  --name
    required    string    body    区块链服务名称，支持英文，数字，中文字符和中划线(-)，不能以中划线(-)开头，长度4-24个字符。
  --resource_password
    required    string    body    BCS服务资源、区块链管理密码
  --version_type
    required    integer    body    BCS服务版本类型，可选：[基础版（4），专业版（2），企业版（3）](tag: hws)[基础版（4），专业版（2）](tag: hws_hk)。被邀请方创建时，和邀请方保持一致。
  --bandwidth_size
    optional    integer    body    弹性IP带宽
  --block_info.batch_timeout
    optional    integer    body    区块产生时间（单位：秒），默认2秒
  --block_info.max_message_count
    optional    integer    body    区块包含交易数量，默认500
  --block_info.preferred_maxbytes
    optional    integer    body    区块容量（单位：MB），默认2MB
  --blockchain_type
    optional    string    body    区块链类型，默认私有链，可选：联盟链（union），私有链（private）。被邀请方创建时，和邀请方保持一致。
  --cce_cluster_info.cluster_id
    optional    string    body    集群ID
  --cce_cluster_info.cluster_name
    optional    string    body    集群名称
  --cce_cluster_info.cluster_platform_type
    optional    string    body    集群CPU架构类型：X86（VirtualMachine），ARM（ARM64）
  --cce_create_info.az
    optional    string    body    可用区
  --cce_create_info.cce_flavor
    optional    string    body    CCE集群规格
  --cce_create_info.cluster_platform_type
    optional    string    body    集群CPU架构类型：X86（VirtualMachine），ARM（ARM64）
  --cce_create_info.init_node_pwd
    optional    string    body    节点初始密码
  --cce_create_info.node_flavor
    optional    string    body    集群节点规格ID（支持的规格配置最小为4u8g）
  --cce_create_info.node_num
    optional    integer    body    集群节点数
  --channels.[N].description
    optional    string    body    通道描述
  --channels.[N].name
    optional    string    body    通道名
  --channels.[N].org_names.[N]
    optional    array<string>    body    通道中组织名
  --consensus
    optional    string    body    BCS服务的共识策略，Fabric1.4版本可选：测试策略（solo）、快速拜占庭容错算法（SFLIC）；Fabric2.2版本可选：raft共识算法（etcdraft）、快速拜占庭容错算法（SFLIC）。被邀请方创建时，和邀请方保持一致。
  --couchdb_info.password
    optional    string    body    couchDB密码
  --couchdb_info.user_name
    optional    string    body    couchDB用户名
  --database_type
    optional    string    body    BCS服务数据库类型，包括文件数据库（goleveldb），NoSQL（couchdb），选择couchdb需要填写couchdb_info字段中的信息
  --evs_disk_type
    optional    string    body    云硬盘存储卷类型，volume_type选择evs时必填，可选：普通I/O（SATA），高I/O（SAS），超高I/O（SSD）
  --fabric_version
    optional    string    body    Fabric版本，当前邀请方以及私有链的创建仅可选：2.2 ;被邀请方创建时，和邀请方保持一致，1.4版本服务仅支持1.15及以下版本集群. 默认值为2.2.
  --ief_deploy_mode
    optional    integer    body    IEF集群部署方式，随机部署（0），组织节点绑定（1）。组织节点绑定模式时，peer_orgs 参数必填。组织名和IEF节点名必须一致。
  --ief_nodes_info.[N].id
    optional    string    body    节点ID（注意：应填写IEF节点的ID信息）
  --ief_nodes_info.[N].public_ip_address
    optional    string    body    节点公有IP（弹性IP）
  --ief_nodes_info.[N].status
    optional    string    body    节点状态:"ACTIVE"
  --invitor_infos.blockchain_id
    optional    string    body    邀请方BCS服务实例ID
  --invitor_infos.project_id
    optional    string    body    邀请方项目ID
  --invitor_infos.tenant_id
    optional    string    body    邀请方租户ID
  --is_invitee
    optional    boolean    body    是否是创建被邀请方BCS服务实例，创建被邀请方实例需要同时填写invitor_infos字段中的信息
  --kafka_create_info.az
    optional    string    body    kafka实例可用区
  --kafka_create_info.spec
    optional    string    body    kafka实例规格，可选：mini：基准带宽100MB/s，small：基准带宽300MB/s，middle：基准带宽600MB/s，high：基准带宽1200MB/s
  --kafka_create_info.storage
    optional    integer    body    存储空间(单位：GB），至多9000，mini版至少300，small至少1200，middle至少2400，high至少4800
  --orderer_node_number
    optional    integer    body    共识组织节点数，被邀请方创实例时可不填。购买fabric2.2服务时必填，若共识策略为Raft（CFT），节点数为3；若共识策略为快速拜占庭容错共识算法（FBFT），节点数为4。
  --org_disk_size
    optional    integer    body    节点组织存储容量，[基础版和专业版至少100GB，企业版至少500GB](tag: hws)[基础版和专业版至少100GB](tag: hws_hk)
  --peer_orgs.[N].name
    optional    string    body    组织名称
  --peer_orgs.[N].node_count
    optional    integer    body    组织节点数
  --restful_api_support
    optional    boolean    body    是否添加restful API支持
  --sign_algorithm
    optional    string    body    BCS服务安全机制，可选：ECDSA（ECDSA），国密算法（sm2）
  --tc3_need
    optional    boolean    body    是否添加可信计算平台
  --turbo_info.available_zone
    optional    string    body    可用区，可填空字符串("")。
  --turbo_info.resource_spec_code
    optional    string    body    规格，固定值为“sfs.turbo.standard”
  --turbo_info.share_type
    optional    string    body    共享方式，固定值为“STANDARD”
  --turbo_info.type
    optional    string    body    类型，固定值为“efs-ha”
  --use_eip
    optional    boolean    body    是否使用集群节点弹性IP
  --volume_type
    optional    string    body    CCE集群存储卷类型，根据实际环境可选：云硬盘存储卷（evs），文件存储卷（nfs）, 极速文件存储卷（efs）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCS CreateNewBlockchain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS CreateNewBlockchain --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bandwidth_size": 0,
    "block_info": {
      "batch_timeout": 0,
      "max_message_count": 0,
      "preferred_maxbytes": 0
    },
    "blockchain_type": "string",
    "cce_cluster_info": {
      "cluster_id": "string",
      "cluster_name": "string",
      "cluster_platform_type": "string"
    },
    "cce_create_info": {
      "az": "string",
      "cce_flavor": "string",
      "cluster_platform_type": "string",
      "init_node_pwd": "string",
      "node_flavor": "string",
      "node_num": 0
    },
    "channels": [
      {
        "description": "string",
        "name": "string",
        "org_names": [
          {}
        ]
      }
    ],
    "cluster_type": "string",
    "consensus": "string",
    "couchdb_info": {
      "password": "string",
      "user_name": "string"
    },
    "create_new_cluster": true,
    "database_type": "string",
    "enterprise_project_id": "string",
    "evs_disk_type": "string",
    "fabric_version": "string",
    "ief_deploy_mode": 0,
    "ief_nodes_info": [
      {
        "id": "string",
        "public_ip_address": "string",
        "status": "string"
      }
    ],
    "invitor_infos": {
      "blockchain_id": "string",
      "project_id": "string",
      "tenant_id": "string"
    },
    "is_invitee": true,
    "kafka_create_info": {
      "az": "string",
      "spec": "string",
      "storage": 0
    },
    "name": "string",
    "orderer_node_number": 0,
    "org_disk_size": 0,
    "peer_orgs": [
      {
        "name": "string",
        "node_count": 0
      }
    ],
    "resource_password": "string",
    "restful_api_support": true,
    "sign_algorithm": "string",
    "tc3_need": true,
    "turbo_info": {
      "available_zone": "string",
      "resource_spec_code": "string",
      "share_type": "string",
      "type": "string"
    },
    "use_eip": true,
    "version_type": 0,
    "volume_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCS CreateNewBlockchain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  blockchain_id
    string    服务实例ID
  blockchain_name
    string    服务实例名
  operation_id
    string    操作ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "blockchain_id": "12691561-a50d-5207-6041-7346c90d4499",
  "blockchain_name": "bcs-api",
  "operation_id": "BCSSVC01-03-1617158790255323683"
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
