# ShowDataSource

查询数据源详情

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datasources/{{datasource_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datasource_id
    required    string    path    数据源id
```

## 请求示例

```bash
hcloud IoTAnalytics ShowDataSource --cli-profile=profileName --project_id=value --datasource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
      "name": "test05"
    }
  },
  "created_time": "2021-09-02T00:00:00Z",
  "id": "125606569c5cf5fx7qk2",
  "modified_time": "2021-09-02T00:00:00Z",
  "name": "test05",
  "type": "API"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
