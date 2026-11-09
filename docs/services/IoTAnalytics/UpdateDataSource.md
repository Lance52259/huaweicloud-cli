# UpdateDataSource

修改数据源

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/datasources/{{datasource_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datasource_id
    required    string    path    数据源id
  --name
    required    string    body    数据源名称
  --type
    required    string    body    数据源类型, 包括：IOTDA、API[、OBS、DIS、SMN、FUNCTION_GRAPH、MODEL_ARTS、DCS、KAFKA](tag:IoTA-Cloud-Only)、NODE。数据源不支持修改类型。
  --content.api_content.name
    optional    string    body    api数据源名称
  --content.dcs_content.dcs_type
    optional    string    body    redis实例类型
  --content.dcs_content.endpoint_service_id
    optional    string    body    VPC-EP服务端id
  --content.dcs_content.endpoint_service_name
    optional    string    body    VPC-EP服务端名称
  --content.dcs_content.password
    optional    string    body    redis访问密码
  --content.dcs_content.port
    optional    integer    body    VPC-EP客户端Port
  --content.dis_content.ak
    optional    string    body    租户的AK
  --content.dis_content.project_id
    optional    string    body    项目id
  --content.dis_content.sk
    optional    string    body    租户的SK
  --content.dis_content.stream_name
    optional    string    body    通道名称
  --content.edge_content.iotda_instance_id
    optional    string    body    edge实例Id
  --content.edge_content.rules.[N].app_id
    optional    string    body    Edge中的资源空间Id
  --content.edge_content.rules.[N].products.[N]
    optional    array<string>    body    Edge中某资源空间Id下的产品列表
  --content.function_graph_content.ak
    optional    string    body    租户的AK
  --content.function_graph_content.final_url
    optional    string    body    转换后的URL
  --content.function_graph_content.function_name
    optional    string    body    名称
  --content.function_graph_content.orig_url
    optional    string    body    原始URL
  --content.function_graph_content.project_id
    optional    string    body    项目id
  --content.function_graph_content.sk
    optional    string    body    租户的SK
  --content.function_graph_content.verify_body
    optional    string    body    校验参数
  --content.iotda_content.iotda_instance_id
    optional    string    body    IoTDA实例Id
  --content.iotda_content.rules.[N].app_id
    optional    string    body    IoTDA中的资源空间Id
  --content.iotda_content.rules.[N].products.[N]
    optional    array<string>    body    IoTDA中某资源空间Id下的产品列表
  --content.kafka_content.auth_info.sasl_plain_auth_info.password
    optional    string    body    密码
  --content.kafka_content.auth_info.sasl_plain_auth_info.username
    optional    string    body    用户名。支持大小写字母、数字、“.”、“-” 、“_”
  --content.kafka_content.auth_info.security_protocol
    optional    string    body    安全协议
  --content.kafka_content.broker_infos.[N].ip
    optional    string    body    IP
  --content.kafka_content.broker_infos.[N].port
    optional    integer    body    Port
  --content.kafka_content.connection_type
    optional    string    body    KAFKA连接方式
  --content.kafka_content.instance_id
    optional    string    body    Kafka实例ID
  --content.kafka_content.vpcep_infos.[N].kafka_broker_ip
    optional    string    body    Kafka的Broker ip
  --content.kafka_content.vpcep_infos.[N].vpcep_client_port
    optional    integer    body    Kafka的VPCEP的client port
  --content.kafka_content.vpcep_infos.[N].vpcep_service_id
    optional    string    body    Kafka的VPCEP的service id
  --content.kafka_content.vpcep_infos.[N].vpcep_service_name
    optional    string    body    Kafka的VPCEP的service name
  --content.model_arts_content.access_address
    optional    string    body    访问地址
  --content.model_arts_content.ak
    optional    string    body    租户的AK
  --content.model_arts_content.project_id
    optional    string    body    项目id
  --content.model_arts_content.service_name
    optional    string    body    服务名称
  --content.model_arts_content.sk
    optional    string    body    租户的SK
  --content.model_arts_content.verify_body
    optional    string    body    校验参数
  --content.node_content.site_id
    optional    string    body    节点实例ID
  --content.node_content.sqllist.[N]
    optional    array<string>    body    SQL列表，将指定边缘平台节点的数字孪生模型实例数据转发到中心平台节点。
  --content.obs_content.ak
    optional    string    body    租户的AK
  --content.obs_content.bucket_name
    optional    string    body    桶名称
  --content.obs_content.sk
    optional    string    body    租户的SK
  --content.smn_content.ak
    optional    string    body    租户的AK
  --content.smn_content.project_id
    optional    string    body    项目id
  --content.smn_content.sk
    optional    string    body    租户的SK
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTAnalytics UpdateDataSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics UpdateDataSource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": {
      "api_content": {
        "name": "string"
      },
      "dcs_content": {
        "dcs_type": "string",
        "endpoint_service_id": "string",
        "endpoint_service_name": "string",
        "password": "string",
        "port": 0
      },
      "dis_content": {
        "ak": "string",
        "project_id": "string",
        "sk": "string",
        "stream_name": "string"
      },
      "edge_content": {
        "iotda_instance_id": "string",
        "rules": [
          {
            "app_id": "string",
            "products": [
              {}
            ]
          }
        ]
      },
      "function_graph_content": {
        "ak": "string",
        "final_url": "string",
        "function_name": "string",
        "orig_url": "string",
        "project_id": "string",
        "sk": "string",
        "verify_body": "string"
      },
      "iotda_content": {
        "iotda_instance_id": "string",
        "rules": [
          {
            "app_id": "string",
            "products": [
              {}
            ]
          }
        ]
      },
      "kafka_content": {
        "auth_info": {
          "sasl_plain_auth_info": {
            "password": "string",
            "username": "string"
          },
          "security_protocol": "string"
        },
        "broker_infos": [
          {
            "ip": "string",
            "port": 0
          }
        ],
        "connection_type": "string",
        "instance_id": "string",
        "vpcep_infos": [
          {
            "kafka_broker_ip": "string",
            "vpcep_client_port": 0,
            "vpcep_service_id": "string",
            "vpcep_service_name": "string"
          }
        ]
      },
      "model_arts_content": {
        "access_address": "string",
        "ak": "string",
        "project_id": "string",
        "service_name": "string",
        "sk": "string",
        "verify_body": "string"
      },
      "node_content": {
        "site_id": "string",
        "sqllist": [
          {}
        ]
      },
      "obs_content": {
        "ak": "string",
        "bucket_name": "string",
        "sk": "string"
      },
      "smn_content": {
        "ak": "string",
        "project_id": "string",
        "sk": "string"
      }
    },
    "name": "string",
    "type": "string"
  },
  "path": {
    "datasource_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTAnalytics UpdateDataSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    数据源id
  name
    string    数据源名称
  type
    string    数据源类型, 包括：IOTDA、API[、OBS、DIS、SMN、FUNCTION_GRAPH、MODEL_ARTS、DCS、KAFKA](tag:IoTA-Cloud-Only)、NODE。数据源不支持修改类型。
  content.iotda_content.iotda_instance_id
    string    IoTDA实例Id
  content.iotda_content.rules.[N].app_id
    string    IoTDA中的资源空间Id
  content.iotda_content.rules.[N].products.[N]
    array<string>    IoTDA中某资源空间Id下的产品列表
  content.iotda_content.rules.[N].rule_actions.[N].rule_id
    string    IoTDA中的规则Id
  content.iotda_content.rules.[N].rule_actions.[N].action_id
    string    IoTDA中推送数据动作ID
  content.obs_content.bucketName
    string    桶名称
  content.obs_content.ak
    string    租户的AK
  content.obs_content.sk
    string    租户的SK
  content.dis_content.streamName
    string    通道名称
  content.dis_content.ak
    string    租户的AK
  content.dis_content.sk
    string    租户的SK
  content.dis_content.projectId
    string    项目id
  content.smn_content.projectId
    string    项目id
  content.smn_content.ak
    string    租户的AK
  content.smn_content.sk
    string    租户的SK
  content.function_graph_content.functionName
    string    名称
  content.function_graph_content.origUrl
    string    原始URL
  content.function_graph_content.finalUrl
    string    转换后的URL
  content.function_graph_content.verifyBody
    string    校验参数
  content.function_graph_content.ak
    string    租户的AK
  content.function_graph_content.sk
    string    租户的SK
  content.function_graph_content.projectId
    string    项目id
  content.model_arts_content.serviceName
    string    服务名称
  content.model_arts_content.accessAddress
    string    访问地址
  content.model_arts_content.verifyBody
    string    校验参数
  content.model_arts_content.ak
    string    租户的AK
  content.model_arts_content.sk
    string    租户的SK
  content.model_arts_content.projectId
    string    项目id
  content.dcs_content.endpointServiceId
    string    VPC-EP服务端id
  content.dcs_content.endpointServiceName
    string    VPC-EP服务端名称
  content.dcs_content.endpointIp
    string    VPC-EP客户端IP
  content.dcs_content.port
    integer    VPC-EP客户端Port
  content.dcs_content.dcsType
    string    redis实例类型
  content.dcs_content.password
    string    redis访问密码
  content.kafka_content.connection_type
    string    KAFKA连接类型
  content.kafka_content.instance_id
    string    Kafka实例ID
  content.kafka_content.vpcep_infos.[N].vpcep_service_id
    string    Kafka的VPCEP的service id
  content.kafka_content.vpcep_infos.[N].vpcep_service_name
    string    Kafka的VPCEP的service name
  content.kafka_content.vpcep_infos.[N].vpcep_client_ip
    string    Kafka的VPCEP的client ip
  content.kafka_content.vpcep_infos.[N].vpcep_client_port
    integer    Kafka的VPCEP的client port
  content.kafka_content.vpcep_infos.[N].kafka_broker_ip
    string    Kafka的Broker ip
  content.kafka_content.broker_infos.[N].ip
    string    IP
  content.kafka_content.broker_infos.[N].port
    integer    Port
  content.kafka_content.auth_info.security_protocol
    string    安全协议
  content.kafka_content.auth_info.sasl_plain_auth_info.username
    string    用户名。支持大小写字母、数字、“.”、“-” 、“_”
  content.kafka_content.auth_info.sasl_plain_auth_info.password
    string    密码
  content.api_content.name
    string    数据源名称
  content.api_content.url
    string    数据上报url
  content.node_content.site_id
    string    节点实例ID
  content.node_content.sqllist.[N]
    array<string>    SQL列表，将指定边缘平台节点的数字孪生模型实例数据转发到中心平台节点。
  content.edge_content.iotda_instance_id
    string    Edge实例Id
  content.edge_content.rules.[N].app_id
    string    Edge中的资源空间Id
  content.edge_content.rules.[N].products.[N]
    array<string>    Edge中某资源空间Id下的产品列表
  content.edge_content.rules.[N].rule_actions.[N].rule_id
    string    IoTDA中的规则Id
  content.edge_content.rules.[N].rule_actions.[N].action_id
    string    IoTDA中推送数据动作ID
  created_time
    string    创建时间，格式为：yyyy-MM-dd'T'HH:mm:ss'Z'
  modified_time
    string    修改时间，格式为：yyyy-MM-dd'T'HH:mm:ss'Z'
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": {
    "api_content": {
      "name": "test03",
      "url": "https://ip:port/v1/yourProjectId/datasources/yourDatasourceId/dev-data"
    },
    "created_time": "2021-09-02T00:00:00Z",
    "modified_time": "2021-09-02T00:00:00Z"
  },
  "id": "125606569c5cf5fx7qk2",
  "name": "test03",
  "type": "API"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
