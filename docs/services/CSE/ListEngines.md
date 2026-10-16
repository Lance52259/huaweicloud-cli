# ListEngines

查询微服务引擎列表。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/enginemgr/engines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量。
  --type
    optional    string    query    查询所有微服务引擎需要将该值设置为ALL，查询ServiceComb引擎专享版需要将该值设置为CSE，查询注册配置中心需要将该值设置为Nacos，查询网关需要将该值设置为MicroGateway。
```

## 请求示例

```bash
hcloud CSE ListEngines --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    当前符合查询条件的微服务引擎个数
  data.[N].id
    string    微服务引擎的ID
  data.[N].name
    string    引擎的名称
  data.[N].enterpriseProjectId
    string    微服务引擎所属企业项目ID
  data.[N].enterpriseProjectName
    string    微服务引擎所属企业项目名称
  data.[N].type
    string    微服务引擎的类型，CSE为专享版引擎，CSE_Share表示为专业版引擎
  data.[N].description
    string    微服务引擎的描述
  data.[N].flavor
    string    微服务引擎的规格
  data.[N].payment
    string    微服务引擎的计费方式，0表示包周期，1表示按需，2表示免费
  data.[N].authType
    string    微服务引擎的认证方式，RBAC/NONE
  data.[N].status
    string    微服务引擎当前的状态
  data.[N].externalAddress
    string    微服务引擎暴露的IP地址
  data.[N].serviceEndpoint.{*}.masterEntrypoint
    string    微服务引擎组件的ipv4主接入地址
  data.[N].serviceEndpoint.{*}.masterEntrypointIpv6
    string    微服务引擎组件的ipv6主接入地址
  data.[N].serviceEndpoint.{*}.slaveEntrypoint
    string    微服务引擎组件的ipv4备接入地址
  data.[N].serviceEndpoint.{*}.slaveEntrypointIpv6
    string    微服务引擎组件的ipv6备接入地址
  data.[N].serviceEndpoint.{*}.type
    string    微服务引擎组件类型
  data.[N].publicAddress
    string    微服务引擎的公网IP地址
  data.[N].publicServiceEndpoint.{*}.masterEntrypoint
    string    微服务引擎组件的ipv4主接入地址
  data.[N].publicServiceEndpoint.{*}.masterEntrypointIpv6
    string    微服务引擎组件的ipv6主接入地址
  data.[N].publicServiceEndpoint.{*}.slaveEntrypoint
    string    微服务引擎组件的ipv4备接入地址
  data.[N].publicServiceEndpoint.{*}.slaveEntrypointIpv6
    string    微服务引擎组件的ipv6备接入地址
  data.[N].publicServiceEndpoint.{*}.type
    string    微服务引擎组件类型
  data.[N].totalInstance
    integer    微服务引擎可支持的实例总数
  data.[N].usedInstance
    integer    已使用的实例总数
  data.[N].availableInstance
    integer    可用实例总数
  data.[N].version
    string    微服务引擎当前版本
  data.[N].latestVersion
    string    微服务引擎最新版本
  data.[N].createTime
    integer    微服务引擎创建时间
  data.[N].dueTo
    integer    微服务引擎到期时间
  data.[N].latestJobId
    integer    微服务引擎最近的任务ID
  data.[N].engineAdditionalActions.[N]
    array<string>    微服务引擎允许的附加操作
  data.[N].specType
    string    微服务引擎应用部署类型
  data.[N].reference.vpc
    string    vpc名称
  data.[N].reference.azList.[N]
    array<string>    微服务引擎部署的可用区列表
  data.[N].reference.networkId
    string    微服务引擎子网网络ID
  data.[N].reference.subnetCidr
    string    微服务引擎ipv4子网划分
  data.[N].reference.subnetCidrV6
    string    微服务引擎ipv6子网划分
  data.[N].reference.subnetGateway
    string    微服务引擎子网网关
  data.[N].reference.publicIpId
    string    微服务引擎公网地址ID
  data.[N].reference.serviceLimit
    string    微服务引擎可支持的微服务总数
  data.[N].reference.instanceLimit
    string    微服务引擎可支持的实例总数
  data.[N].reference.inputs.{*}
    string    微服务引擎附加参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "authType": "RBAC",
      "availableInstance": 0,
      "createTime": 0,
      "description": "string",
      "dueTo": 0,
      "engineAdditionalActions": [
        "Noting"
      ],
      "enterpriseProjectId": "string",
      "enterpriseProjectName": "string",
      "externalAddress": "string",
      "flavor": "cse.s1.small2",
      "id": "string",
      "latestJobId": 0,
      "latestVersion": "string",
      "name": "string",
      "payment": "string",
      "publicAddress": "string",
      "publicServiceEndpoint": {
        "{*}": {
          "masterEntrypoint": "string",
          "masterEntrypointIpv6": "string",
          "slaveEntrypoint": "string",
          "slaveEntrypointIpv6": "string",
          "type": "REGISTRY"
        }
      },
      "reference": {
        "azList": [
          "string"
        ],
        "inputs": {
          "{*}": "string"
        },
        "instanceLimit": "string",
        "networkId": "string",
        "publicIpId": "string",
        "serviceLimit": "string",
        "subnetCidr": "string",
        "subnetCidrV6": "string",
        "subnetGateway": "string",
        "vpc": "string"
      },
      "serviceEndpoint": {
        "{*}": {
          "masterEntrypoint": "string",
          "masterEntrypointIpv6": "string",
          "slaveEntrypoint": "string",
          "slaveEntrypointIpv6": "string",
          "type": "REGISTRY"
        }
      },
      "specType": "CCE",
      "status": "Creating",
      "totalInstance": 0,
      "type": "CSE",
      "usedInstance": 0,
      "version": "string"
    }
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
