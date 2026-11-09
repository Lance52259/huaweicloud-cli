# AddForwardingConfigs

创建数据转发配置。当前仅支持数据转发至kafka，数据转发配置成功添加后配置中的Topic消息将会转发至指定的brokers。

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/forwarding-configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和连接符（-）的组合，长度36。
  --forwarding_type
    required    string    body    **参数说明**：转发配置的类型。
    
    **取值范围**：当前仅支持“kafka，mrskafka”。
  --forwarding_config.kafka_config.brokers.[N]
    optional    array<string>    body    **参数说明**：Kafka broker列表。
  --forwarding_config.kafka_config.password
    optional    string    body    **参数说明**：kafka密码。
  --forwarding_config.kafka_config.topic_prefix
    optional    string    body    **参数说明**：Topic前缀，不携带时以user_topics中具体Topic为准，携带时前缀将拼接在user_topics中的topic前方，例如：topic_prefixv2x-v1-tracks，topic_prefixv2x-v1-bsm。
  --forwarding_config.kafka_config.user_topics.[N]
    optional    array<string>    body    **参数说明**：kafka的主题列表，根据需要转发的消息类型填写。
    
    **取值范围**：
    
    - v2x-v1-tracks：edge上报的车辆轨迹数据
    
    - v2x-v1-bsm：车载T-BOX，mqtt协议接入rsu， websocket协议接入rsu上报的BSM消息数据
    
    - v2x-v1-rsi：mqtt协议接入rsu，edge上报的RSI消息数据
    
    - v2x-v1-rsm： mqtt协议接入rsu，edge上报的RSM消息数据
    
    - v2x-v1-spat：mqtt协议接入rsu， websocket协议接入rsu上报的SPAT消息数据
    
    - v2x-v1-edge-flow：edge上报的车流量统计信息数据
  --forwarding_config.kafka_config.username
    optional    string    body    **参数说明**：kafka用户名。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  --forwarding_config.mrs_kafka_config.authentication
    optional    boolean    body    **参数说明**：是否开启kerberos安全认证的开关。若开启安全认证则需要先上传kerberos安全认证的凭证。
  --forwarding_config.mrs_kafka_config.brokers.[N]
    optional    array<string>    body    **参数说明**：mrsKafka broker列表。
  --forwarding_config.mrs_kafka_config.keytab_content
    optional    string    body    **参数说明**：若开启安全认证则需要先上传kerberos安全认证的keytab_file的凭证内容。
  --forwarding_config.mrs_kafka_config.krb5_content
    optional    string    body    **参数说明**：若开启安全认证则需要先上传kerberos安全认证的krb5_file的凭证内容。
  --forwarding_config.mrs_kafka_config.user_topics.[N]
    optional    array<string>    body    **参数说明**：mrskafka的主题列表，根据需要转发的消息类型填写。
    
    **取值范围**：
    
    - v2x-v1-tracks：edge上报的车辆轨迹数据
    
    - v2x-v1-bsm：车载T-BOX，mqtt协议接入rsu， websocket协议接入rsu上报的BSM消息数据
    
    - v2x-v1-rsi：mqtt协议接入rsu，edge上报的RSI消息数据
    
    - v2x-v1-rsm： mqtt协议接入rsu，edge上报的RSM消息数据
    
    - v2x-v1-spat：mqtt协议接入rsu， websocket协议接入rsu上报的SPAT消息数据
    
    - v2x-v1-edge-flow：edge上报的车流量统计信息数据
  --forwarding_config.mrs_kafka_config.username
    optional    string    body    **参数说明**：mrskafka用户名，若开启安全认证该参数必填。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRIS AddForwardingConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS AddForwardingConfigs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "forwarding_config": {
      "kafka_config": {
        "brokers": [
          {}
        ],
        "password": "1234567890",
        "topic_prefix": "prefix",
        "user_topics": [
          {}
        ],
        "username": "1234567890"
      },
      "mrs_kafka_config": {
        "authentication": true,
        "brokers": [
          {}
        ],
        "keytab_content": "415644sdxkuhuhsqhahsx",
        "krb5_content": "415644sdxkuhuhsqhahsx",
        "user_topics": [
          {}
        ],
        "username": "1234567890"
      }
    },
    "forwarding_type": "kafka"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRIS AddForwardingConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  forwarding_type
    string    **参数说明**：转发配置的类型。
    
    **取值范围**：当前仅支持“kafka、mrskafka”。
  kafka_config.kafka_config_id
    string    **参数说明**：每一套Kafka配置的唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  kafka_config.kafka_topics.[N]
    array<string>    **参数说明**：kafka的主题列表。
    
    **取值范围**：
    
    - v2x-v1-tracks：edge上报的车辆轨迹数据
    
    - v2x-v1-bsm：车载T-BOX，mqtt协议接入rsu， websocket协议接入rsu上报的BSM消息数据
    
    - v2x-v1-rsi：mqtt协议接入rsu，edge上报的RSI消息数据
    
    - v2x-v1-rsm： mqtt协议接入rsu，edge上报的RSM消息数据
    
    - v2x-v1-spat：mqtt协议接入rsu， websocket协议接入rsu上报的SPAT消息数据
    
    - v2x-v1-edge-flow：edge上报的车流量统计信息数据
  kafka_config.brokers.[N]
    array<string>    **参数说明**：Kafka broker列表。
  kafka_config.username
    string    **参数说明**：kafka用户名。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  kafka_config.topic_prefix
    string    **参数说明**：Topic前缀。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  kafka_config.status
    string    **参数说明**：一套kafka的连接状态。
    
    **取值范围**：
    
    - OFFLINE：离线
    
    - ONLINE：在线
  kafka_config.created_time
    string    **参数说明**：创建时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
  kafka_config.last_modified_time
    string    **参数说明**：修改时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
  mrs_kafka_config.kafka_config_id
    string    **参数说明**：每一套Kafka配置的唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  mrs_kafka_config.kafka_topics.[N]
    array<string>    **参数说明**：kafka的主题列表。
    
    **取值范围**：
    
    - v2x-v1-tracks：edge上报的车辆轨迹数据
    
    - v2x-v1-bsm：车载T-BOX，mqtt协议接入rsu， websocket协议接入rsu上报的BSM消息数据
    
    - v2x-v1-rsi：mqtt协议接入rsu，edge上报的RSI消息数据
    
    - v2x-v1-rsm： mqtt协议接入rsu，edge上报的RSM消息数据
    
    - v2x-v1-spat：mqtt协议接入rsu， websocket协议接入rsu上报的SPAT消息数据
    
    - v2x-v1-edge-flow：edge上报的车流量统计信息数据
  mrs_kafka_config.brokers.[N]
    array<string>    **参数说明**：Kafka broker列表。
  mrs_kafka_config.username
    string    **参数说明**：mrskafka用户名，若开启安全认证该参数必填。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  mrs_kafka_config.status
    string    **参数说明**：一套kafka的连接状态。
    
    **取值范围**：
    
    - OFFLINE：离线
    
    - ONLINE：在线
  mrs_kafka_config.authentication
    boolean    **参数说明**：是否开启kerberos安全认证的开关。若开启安全认证则需要先上传kerberos安全认证的凭证。
  mrs_kafka_config.created_time
    string    **参数说明**：创建时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
  mrs_kafka_config.last_modified_time
    string    **参数说明**：修改时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "forwarding_type": "kafka",
  "kafka_config": {
    "brokers": [
      "127.0.0.1:10000"
    ],
    "created_time": "2015-12-12T12:12:12Z",
    "kafka_config_id": 1234567890,
    "kafka_topics": [
      "v2x-v1-tracks",
      "v2x-v1-bsm",
      "v2x-v1-rsi",
      "v2x-v1-rsm",
      "v2x-v1-spat",
      "v2x-v1-edge-flow"
    ],
    "last_modified_time": "2015-12-12T12:12:12Z",
    "status": "OFFLINE",
    "topic_prefix": "prefix",
    "username": "1234567890"
  },
  "mrs_kafka_config": {
    "authentication": false,
    "brokers": [
      "127.0.0.1:10000"
    ],
    "created_time": "2015-12-12T12:12:12Z",
    "kafka_topics": [
      "v2x-v1-tracks",
      "v2x-v1-bsm",
      "v2x-v1-rsi",
      "v2x-v1-rsm",
      "v2x-v1-spat",
      "v2x-v1-edge-flow"
    ],
    "last_modified_time": "2015-12-12T12:12:12Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
