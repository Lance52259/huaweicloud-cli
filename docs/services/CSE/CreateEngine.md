# CreateEngine

创建微服务引擎，支持创建ServiceComb引擎专享版、注册配置中心、应用网关（公测）。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/enginemgr/engines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    如果不带则默认企业项目为"default"，ID为"0"
  --authType
    required    string    body    ServiceComb引擎专享版与注册配置中心认证方式，RBAC为安全认证，NONE为无认证。
  --flavor
    required    string    body    微服务引擎的规格
  --name
    required    string    body    微服务引擎的名称，名称为字母开头，字母、数字、-组成，且不能以-结尾，3-24个字符。
  --networkId
    required    string    body    微服务引擎子网ID
  --payment
    required    string    body    微服务引擎计费方式，1表示按需
  --specType
    required    string    body    微服务引擎部署类型
  --subnetCidr
    required    string    body    微服务引擎子网划分
  --vpc
    required    string    body    vpc名称
  --auth_cred.pwd
    optional    string    body    开启安全认证的ServiceComb引擎专享版默认root帐号的密码
  --azList.[N]
    optional    array<string>    body    当前局点可用区列表，创建ServiceComb引擎专享版需要填写。
  --capacityProductId
    optional    string    body    容量产品ID
  --description
    optional    string    body    微服务引擎描述，长度0~255。
  --elbid
    optional    string    body    微服务引擎使用的elb的id
  --enginestateInfo.cluster
    optional    boolean    body    集群
  --enginestateInfo.singleEngine
    optional    boolean    body    单引擎
  --enginestateInfo.twinClusters
    optional    boolean    body    双子集群
  --enterpriseProject.created_at
    optional    string    body    企业项目创建时间
  --enterpriseProject.description
    optional    string    body    企业项目描述
  --enterpriseProject.id
    optional    string    body    企业项目id
  --enterpriseProject.label
    optional    string    body    企业项目标签
  --enterpriseProject.name
    optional    string    body    企业项目名称
  --enterpriseProject.status
    optional    integer    body    企业项目状态
  --enterpriseProject.updated_at
    optional    string    body    企业项目升级时间
  --flavorType.availableCpuMemory
    optional    string    body    可用区CPU内存
  --flavorType.availablePrefix
    optional    string    body    可用区前缀
  --flavorType.cloudServiceType
    optional    string    body    云服务类型
  --flavorType.currentflavor
    optional    string    body    当前规格
  --flavorType.disable
    optional    boolean    body    网关是否禁用
  --flavorType.flavor
    optional    string    body    网关规格
  --flavorType.id
    optional    string    body    网关规格id
  --flavorType.licenseAmount
    optional    integer    body    网关证书规模
  --flavorType.linear
    optional    boolean    body    是否为线性
  --flavorType.microGatewayFlavor
    optional    string    body    网关规格
  --flavorType.nodeFlavor.[N]
    optional    array<string>    body    网关节点规格
  --flavorType.nodeLimit
    optional    string    body    网关节点数限制
  --flavorType.spec
    optional    string    body    网关节点类型
  --flavorType.specType
    optional    string    body    引擎类型
  --inputs.{*}
    optional    string    body    引擎附加参数
  --isFree
    optional    boolean    body    微服务引擎是否免费
  --maintenanceConfig.time
    optional    string    body    维护时间
  --maintenanceConfig.zone
    optional    string    body    维护时间的时区
  --periodType
    optional    integer    body    创建阶段类型
  --productId
    optional    string    body    产品ID
  --publicIpId
    optional    string    body    ServiceComb引擎专享版公网地址ID，当前为null
  --resourceParams.isAutoRenew
    optional    integer    body    是否自动刷新
  --subnetName
    optional    string    body    微服务引擎使用的子网名称
  --tags.[N]
    optional    array<string>    body    标签
  --vpcCidr
    optional    string    body    网关vpc划分
  --vpcId
    optional    string    body    vpc标识
```

## 请求示例

1. 执行 `hcloud CSE CreateEngine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE CreateEngine --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "authType": "value",
    "auth_cred": {
      "pwd": "value"
    },
    "azList": [
      {}
    ],
    "capacityProductId": "value",
    "description": "value",
    "elbid": "value",
    "enginestateInfo": {
      "cluster": true,
      "singleEngine": true,
      "twinClusters": true
    },
    "enterpriseProject": {
      "created_at": "value",
      "description": "value",
      "id": "value",
      "label": "value",
      "name": "value",
      "status": 1,
      "updated_at": "value"
    },
    "flavor": "value",
    "flavorType": {
      "availableCpuMemory": "value",
      "availablePrefix": "value",
      "cloudServiceType": "value",
      "currentflavor": "value",
      "disable": true,
      "flavor": "value",
      "id": "value",
      "licenseAmount": 1,
      "linear": true,
      "microGatewayFlavor": "value",
      "nodeFlavor": [
        {}
      ],
      "nodeLimit": "value",
      "spec": "value",
      "specType": "value"
    },
    "inputs": {
      "{*}": "value"
    },
    "isFree": true,
    "maintenanceConfig": {
      "time": "value",
      "zone": "value"
    },
    "name": "value",
    "networkId": "value",
    "payment": "value",
    "periodType": 1,
    "productId": "value",
    "publicIpId": "value",
    "resourceParams": {
      "isAutoRenew": 1
    },
    "specType": "value",
    "subnetCidr": "value",
    "subnetName": "value",
    "tags": [
      {}
    ],
    "vpc": "value",
    "vpcCidr": "value",
    "vpcId": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CSE CreateEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    创建的微服务引擎ID
  name
    string    创建的微服务引擎名称
  jobId
    integer    微服务引擎执行的任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "891bf21a-4024-4f47-b38c-bd259ca8f10a",
  "jobId": 17655,
  "name": "test"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
