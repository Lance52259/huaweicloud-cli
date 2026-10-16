# ShowForwardingConfigs

查询数据转发配置列表

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/forwarding-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和连接符（-）的组合，长度36。
  --forwarding_type
    required    string    query    **参数说明**：转发配置的类型。
    
    **取值范围**：当前仅支持“kafka，mrskafka”。
  --limit
    optional    integer    query    **参数说明**：查询时每页显示的记录数。
  --offset
    optional    integer    query    **参数说明**：查询配置列表的偏移量。
```

## 请求示例

1. 执行 `hcloud DRIS ShowForwardingConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS ShowForwardingConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "forwarding_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DRIS ShowForwardingConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：满足查询条件的记录总数。
  forwarding_configs.[N].forwarding_type
    string    **参数说明**：转发配置的类型。
    
    **取值范围**：当前仅支持“kafka、mrskafka”。
  forwarding_configs.[N].kafka_config.kafka_config_id
    string    **参数说明**：每一套Kafka配置的唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  forwarding_configs.[N].kafka_config.kafka_topics.[N]
    array<string>    **参数说明**：kafka的主题列表。
    
    **取值范围**：
    
    - v2x-v1-tracks：edge上报的车辆轨迹数据
    
    - v2x-v1-bsm：车载T-BOX，mqtt协议接入rsu， websocket协议接入rsu上报的BSM消息数据
    
    - v2x-v1-rsi：mqtt协议接入rsu，edge上报的RSI消息数据
    
    - v2x-v1-rsm： mqtt协议接入rsu，edge上报的RSM消息数据
    
    - v2x-v1-spat：mqtt协议接入rsu， websocket协议接入rsu上报的SPAT消息数据
    
    - v2x-v1-edge-flow：edge上报的车流量统计信息数据
  forwarding_configs.[N].kafka_config.brokers.[N]
    array<string>    **参数说明**：Kafka broker列表。
  forwarding_configs.[N].kafka_config.username
    string    **参数说明**：kafka用户名。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  forwarding_configs.[N].kafka_config.topic_prefix
    string    **参数说明**：Topic前缀。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  forwarding_configs.[N].kafka_config.status
    string    **参数说明**：一套kafka的连接状态。
    
    **取值范围**：
    
    - OFFLINE：离线
    
    - ONLINE：在线
  forwarding_configs.[N].kafka_config.created_time
    string    **参数说明**：创建时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
  forwarding_configs.[N].kafka_config.last_modified_time
    string    **参数说明**：修改时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
  forwarding_configs.[N].mrs_kafka_config.kafka_config_id
    string    **参数说明**：每一套Kafka配置的唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  forwarding_configs.[N].mrs_kafka_config.kafka_topics.[N]
    array<string>    **参数说明**：kafka的主题列表。
    
    **取值范围**：
    
    - v2x-v1-tracks：edge上报的车辆轨迹数据
    
    - v2x-v1-bsm：车载T-BOX，mqtt协议接入rsu， websocket协议接入rsu上报的BSM消息数据
    
    - v2x-v1-rsi：mqtt协议接入rsu，edge上报的RSI消息数据
    
    - v2x-v1-rsm： mqtt协议接入rsu，edge上报的RSM消息数据
    
    - v2x-v1-spat：mqtt协议接入rsu， websocket协议接入rsu上报的SPAT消息数据
    
    - v2x-v1-edge-flow：edge上报的车流量统计信息数据
  forwarding_configs.[N].mrs_kafka_config.brokers.[N]
    array<string>    **参数说明**：Kafka broker列表。
  forwarding_configs.[N].mrs_kafka_config.username
    string    **参数说明**：mrskafka用户名，若开启安全认证该参数必填。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  forwarding_configs.[N].mrs_kafka_config.status
    string    **参数说明**：一套kafka的连接状态。
    
    **取值范围**：
    
    - OFFLINE：离线
    
    - ONLINE：在线
  forwarding_configs.[N].mrs_kafka_config.authentication
    boolean    **参数说明**：是否开启kerberos安全认证的开关。若开启安全认证则需要先上传kerberos安全认证的凭证。
  forwarding_configs.[N].mrs_kafka_config.created_time
    string    **参数说明**：创建时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
  forwarding_configs.[N].mrs_kafka_config.last_modified_time
    string    **参数说明**：修改时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "forwarding_configs": [
    {
      "forwarding_type": "kafka",
      "kafka_config": {
        "brokers": [
          "127.0.0.1:10000"
        ],
        "created_time": "2015-12-12T12:12:12Z",
        "kafka_config_id": "1234567890",
        "kafka_topics": [
          "v2x-v1-tracks",
          "v2x-v1-bsm",
          "v2x-v1-rsi",
          "v2x-v1-rsm",
          "v2x-v1-spat",
          "v2x-v1-edge-flow"
        ],
        "last_modified_time": "2015-12-13T12:12:12Z",
        "status": "ONLINE",
        "topic_prefix": "abc",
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
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
