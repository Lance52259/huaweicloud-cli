# UpdateVpcChannelV2

更新指定VPC通道的参数

使用传入的后端实例列表对VPC通道进行全量覆盖，如果后端实例列表为空，则会全量删除已有的后端实例；

使用传入的后端服务器组列表对VPC通道进行全量覆盖，如果后端服务器组列表为空，则会全量删除已有的服务器组；

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --vpc_channel_id
    required    string    path    VPC通道的编号
  --balance_strategy
    required    integer    body    分发算法。
    - 1：加权轮询（wrr）
    - 2：加权最少连接（wleastconn）
    - 3：源地址哈希（source）
    - 4：URI哈希（uri）
  --member_type
    required    string    body    VPC通道的成员类型。
    - ip
    - ecs
  --name
    required    string    body    VPC通道的名称。
    
    长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、中划线、下划线、点组成，且只能以英文或中文开头。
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
    optional    string    body    VPC通道后端服务器组名称。支持汉字、英文、数字、下划线、中划线、点，且只能以英文和汉字开头，3-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --member_groups.[N].member_group_remark
    optional    string    body    VPC通道后端服务器组描述。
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
  --member_groups.[N].reference_vpc_channel_id
    optional    string    body    引用的负载通道编号，仅VPC通道类型为引用类型（vpc_channel_type=reference）时支持。
  --members.[N]
    optional    array<string>    body    VPC后端实例列表。
    
    对于引用负载通道类型的负载通道，不会使用此字段新增或更新后端实例。
  --microservice_info.cce_info.app_name
    optional    string    body    APP名称。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --microservice_info.cce_info.cluster_id
    optional    string    body    云容器引擎集群编号
  --microservice_info.cce_info.label_key
    optional    string    body    服务标识名。支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号，且只能以英文、汉字和数字开头，1-64个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --microservice_info.cce_info.label_value
    optional    string    body    服务标识值。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --microservice_info.cce_info.namespace
    optional    string    body    命名空间
  --microservice_info.cce_info.workload_type
    optional    string    body    工作负载类型
     - deployment：无状态负载
     - statefulset：有状态负载
     - daemonset：守护进程集
  --microservice_info.cce_service_info.cluster_id
    optional    string    body    云容器引擎集群编号
  --microservice_info.cce_service_info.namespace
    optional    string    body    命名空间。1-63字符。只能包含小写字母、数字，以及 '-'，必须以字母开头，必须以字母数字结尾。
  --microservice_info.cce_service_info.service_name
    optional    string    body    Service名称。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --microservice_info.cse_info.engine_id
    optional    string    body    微服务引擎编号
  --microservice_info.cse_info.service_id
    optional    string    body    微服务编号
  --microservice_info.nacos_info.cluster_name
    optional    string    body    集群名称，默认为DEFAULT。由字母、数字、连接符('-')、下划线('_')组成且64个字符之内。
  --microservice_info.nacos_info.group_name
    optional    string    body    分组名称，默认为DEFAULT_GROUP。由字母、数字、连接符('-')、下划线('_')、点号('.')、冒号(':')组成且128个字符之内。
  --microservice_info.nacos_info.namespace
    optional    string    body    命名空间ID，当选择默认命名空间public时，此项为空。由字母、数字、连接符('-')、下划线('_')组成且64个字符之内。
  --microservice_info.nacos_info.server_config.[N].grpc_port
    optional    integer    body    nacos服务端gRPC端口号，默认为port+1000。取值范围1 ~ 65535。
  --microservice_info.nacos_info.server_config.[N].ip_address
    optional    string    body    nacos服务端IP地址。不包含中文字符。
  --microservice_info.nacos_info.server_config.[N].port
    optional    integer    body    nacos服务端端口号。取值范围1 ~ 65535。
  --microservice_info.nacos_info.service_name
    optional    string    body    微服务名称。不包含中文和@@，不得以@开头，512个字符以内。
  --microservice_info.nacos_info.user_info.password
    optional    string    body    nacos密码。
  --microservice_info.nacos_info.user_info.user_name
    optional    string    body    nacos用户名。
  --microservice_info.service_type
    optional    string    body    微服务类型。
    - CSE：CSE微服务注册中心
    - CCE：CCE云容器引擎（工作负载）
    - CCE_SERVICE：CCE云容器引擎（Service）（暂不支持）
    - NACOS：nacos注册中心，nacos_info必填
  --type
    optional    integer    body    vpc通道类型，默认为服务器类型。
    - 2：服务器类型
    - 3：微服务类型
    
    当vpc_channel_type字段为空时，负载通道类型由type字段控制：
    当type不为3或microservice_info为空，VCP通道类型默认为服务器类型。
    当type=3，microservice_info不为空，VPC通道类型为微服务类型。
    
    修改负载通道时vpc通道类型不会修改，直接使用原有的vpc通道类型。
    
    请优先使用vpc_channel_type字段指定负载通道类型。
  --vpc_channel_type
    optional    string    body    vpc通道类型。
    - builtin：服务器类型
    - microservice： 微服务类型
    - reference：引用负载通道类型
    
    当vpc_channel_type为空时，负载通道类型取决于type字段的取值。
    当vpc_channel_type不为空，但type字段非空或不为0时，当vpc_channel_type的指定类型与type字段指定的类型冲突时会校验报错。
    当vpc_channel_type不为空，且type字段为空或等于0时，直接使用vpc_channel_type字段的值指定负载通道类型。
    
    修改负载通道时vpc通道类型不会修改，直接使用原有的vpc通道类型。
  --vpc_health_config.enable_client_ssl
    optional    boolean    body    是否开启双向认证。如果开启，则使用实例配置中的backend_client_certificate配置项的证书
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
    
    如果此端口存在非0值，则使用此端口进行健康检查。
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

