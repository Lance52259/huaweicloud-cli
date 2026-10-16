# ShowForwardingConfig

根据转发配置的唯一ID（forwarding_config_id）查询数据转发配置

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/forwarding-configs/{{forwarding_config_id}}`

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
  --forwarding_config_id
    required    string    path    **参数说明**：转发配置的唯一ID。
  --forwarding_type
    required    string    query    **参数说明**：转发配置的类型。
    
    **取值范围**：当前仅支持“kafka，mrskafka”。
```

## 请求示例

```bash
hcloud DRIS ShowForwardingConfig --cli-profile=profileName --project_id=value --forwarding_config_id=value --forwarding_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  forwarding_type
    string    **参数说明**：转发配置的类型。
    
    **取值范围**：当前仅支持“kafka、mrskafka”。
  kafka_config_id
    string    **参数说明**：每一套Kafka配置的唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  kafka_topics.[N]
    array<string>    **参数说明**：kafka的主题列表。
    
    **取值范围**：
    
    - v2x-v1-tracks：edge上报的车辆轨迹数据
    
    - v2x-v1-bsm：车载T-BOX，mqtt协议接入rsu， websocket协议接入rsu上报的BSM消息数据
    
    - v2x-v1-rsi：mqtt协议接入rsu，edge上报的RSI消息数据
    
    - v2x-v1-rsm： mqtt协议接入rsu，edge上报的RSM消息数据
    
    - v2x-v1-spat：mqtt协议接入rsu， websocket协议接入rsu上报的SPAT消息数据
    
    - v2x-v1-edge-flow：edge上报的车流量统计信息数据
  brokers.[N]
    array<string>    **参数说明**：Kafka broker列表。
  username
    string    **参数说明**：kafka用户名。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  topic_prefix
    string    **参数说明**：Topic前缀。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）的组合。
  status
    string    **参数说明**：一套kafka的连接状态。
    
    **取值范围**：
    
    - OFFLINE：离线
    
    - ONLINE：在线
  authentication
    boolean    **参数说明**：是否开启kerberos安全认证的开关。若开启安全认证则需要先上传kerberos安全认证的凭证。
  created_time
    string    **参数说明**：创建时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
  last_modified_time
    string    **参数说明**：修改时间。
    格式为yyyy-MM-dd'T'HH:mm:ss'Z'
    例如：2015-12-12T12:12:12Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authentication": false,
  "brokers": [
    "127.0.0.1:10000"
  ],
  "created_time": "2015-12-12T12:12:12Z",
  "forwarding_type": "kafka",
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
