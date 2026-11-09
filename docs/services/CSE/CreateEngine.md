# CreateEngine

创建微服务引擎，支持创建ServiceComb引擎专享版、注册配置中心、应用网关（公测）。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/enginemgr/engines`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSE CreateEngine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE CreateEngine --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "authType": "RBAC",
    "auth_cred": {
      "pwd": "string"
    },
    "azList": [
      {}
    ],
    "capacityProductId": "string",
    "description": "string",
    "elbid": "string",
    "enginestateInfo": {
      "cluster": true,
      "singleEngine": true,
      "twinClusters": true
    },
    "enterpriseProject": {
      "created_at": "string",
      "description": "string",
      "id": "string",
      "label": "string",
      "name": "string",
      "status": 0,
      "updated_at": "string"
    },
    "flavor": "cse.s1.small2",
    "flavorType": {
      "availableCpuMemory": "string",
      "availablePrefix": "string",
      "cloudServiceType": "string",
      "currentflavor": "string",
      "disable": true,
      "flavor": "string",
      "id": "string",
      "licenseAmount": 0,
      "linear": true,
      "microGatewayFlavor": "string",
      "nodeFlavor": [
        {}
      ],
      "nodeLimit": "string",
      "spec": "string",
      "specType": "string"
    },
    "inputs": {
      "{*}": "value"
    },
    "isFree": true,
    "maintenanceConfig": {
      "time": "string",
      "zone": "string"
    },
    "name": "string",
    "networkId": "string",
    "payment": 1,
    "periodType": 0,
    "productId": "string",
    "publicIpId": "string",
    "resourceParams": {
      "isAutoRenew": 0
    },
    "specType": "CSE2",
    "subnetCidr": "string",
    "subnetName": "string",
    "tags": [
      {}
    ],
    "vpc": "string",
    "vpcCidr": "string",
    "vpcId": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSE CreateEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