执行 `hcloud APIG UpdateVpcChannelV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateVpcChannelV2/v2 --skeleton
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
        "microservice_version": "string",
        "reference_vpc_channel_id": "string"
      }
    ],
    "member_type": "ip",
    "members": [
      {}
    ],
    "microservice_info": {
      "cce_info": {
        "app_name": "name",
        "cluster_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
        "label_key": "app",
        "label_value": "value",
        "namespace": "default",
        "workload_type": "deployment"
      },
      "cce_service_info": {
        "cluster_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
        "namespace": "default",
        "service_name": "name"
      },
      "cse_info": {
        "engine_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
        "service_id": "92919f98fba80c2df13cc285c983946c90e635ff"
      },
      "nacos_info": {
        "cluster_name": "string",
        "group_name": "string",
        "namespace": "e525eafa-f7d7-4029-83d9-008937f9d468",
        "server_config": [
          {
            "grpc_port": 0,
            "ip_address": "127.0.0.1",
            "port": 0
          }
        ],
        "service_name": "string",
        "user_info": {
          "password": "string",
          "user_name": "string"
        }
      },
      "service_type": "CSE"
    },
    "name": "string",
    "port": 0,
    "type": 2,
    "vpc_channel_type": "reference",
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
    "project_id": "value",
    "vpc_channel_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG UpdateVpcChannelV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    VPC通道的名称。
    
    长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、中划线、下划线、点组成，且只能以英文或中文开头。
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
    string    VPC通道的成员类型。
    - ip
    - ecs
  type
    integer    vpc通道类型，默认为服务器类型。
    - 2：服务器类型
    - 3：微服务类型
    
    当vpc_channel_type字段为空时，负载通道类型由type字段控制：
    当type不为3或microservice_info为空，VCP通道类型默认为服务器类型。
    当type=3，microservice_info不为空，VPC通道类型为微服务类型。
    
    修改负载通道时vpc通道类型不会修改，直接使用原有的vpc通道类型。
    
    请优先使用vpc_channel_type字段指定负载通道类型。
  vpc_channel_type
    string    vpc通道类型。
    - builtin：服务器类型
    - microservice： 微服务类型
    - reference：引用负载通道类型
    
    当vpc_channel_type为空时，负载通道类型取决于type字段的取值。
    当vpc_channel_type不为空，但type字段非空或不为0时，当vpc_channel_type的指定类型与type字段指定的类型冲突时会校验报错。
    当vpc_channel_type不为空，且type字段为空或等于0时，直接使用vpc_channel_type字段的值指定负载通道类型。
    
    修改负载通道时vpc通道类型不会修改，直接使用原有的vpc通道类型。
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
    array<string>    后端云服务器组列表。
  microservice_info.id
    string    微服务编号
  microservice_info.instance_id
    string    实例编号
  microservice_info.service_type
    string    微服务类型。
    - CSE：CSE微服务注册中心
    - CCE：CCE云容器引擎（工作负载）
    - CCE_SERVICE：CCE云容器引擎（Service）（暂不支持）
    - NACOS：nacos引擎，nacos_info必填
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
    string    APP名称。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  microservice_info.cce_info.label_key
    string    服务标识名。支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号，且只能以英文、汉字和数字开头，1-64个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  microservice_info.cce_info.label_value
    string    服务标识值。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  microservice_info.cce_info.cluster_name
    string    云容器引擎集群名称
  microservice_info.cce_service_info.cluster_id
    string    云容器引擎集群编号
  microservice_info.cce_service_info.namespace
    string    命名空间。1-63字符。只能包含小写字母、数字，以及 '-'，必须以字母开头，必须以字母数字结尾。
  microservice_info.cce_service_info.service_name
    string    Service名称。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  microservice_info.cce_service_info.cluster_name
    string    云容器引擎集群名称
  microservice_info.nacos_info.namespace
    string    命名空间ID，当选择默认命名空间public时，此项为空。由字母、数字、连接符('-')、下划线('_')组成且64个字符之内。
  microservice_info.nacos_info.cluster_name
    string    集群名称，默认为DEFAULT。由字母、数字、连接符('-')、下划线('_')组成且64个字符之内。
  microservice_info.nacos_info.group_name
    string    分组名称，默认为DEFAULT_GROUP。由字母、数字、连接符('-')、下划线('_')、点号('.')、冒号(':')组成且128个字符之内。
  microservice_info.nacos_info.service_name
    string    微服务名称。不包含中文和@@，不得以@开头，512个字符以内。
  microservice_info.nacos_info.server_config.[N].ip_address
    string    nacos服务端IP地址。不包含中文字符。
  microservice_info.nacos_info.server_config.[N].port
    integer    nacos服务端端口号。取值范围1 ~ 65535。
  microservice_info.nacos_info.server_config.[N].grpc_port
    integer    nacos服务端gRPC端口号，默认为port+1000。取值范围1 ~ 65535。
  microservice_info.nacos_info.user_info.user_name
    string    nacos用户名。
  microservice_info.nacos_info.user_info.password
    string    nacos密码。
  microservice_info.update_time
    string    微服务更新时间
  microservice_info.create_time
    string    微服务创建时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "balance_strategy": 2,
  "create_time": "2020-07-23T07:11:57Z",
  "dict_code": "",
  "id": "18174f5f4f1a4dc29f33aeadd9788e5f",
  "member_groups": [
    {
      "create_time": "2020-07-23T07:11:57.244829604Z",
      "member_group_id": "c1ce135c705c4066853a0460b318fe16",
      "member_group_name": "test",
      "member_group_remark": "remark",
      "member_group_weight": 1,
      "update_time": "2020-07-23T07:11:57.244829604Z"
    },
    {
      "create_time": "2020-07-23T07:11:57.244829604Z",
      "member_group_id": "c1ce135c705c4066853a0460b318fe17",
      "member_group_name": "default",
      "member_group_remark": "remark",
      "member_group_weight": 2,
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
      "service_name": ""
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
  "error_code": "APIG.3023",
  "error_msg": "The VPC channel does not exist,id:56a7d7358e1b42459c9d730d65b14e59"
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
