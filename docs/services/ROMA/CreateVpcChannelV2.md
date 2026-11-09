# CreateVpcChannelV2

在服务集成中创建连接私有VPC资源的通道，并在创建API时将后端节点配置为使用这些VPC通道，以便服务集成直接访问私有VPC资源。
> 每个用户默认最多创建200个VPC通道，如需支持更多请联系技术支持调整配额。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/instances/{{instance_id}}/vpc-channels`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --balance_strategy
    required    integer    body    分发算法。
    - 1：加权轮询（wrr）
    - 2：加权最少连接（wleastconn）
    - 3：源地址哈希（source）
    - 4：URI哈希（uri）
  --member_type
    required    string    body    VPC通道的成员类型。[site场景必须修改成IP类型](tag:Site)
    - ip
    - ecs
  --name
    required    string    body    VPC通道的名称。
    
    长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、中划线、下划线组成，且只能以英文或中文开头。
    > 中文字符必须为UTF-8或者unicode编码。
  --port
    required    integer    body    VPC通道中主机的端口号。
    
    取值范围1 ~ 65535。
  --dict_code
    optional    string    body    VPC通道的字典编码
    
    支持英文，数字，特殊字符（-_.）
    
    暂不支持
  --member_groups.[N].dict_code
    optional    string    body    VPC通道后端服务器组的字典编码
    
    支持英文，数字，特殊字符（-_.）
    
    暂不支持
  --member_groups.[N].member_group_name
    optional    string    body    VPC通道后端服务器组名称
  --member_groups.[N].member_group_remark
    optional    string    body    VPC通道后端服务器组描述
  --member_groups.[N].member_group_weight
    optional    integer    body    VPC通道后端服务器组权重值。
    
    当前服务器组存在服务器且此权重值存在时，自动使用此权重值分配权重。
  --member_groups.[N].microservice_labels.[N].label_name
    optional    string    body    标签名称。
    
    以字母或者数字开头和结尾，由字母、数字、连接符('-')、下划线('_')、点号('.')组成且63个字符之内。
  --member_groups.[N].microservice_labels.[N].label_value
    optional    string    body    标签值。
    
    以字母或者数字开头和结尾，由字母、数字、连接符('-')、下划线('_')、点号('.')组成且63个字符之内。
  --member_groups.[N].microservice_port
    optional    integer    body    VPC通道后端服务器组的端口号，仅VPC通道类型为微服务时支持。端口号为0时后端服务器组下的所有地址沿用原来负载端口继承逻辑。
  --member_groups.[N].microservice_version
    optional    string    body    VPC通道后端服务器组的版本，仅VPC通道类型为微服务时支持。
  --members.[N]
    optional    array<string>    body    VPC后端实例列表。
  --microservice_info.cce_info.app_name
    optional    string    body    APP名称
  --microservice_info.cce_info.cluster_id
    optional    string    body    云容器引擎集群编号
  --microservice_info.cce_info.label_key
    optional    string    body    标签名
  --microservice_info.cce_info.label_value
    optional    string    body    标签值
  --microservice_info.cce_info.namespace
    optional    string    body    命名空间
  --microservice_info.cce_info.workload_type
    optional    string    body    工作负载类型
     - deployment：无状态负载
     - statefulset：有状态负载
     - daemonset：守护进程集
  --microservice_info.cse_info.engine_id
    optional    string    body    微服务引擎编号
  --microservice_info.cse_info.service_id
    optional    string    body    微服务编号
  --microservice_info.service_type
    optional    string    body    微服务类型：
    - CSE：CSE微服务注册中心
    - CCE：CCE云容器引擎（暂不支持）
  --type
    optional    integer    body    vpc通道类型，默认为服务器类型。
    - 2：服务器类型
    - 3：微服务类型
  --vpc_health_config.enable_client_ssl
    optional    boolean    body    是否开启双向认证。若开启，则使用实例配置中的backend_client_certificate配置项的证书
  --vpc_health_config.http_code
    optional    string    body    检查目标HTTP响应时，判断成功使用的HTTP响应码。取值范围为100到599之前的任意整数值，支持如下三种格式：
    - 多个值，如：200,201,202
    - 一系列值，如：200-299
    - 组合值，如：201,202,210-299
    protocol = http时必选
  --vpc_health_config.method
    optional    string    body    健康检查时的请求方法
  --vpc_health_config.path
    optional    string    body    健康检查时的目标路径。protocol = http或https时必选
  --vpc_health_config.port
    optional    integer    body    健康检查的目标端口，缺少或port = 0时为VPC中主机的端口号。
    
    若此端口存在非0值，则使用此端口进行健康检查。
  --vpc_health_config.protocol
    optional    string    body    使用以下协议，对VPC中主机执行健康检查：
    - TCP
    - HTTP
    - HTTPS
  --vpc_health_config.status
    optional    integer    body    健康检查状态
      - 1：可用
      - 2：不可用
  --vpc_health_config.threshold_abnormal
    optional    integer    body    异常阈值。判定VPC通道中主机异常的依据为：连续检查x失败，x为您设置的异常阈值。
  --vpc_health_config.threshold_normal
    optional    integer    body    正常阈值。判定VPC通道中主机正常的依据为：连续检查x成功，x为您设置的正常阈值。
  --vpc_health_config.time_interval
    optional    integer    body    间隔时间：连续两次检查的间隔时间，单位为秒。必须大于timeout字段取值。
  --vpc_health_config.timeout
    optional    integer    body    超时时间：检查期间，无响应的时间，单位为秒。必须小于time_interval字段取值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateVpcChannelV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateVpcChannelV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "balance_strategy": 1,
    "dict_code": "string",
    "member_groups": [
      {
        "dict_code": "string",
        "member_group_name": "string",
        "member_group_remark": "string",
        "member_group_weight": 0,
        "microservice_labels": [
          {
            "label_name": "clusterid",
            "label_value": "c429700c-5dc4-482a-9c0e-99f6c0635113"
          }
        ],
        "microservice_port": 80,
        "microservice_version": "string"
      }
    ],
    "member_type": "ip",
    "members": [
      {}
    ],
    "microservice_info": {
      "cce_info": {
        "app_name": "default",
        "cluster_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
        "label_key": "default",
        "label_value": "default",
        "namespace": "default",
        "workload_type": "deployment"
      },
      "cse_info": {
        "engine_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
        "service_id": "92919f98fba80c2df13cc285c983946c90e635ff"
      },
      "service_type": "CSE"
    },
    "name": "string",
    "port": 0,
    "type": 2,
    "vpc_health_config": {
      "enable_client_ssl": true,
      "http_code": "string",
      "method": "GET",
      "path": "string",
      "port": 0,
      "protocol": "TCP",
      "status": 1,
      "threshold_abnormal": 0,
      "threshold_normal": 0,
      "time_interval": 0,
      "timeout": 0
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA CreateVpcChannelV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  name
    string    VPC通道的名称。
    
    长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、中划线、下划线组成，且只能以英文或中文开头。
    > 中文字符必须为UTF-8或者unicode编码。
  port
    integer    VPC通道中主机的端口号。
    
    取值范围1 ~ 65535。
  balance_strategy
    integer    分发算法。
    - 1：加权轮询（wrr）
    - 2：加权最少连接（wleastconn）
    - 3：源地址哈希（source）
    - 4：URI哈希（uri）
  member_type
    string    VPC通道的成员类型。[site场景必须修改成IP类型](tag:Site)
    - ip
    - ecs
  type
    integer    vpc通道类型，默认为服务器类型。
    - 2：服务器类型
    - 3：微服务类型
  dict_code
    string    VPC通道的字典编码
    
    支持英文，数字，特殊字符（-_.）
    
    暂不支持
  create_time
    string    VPC通道的创建时间
  id
    string    VPC通道的编号
  status
    integer    VPC通道的状态。
    - 1：正常
    - 2：异常
  member_groups.[N]
    array<string>    后端云服务器组列表。[暂不支持。](tag:Site)
  microservice_info.id
    string    微服务编号
  microservice_info.instance_id
    string    实例编号
  microservice_info.service_type
    string    微服务类型：
    - CSE：CSE微服务注册中心
    - CCE：CCE云容器引擎（暂不支持）
  microservice_info.cse_info.engine_id
    string    微服务引擎编号
  microservice_info.cse_info.service_id
    string    微服务编号
  microservice_info.cse_info.engine_name
    string    微服务引擎名称
  microservice_info.cse_info.service_name
    string    微服务名称
  microservice_info.cse_info.register_address
    string    注册中心地址
  microservice_info.cse_info.cse_app_id
    string    微服务所属的应用
  microservice_info.cse_info.version
    string    微服务的版本，已废弃，通过后端服务器组中的版本承载。
  microservice_info.cce_info.cluster_id
    string    云容器引擎集群编号
  microservice_info.cce_info.namespace
    string    命名空间
  microservice_info.cce_info.workload_type
    string    工作负载类型
     - deployment：无状态负载
     - statefulset：有状态负载
     - daemonset：守护进程集
  microservice_info.cce_info.app_name
    string    APP名称
  microservice_info.cce_info.label_key
    string    标签名
  microservice_info.cce_info.label_value
    string    标签值
  microservice_info.cce_info.cluster_name
    string    云容器引擎集群名称
  microservice_info.update_time
    string    微服务更新时间
  microservice_info.create_time
    string    微服务创建时间
  type
    integer    vpc通道类型：[暂不支持](tag:Site)
    
    [2：BUILTIN通道类型](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)
    
    [3：微服务类型](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "balance_strategy": 1,
  "create_time": "2020-07-23T07:11:57.244829604Z",
  "dict_code": "",
  "id": "105c6902457144a4820dff8b1ad63331",
  "member_groups": [
    {
      "create_time": "2020-07-23T07:11:57.244829604Z",
      "member_group_id": "c1ce135c705c4066853a0460b318fe16",
      "member_group_name": "test",
      "member_group_remark": "remark",
      "member_group_weight": 1,
      "microservice_port": 0,
      "microservice_version": "",
      "update_time": "2020-07-23T07:11:57.244829604Z"
    },
    {
      "create_time": "2020-07-23T07:11:57.244829604Z",
      "member_group_id": "c1ce135c705c4066853a0460b318fe17",
      "member_group_name": "default",
      "member_group_remark": "remark",
      "member_group_weight": 2,
      "microservice_port": 0,
      "microservice_version": "",
      "update_time": "2020-07-23T07:11:57.244829604Z"
    }
  ],
  "member_type": "ip",
  "microservice_info": {
    "cce_info": {
      "app_name": "",
      "cluster_id": "",
      "cluster_name": "",
      "namespace": "",
      "workload_type": ""
    },
    "create_time": "",
    "cse_info": {
      "cse_app_id": "",
      "engine_id": "",
      "engine_name": "",
      "register_address": "",
      "service_id": "",
      "service_name": "",
      "version": ""
    },
    "id": "",
    "instance_id": "",
    "service_type": "",
    "update_time": ""
  },
  "name": "VPC_demo",
  "port": 22,
  "status": 1,
  "type": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2001",
  "error_msg": "The request parameters must be specified, parameter name:members"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620e"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
