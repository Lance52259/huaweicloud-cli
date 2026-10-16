# ShowEngine

查询微服务引擎详情

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/enginemgr/engines/{{engine_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    如果不带则默认企业项目为"default"，ID为"0"。
  --engine_id
    required    string    path    微服务引擎ID。
```

## 请求示例

```bash
hcloud CSE ShowEngine --cli-profile=profileName --project_id=value --engine_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    微服务引擎ID
  name
    string    微服务引擎名称
  description
    string    微服务引擎描述
  authType
    string    微服务引擎认证类型
  flavor
    string    微服务引擎规格
  payment
    string    微服务引擎计费方式
  version
    string    微服务引擎当前版本
  latestVersion
    string    微服务引擎最新版本
  status
    string    微服务引擎状态
  beDefault
    boolean    engine 是否是默认引擎
  createUser
    string    微服务引擎创建者
  createTime
    integer    微服务引擎创建时间
  cceSpec.id
    integer    微服务引擎CCE规格ID
  cceSpec.engineId
    string    微服务引擎ID
  cceSpec.specType
    string    微服务引擎的集群部署类型
  cceSpec.cluster
    string    微服务引擎的CCE集群信息，目前为null
  cceSpec.clusterId
    string    微服务引擎的CCE集群ID
  cceSpec.clusterNodes.clusterNodes.[N].id
    string    微服务引擎CCE节点ID
  cceSpec.clusterNodes.clusterNodes.[N].az
    string    微服务引擎CCE节点所属可用区
  cceSpec.clusterNodes.clusterNodes.[N].ip
    string    微服务引擎CCE节点IP
  cceSpec.clusterNodes.clusterNodes.[N].label
    string    微服务引擎CCE节点标签
  cceSpec.clusterNodes.clusterNodes.[N].status
    string    微服务引擎CCE节点状态
  cceSpec.flavor
    string    微服务引擎的CCE集群规格
  cceSpec.region
    string    微服务引擎的CCE集群所在region
  cceSpec.version
    string    微服务引擎的CCE集群版本
  cceSpec.extendParam
    string    微服务引擎的CCE集群附加参数
  externalEntrypoint.externalAddress
    string    微服务引擎暴露的IP地址。
  externalEntrypoint.publicAddress
    string    微服务引擎的公网地址。
  externalEntrypoint.serviceEndpoint.{*}.masterEntrypoint
    string    微服务引擎组件的ipv4主接入地址
  externalEntrypoint.serviceEndpoint.{*}.masterEntrypointIpv6
    string    微服务引擎组件的ipv6主接入地址
  externalEntrypoint.serviceEndpoint.{*}.slaveEntrypoint
    string    微服务引擎组件的ipv4备接入地址
  externalEntrypoint.serviceEndpoint.{*}.slaveEntrypointIpv6
    string    微服务引擎组件的ipv6备接入地址
  externalEntrypoint.serviceEndpoint.{*}.type
    string    微服务引擎组件类型
  externalEntrypoint.publicServiceEndpoint.{*}.masterEntrypoint
    string    微服务引擎组件的ipv4主接入地址
  externalEntrypoint.publicServiceEndpoint.{*}.masterEntrypointIpv6
    string    微服务引擎组件的ipv6主接入地址
  externalEntrypoint.publicServiceEndpoint.{*}.slaveEntrypoint
    string    微服务引擎组件的ipv4备接入地址
  externalEntrypoint.publicServiceEndpoint.{*}.slaveEntrypointIpv6
    string    微服务引擎组件的ipv6备接入地址
  externalEntrypoint.publicServiceEndpoint.{*}.type
    string    微服务引擎组件类型
  reference.vpc
    string    vpc名称
  reference.azList.[N]
    array<string>    微服务引擎部署的可用区列表
  reference.networkId
    string    微服务引擎子网网络ID
  reference.subnetCidr
    string    微服务引擎ipv4子网划分
  reference.subnetCidrV6
    string    微服务引擎ipv6子网划分
  reference.subnetGateway
    string    微服务引擎子网网关
  reference.publicIpId
    string    微服务引擎公网地址ID
  reference.serviceLimit
    string    微服务引擎可支持的微服务总数
  reference.instanceLimit
    string    微服务引擎可支持的实例总数
  reference.inputs.{*}
    string    微服务引擎附加参数
  latestJobId
    integer    微服务引擎最近的任务ID
  enterpriseProjectId
    string    微服务引擎所属企业项目ID
  enterpriseProjectName
    string    微服务引擎所属企业项目名称
  engineAdditionalActions.[N]
    array<string>    微服务引擎允许的附加操作
  specType
    string    微服务引擎应用部署类型
  type
    string    微服务引擎类型，CSE表示专享版，NACOS表示注册配置中心，MICROGATEWAY表示网关
  projectId
    string    微服务引擎所属项目ID
  vmIds.[N]
    array<string>    当前引擎在资源租户侧使用的虚拟机 id 列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authType": "NONE",
  "beDefault": true,
  "cceSpec": {
    "cluster": "",
    "clusterId": "41115a6f-912f-11eb-9af9-0255ac100188",
    "clusterNodes": {
      "clusterNodes": [
        {
          "az": "test",
          "id": "c13aaf5c-2192-421c-8e03-522e2b9a06b5",
          "ip": "172.31.25.277",
          "label": "test",
          "status": "Active"
        }
      ]
    },
    "engineId": "891bf21a-4024-4f47-b38c-bd259ca8f10a",
    "extendParam": "",
    "flavor": "string",
    "id": 7465,
    "region": "test",
    "specType": "CCE",
    "version": ""
  },
  "createTime": 1635576800332,
  "createUser": "string",
  "description": "string",
  "engineAdditionalActions": [
    "Noting"
  ],
  "enterpriseProjectId": "0",
  "enterpriseProjectName": "default",
  "externalEntrypoint": {
    "externalAddress": "192.168.0.169",
    "publicAddress": "",
    "publicServiceEndpoint": {
      "serviceCenter": {
        "masterEntrypoint": "",
        "masterEntrypointIpv6": "",
        "slaveEntrypoint": "",
        "slaveEntrypointIpv6": "",
        "type": "REGISTRY"
      }
    },
    "serviceEndpoint": {
      "serviceCenter": {
        "masterEntrypoint": "https://192.168.0.169:30110",
        "masterEntrypointIpv6": "https://[2407:c080:11f0:11:b11d:675c:97ab:65f6]:30110",
        "slaveEntrypoint": "",
        "slaveEntrypointIpv6": "",
        "type": "REGISTRY"
      }
    }
  },
  "flavor": "cse.s1.medium2",
  "id": "891bf21a-4024-4f47-b38c-bd259ca8f10a",
  "latestJobId": 12339,
  "latestVersion": "2.3.4",
  "name": "test",
  "payment": "0",
  "projectId": "string",
  "reference": {
    "azList": [
      "string"
    ],
    "inputs": {
      "is_arm_cluster": "false",
      "nodeFlavor": "s6.large.2"
    },
    "instanceLimit": "200",
    "networkId": "88550801-e892-4f8e-b21b-f7147f604f69",
    "publicIpId": "",
    "serviceLimit": "200",
    "subnetCidr": "192.168.0.0/24",
    "subnetCidrV6": "2407:c080:11f0:11::/64",
    "subnetGateway": "192.168.0.2",
    "vpc": "vpc-test"
  },
  "specType": "CSE2",
  "status": "Creating",
  "type": "CSE",
  "version": "2.3.1",
  "vmIds": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
