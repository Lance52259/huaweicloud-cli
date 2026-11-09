# ImportMicroservice

导入微服务。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/microservice/import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --apis.[N].req_uri
    required    string    body    请求地址。可以包含请求参数，用{}标识，比如/getUserInfo/{userId}，支持 * % - _ . 等特殊字符，总长度不超过512，且满足URI规范。
    
    /apic/health_check为APIG预置的健康检查路径，当req_method=GET时不支持req_uri=/apic/health_check。
    
    > 需要服从URI规范。
  --service_type
    required    string    body    微服务中心类型。
    - CSE：CSE微服务注册中心
    - CCE：CCE云容器引擎（工作负载）
    - CCE_SERVICE：CCE云容器引擎（Service）（暂不支持）
    - NACOS：nacos注册中心，nacos_info必填
  --apis.[N].match_mode
    optional    string    body    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    默认：NORMAL
  --apis.[N].name
    optional    string    body    API名称。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头。
    > 中文字符必须为UTF-8或者unicode编码。
  --apis.[N].req_method
    optional    string    body    API的请求方式
  --auth_type
    optional    string    body    API的认证方式，默认无认证。
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
  --backend_timeout
    optional    integer    body    APIG请求后端服务的超时时间。最大超时时间可通过实例特性backend_timeout配置修改，可修改的上限为600000，默认5000
    
    单位：毫秒。
  --cce_info.app_name
    optional    string    body    APP名称。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --cce_info.cluster_id
    optional    string    body    云容器引擎集群编号
  --cce_info.label_key
    optional    string    body    服务标识名。支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号，且只能以英文、汉字和数字开头，1-64个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --cce_info.label_value
    optional    string    body    服务标识值。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --cce_info.labels.[N].label_name
    optional    string    body    标签名称。
    
    以字母或者数字开头和结尾，由字母、数字、连接符('-')、下划线('_')、点号('.')组成且63个字符之内。
  --cce_info.labels.[N].label_value
    optional    string    body    标签值。
    
    以字母或者数字开头和结尾，由字母、数字、连接符('-')、下划线('_')、点号('.')组成且63个字符之内。
  --cce_info.namespace
    optional    string    body    命名空间
  --cce_info.port
    optional    integer    body    工作负载的监听端口号
  --cce_info.version
    optional    string    body    工作负载的版本
  --cce_info.workload_type
    optional    string    body    工作负载类型
     - deployment：无状态负载
     - statefulset：有状态负载
     - daemonset：守护进程集
  --cce_service_info.cluster_id
    optional    string    body    云容器引擎集群编号
  --cce_service_info.namespace
    optional    string    body    命名空间。1-63字符。只能包含小写字母、数字，以及 '-'，必须以字母开头，必须以字母数字结尾。
  --cce_service_info.port
    optional    integer    body    Service的监听端口号。如果是多端口Service，用户需填写一个端口。
  --cce_service_info.service_name
    optional    string    body    Service名称。支持汉字，英文，数字，点，中划线，下划线，且只能以英文和汉字开头，1-64字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --cors
    optional    boolean    body    是否支持跨域，默认不支持
    - true：支持
    - false：不支持
  --cse_info.engine_id
    optional    string    body    微服务引擎编号
  --cse_info.service_id
    optional    string    body    微服务编号
  --cse_info.version
    optional    string    body    微服务版本
  --group_info.app_id
    optional    string    body    group_id为空时必填，指定新分组所属的集成应用
  --group_info.group_id
    optional    string    body    指定已有的分组，为空时创建新的分组
  --group_info.group_name
    optional    string    body    API分组的名称,group_id为空时必填。
    
    支持汉字、英文、数字、中划线、下划线、点、斜杠、中英文格式下的小括号和冒号、中文格式下的顿号，且只能以英文、汉字和数字开头，3-255个字符。
    > 中文字符必须为UTF-8或者unicode编码。
  --nacos_info.cluster_name
    optional    string    body    集群名称，默认为DEFAULT。由字母、数字、连接符('-')、下划线('_')组成且64个字符之内。
  --nacos_info.group_name
    optional    string    body    分组名称，默认为DEFAULT_GROUP。由字母、数字、连接符('-')、下划线('_')、点号('.')、冒号(':')组成且128个字符之内。
  --nacos_info.namespace
    optional    string    body    命名空间ID，当选择默认命名空间public时，此项为空。由字母、数字、连接符('-')、下划线('_')组成且64个字符之内。
  --nacos_info.server_config.[N].grpc_port
    optional    integer    body    nacos服务端gRPC端口号，默认为port+1000。取值范围1 ~ 65535。
  --nacos_info.server_config.[N].ip_address
    optional    string    body    nacos服务端IP地址。不包含中文字符。
  --nacos_info.server_config.[N].port
    optional    integer    body    nacos服务端端口号。取值范围1 ~ 65535。
  --nacos_info.service_name
    optional    string    body    微服务名称。不包含中文和@@，不得以@开头，512个字符以内。
  --nacos_info.user_info.password
    optional    string    body    nacos密码。
  --nacos_info.user_info.user_name
    optional    string    body    nacos用户名。
  --protocol
    optional    string    body    API网关访问微服务的请求协议
    - HTTP
    - HTTPS
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG ImportMicroservice/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ImportMicroservice/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apis": [
      {
        "match_mode": "NORMAL",
        "name": "api_name",
        "req_method": "GET",
        "req_uri": "/test"
      }
    ],
    "auth_type": "IAM",
    "backend_timeout": 3000,
    "cce_info": {
      "app_name": "name",
      "cluster_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
      "label_key": "app",
      "label_value": "value",
      "labels": [
        {
          "label_name": "clusterid",
          "label_value": "c429700c-5dc4-482a-9c0e-99f6c0635113"
        }
      ],
      "namespace": "default",
      "port": 80,
      "version": "v1",
      "workload_type": "deployment"
    },
    "cce_service_info": {
      "cluster_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
      "namespace": "default",
      "port": 80,
      "service_name": "name"
    },
    "cors": false,
    "cse_info": {
      "engine_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
      "service_id": "92919f98fba80c2df13cc285c983946c90e635ff",
      "version": "1.0.0"
    },
    "group_info": {
      "app_id": "9d075537ff314a5e8e5c98bf29549b89",
      "group_id": "9d075537ff314a5e8e5c98bf29549b89",
      "group_name": "api_group_001"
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
    "protocol": "HTTPS",
    "service_type": "CSE"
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
hcloud APIG ImportMicroservice/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  vpc_channel_id
    string    vpc通道编号
  api_group_id
    string    api分组编号
  apis.[N].name
    string    API名称
  apis.[N].req_uri
    string    API请求路径
  apis.[N].req_method
    string    API请求方法
  apis.[N].id
    string    API编号
  apis.[N].match_mode
    string    API的匹配方式
    - SWA：前缀匹配
    - NORMAL：正常匹配（绝对匹配）
    默认：SWA
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "api_group_id": "6329eaa17736412b988536179cd8d662",
  "apis": [
    {
      "id": "72e667087fe140529f81995b213dadbe",
      "match_mode": "SWA",
      "name": "api1",
      "req_method": "ANY",
      "req_uri": "/test"
    }
  ],
  "vpc_channel_id": "9d075537ff314a5e8e5c98bf29549b89"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
