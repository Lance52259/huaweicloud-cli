# ListRuleActions

应用服务器可调用此接口查询物联网平台中设置的规则动作列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/routing-rule/actions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --app_id
    optional    string    query    **参数说明**：资源空间ID。此参数为非必选参数，rule_id不携带且app_type为APP时，该参数生效，可携带app_id查询指定资源空间下的规则动作列表，不携带app_id则查询[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下的规则动作列表。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
  --app_type
    optional    string    query    **参数说明**：租户规则的生效范围。
    **取值范围**：
    - GLOBAL：生效范围为租户级。
    - APP：生效范围为资源空间级。如果类型为APP，可携带app_id查询指定资源空间下的规则动作列表，不携带app_id则查询[[默认资源空间](https://support.huaweicloud.com/usermanual-iothub/iot_01_0006.html#section0)](tag:hws)[[默认资源空间](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0006.html#section0)](tag:hws_hk)下的规则动作列表。
  --channel
    optional    string    query    **参数说明**：规则动作的类型。
    **取值范围**：
    - HTTP_FORWARDING：HTTP服务消息类型。
    - DIS_FORWARDING：转发DIS服务消息类型。
    - OBS_FORWARDING：转发OBS服务消息类型。
    - AMQP_FORWARDING：转发AMQP服务消息类型。
    - DMS_KAFKA_FORWARDING：转发kafka消息类型。[
    - ROMA_FORWARDING：转发Roma消息类型。（仅企业版支持）
    - INFLUXDB_FORWARDING：转发InfluxDB消息类型。（仅标准版和企业版支持）
    - MYSQL_FORWARDING：转发MySQL消息类型。（仅标准版和企业版支持）
    - FUNCTIONGRAPH_FORWARDING：转发FunctionGraph消息类型。（仅标准版和企业版支持）
    - MRS_KAFKA_FORWARDING：转发MRS_KAFKA消息类型。（仅企业版支持）
    - DMS_ROCKETMQ_FORWARDING：转发RocketMQ消息类型。（仅标准版和企业版支持）
    - MQTT_DEVICE_FORWARDING：转发设备消息类型。（仅标准版和企业版支持）](tag:hws)[
    - INFLUXDB_FORWARDING：转发InfluxDB消息类型。
    - MYSQL_FORWARDING：转发MySQL消息类型。
    - FUNCTIONGRAPH_FORWARDING：转发FunctionGraph消息类型。
    - MQTT_DEVICE_FORWARDING：转发设备消息类型。](tag:hws_hk)
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。默认每页10条记录，最大设定每页50条记录。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。 - 限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
    **取值范围**：0-500的整数，默认为0。
  --rule_id
    optional    string    query    **参数说明**：规则触发条件ID。
    **取值范围**：长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。
```

## 请求示例

1. 执行 `hcloud IoTDA ListRuleActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListRuleActions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "app_type": "value",
    "channel": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "rule_id": "value"
  }
}
```

```bash
hcloud IoTDA ListRuleActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  actions.[N].action_id
    string    规则动作ID，用于唯一标识一条规则动作，在创建规则动作时由物联网平台分配获得，创建时无需携带，由平台统一分配唯一的action_id。
  actions.[N].rule_id
    string    规则动作对应的的规则触发条件ID。
  actions.[N].app_id
    string    资源空间ID。
  actions.[N].channel
    string    规则动作的类型，取值范围：
    - HTTP_FORWARDING：HTTP服务消息类型。
    - DIS_FORWARDING：转发DIS服务消息类型。
    - OBS_FORWARDING：转发OBS服务消息类型。
    - AMQP_FORWARDING：转发AMQP服务消息类型。
    - DMS_KAFKA_FORWARDING：转发kafka消息类型。
    [- ROMA_FORWARDING: 转发Roma消息类型。（仅企业版支持）](tag:hws)
    - INFLUXDB_FORWARDING：转发InfluxDB消息类型。[（仅标准版和企业版支持）](tag:hws)
    - MYSQL_FORWARDING：转发MySQL消息类型。[（仅标准版和企业版支持）](tag:hws)
    - FUNCTIONGRAPH_FORWARDING：转发FunctionGraph消息类型。[（仅标准版和企业版支持）](tag:hws)
    - MQTT_DEVICE_FORWARDING：转发设备消息类型。[（仅标准版和企业版支持）](tag:hws)
    [- MRS_KAFKA_FORWARDING：转发MRS_KAFKA消息类型。（仅企业版支持）](tag:hws)
    [- DMS_ROCKETMQ_FORWARDING：转发RocketMQ消息类型。（仅标准版和企业版支持）](tag:hws)
  actions.[N].channel_detail.http_forwarding.url
    string    **参数说明**：用于接收满足规则条件数据的http服务器地址。
  actions.[N].channel_detail.http_forwarding.cert_id
    string    **参数说明**：证书id，请参见[[加载推送证书第3步](https://support.huaweicloud.com/usermanual-iothub/iot_01_0001.html#section3)](tag:hws)[[加载推送证书第3步](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0001.html#section3)](tag:hws_hk)获取证书ID
  actions.[N].channel_detail.http_forwarding.cn_name
    string    **参数说明**：当sni_enable为true时，此字段需要填写，内容为将要请求的服务端证书的域名,举例:domain:8443;当sni_enbale为false时，此字段默认不填写。
  actions.[N].channel_detail.http_forwarding.sni_enable
    boolean    **参数说明**：需要https服务端和客户端都支持此功能，默认为false，设成true表明Https的客户端在发起请求时，需要携带cn_name；https服务端根据cn_name返回对应的证书；设为false可关闭此功能。
  actions.[N].channel_detail.http_forwarding.signature_enable
    boolean    **参数说明**：是否启用签名。填写token时， 该参数必须为true， token才可以生效，否则token不生效。推荐设置成true，使用token签名验证消息是否来自平台。
  actions.[N].channel_detail.http_forwarding.token
    string    **参数说明**：用作生成签名的Token，客户端可以使用该token按照规则生成签名并与推送消息中携带的签名做对比， 从而验证安全性。**取值范围**: 长度不超过32， 不小于3， 只允许字母、数字的组合。请参见[[HTTP/HTTPS推送基于Token认证物联网平台](https://support.huaweicloud.com/usermanual-iothub/iot_01_0001.html#section6)](tag:hws)[[HTTP/HTTPS推送基于Token认证物联网平台](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0001.html#section6)](tag:hws_hk)
  actions.[N].channel_detail.dis_forwarding.region_name
    string    **参数说明**：DIS服务对应的region区域
  actions.[N].channel_detail.dis_forwarding.project_id
    string    **参数说明**：DIS服务对应的projectId信息
  actions.[N].channel_detail.dis_forwarding.stream_name
    string    **参数说明**：DIS服务对应的通道名称，stream_id和stream_name两个参数必须携带一个，优先使用stream_id
  actions.[N].channel_detail.dis_forwarding.stream_id
    string    **参数说明**：DIS服务对应的通道ID，stream_id和stream_name两个参数必须携带一个，优先使用stream_id
  actions.[N].channel_detail.obs_forwarding.region_name
    string    **参数说明**：OBS服务对应的region区域
  actions.[N].channel_detail.obs_forwarding.project_id
    string    **参数说明**：OBS服务对应的projectId信息
  actions.[N].channel_detail.obs_forwarding.bucket_name
    string    **参数说明**：OBS服务对应的桶名称
  actions.[N].channel_detail.obs_forwarding.location
    string    **参数说明**：OBS服务对应桶的区域
  actions.[N].channel_detail.obs_forwarding.file_path
    string    **参数说明**：OBS服务中存储通道文件的自定义目录,多级目录可用(/)进行分隔，不可以斜杠(/)开头或结尾，不能包含两个以上相邻的斜杠(/)
    **取值范围**: 英文字母(a-zA-Z)、数字(0-9)、下划线(_)、中划线(-)、斜杠(/)和大括号({})，最大字符长度256个字符。其中大括号只能用于对应模板参数。
    **模板参数**: 
      - \{YYYY\} 年
      - \{MM\} 月
      - \{DD\} 日
      - \{HH\} 小时
      - \{appId\} 应用ID
      - \{deviceId\} 设备ID
      例如:自定义目录结构为\{YYYY\}/\{MM\}/\{DD\}/\{HH\},则会在转发数据时，根据当前时间往对应的目录结构2021>08>11>09下生成对应的数据。
  actions.[N].channel_detail.amqp_forwarding.queue_name
    string    **参数说明**：用于接收满足规则条件数据的amqp queue。
  actions.[N].channel_detail.dms_kafka_forwarding.region_name
    string    **参数说明**：Kafka服务对应的region区域
  actions.[N].channel_detail.dms_kafka_forwarding.project_id
    string    **参数说明**：Kafka服务对应的projectId信息
  actions.[N].channel_detail.dms_kafka_forwarding.addresses.[N].ip
    string    **参数说明**：服务的对应IP
  actions.[N].channel_detail.dms_kafka_forwarding.addresses.[N].port
    integer    **参数说明**：服务对应端口
  actions.[N].channel_detail.dms_kafka_forwarding.addresses.[N].domain
    string    **参数说明**：服务对应的域名
  actions.[N].channel_detail.dms_kafka_forwarding.topic
    string    **参数说明**：转发kafka消息关联的topic信息。
  actions.[N].channel_detail.dms_kafka_forwarding.username
    string    **参数说明**：转发kafka关联的用户名信息。
  actions.[N].channel_detail.dms_kafka_forwarding.password
    string    **参数说明**：转发kafka关联的密码信息。
  actions.[N].channel_detail.dms_kafka_forwarding.mechanism
    string    **参数说明**：转发kafka关联的SASL认证机制。
    **取值范围**：
    - PAAS：明文传输，此模式下为非数据加密传输模式，数据传输不安全，建议您使用更安全的数据加密模式。
    - PLAIN：SASL/PLAIN模式。需要填写对应的用户名密码信息。一种简单的用户名密码校验机制，在SASL_PLAINTEXT场景下，不建议使用。
    - SCRAM-SHA-512：SASL/SCRAM-SHA-512模式。需要填写对应的用户名密码信息。采用哈希算法对用户名与密码生成凭证，进行身份校验的安全认证机制，比PLAIN机制安全性更高。
  actions.[N].channel_detail.dms_kafka_forwarding.security_protocol
    string    **参数说明**：kafka传输安全协议，此字段不填默认为SASL_SSL。当mechanism为PAAS或不填时，该字段不生效。
    **取值范围**：
    - SASL_SSL：采用SSL证书进行加密传输，支持帐号密码认证，安全性更高。
    - SASL_PLAINTEXT：明文传输，支持帐号密码认证，性能更好，建议mechanism使用SCRAM-SHA-512机制。
  actions.[N].channel_detail.roma_forwarding.addresses.[N].ip
    string    **参数说明**：服务的对应IP
  actions.[N].channel_detail.roma_forwarding.addresses.[N].port
    integer    **参数说明**：服务对应端口
  actions.[N].channel_detail.roma_forwarding.addresses.[N].domain
    string    **参数说明**：服务对应的域名
  actions.[N].channel_detail.roma_forwarding.topic
    string    **参数说明**：转发roma消息关联的topic信息。
  actions.[N].channel_detail.roma_forwarding.username
    string    **参数说明**：转发roma关联的用户名信息。
  actions.[N].channel_detail.roma_forwarding.password
    string    **参数说明**：转发roma关联的密码信息。
  actions.[N].channel_detail.mysql_forwarding.address.ip
    string    **参数说明**：服务的对应IP
  actions.[N].channel_detail.mysql_forwarding.address.port
    integer    **参数说明**：服务对应端口
  actions.[N].channel_detail.mysql_forwarding.address.domain
    string    **参数说明**：服务对应的域名
  actions.[N].channel_detail.mysql_forwarding.db_name
    string    **参数说明**：连接MYSQL数据库的库名。
    **取值范围**：长度不超过64，只允许字母、数字、下划线（_）、连接符（-）的组合。
  actions.[N].channel_detail.mysql_forwarding.username
    string    **参数说明**：连接MYSQL数据库的用户名
  actions.[N].channel_detail.mysql_forwarding.password
    string    **参数说明**：连接MYSQL数据库的密码
  actions.[N].channel_detail.mysql_forwarding.enable_ssl
    boolean    **参数说明**：客户端是否使用SSL连接服务端，默认为true
  actions.[N].channel_detail.mysql_forwarding.table_name
    string    **参数说明**：MYSQL数据库的表名
  actions.[N].channel_detail.mysql_forwarding.column_mappings.[N].column_name
    string    **参数说明**：数据库的列名
  actions.[N].channel_detail.mysql_forwarding.column_mappings.[N].json_key
    string    **参数说明**：流转数据的属性名
  actions.[N].channel_detail.influxdb_forwarding.address.ip
    string    **参数说明**：服务的对应IP
  actions.[N].channel_detail.influxdb_forwarding.address.port
    integer    **参数说明**：服务对应端口
  actions.[N].channel_detail.influxdb_forwarding.address.domain
    string    **参数说明**：服务对应的域名
  actions.[N].channel_detail.influxdb_forwarding.db_name
    string    **参数说明**：连接InfluxDB数据库的库名,不存在会自动创建
  actions.[N].channel_detail.influxdb_forwarding.username
    string    **参数说明**：连接InfluxDB数据库的用户名
  actions.[N].channel_detail.influxdb_forwarding.password
    string    **参数说明**：连接InfluxDB数据库的密码
  actions.[N].channel_detail.influxdb_forwarding.measurement
    string    **参数说明**：InfluxDB数据库的measurement,不存在会自动创建
  actions.[N].channel_detail.influxdb_forwarding.column_mappings.[N].column_name
    string    **参数说明**：数据库的列名
  actions.[N].channel_detail.influxdb_forwarding.column_mappings.[N].json_key
    string    **参数说明**：流转数据的属性名
  actions.[N].channel_detail.functiongraph_forwarding.func_urn
    string    **参数说明**：函数的URN（Uniform Resource Name），唯一标识函数。
  actions.[N].channel_detail.functiongraph_forwarding.func_name
    string    **参数说明**：函数名称。
  actions.[N].channel_detail.mrs_kafka_forwarding.addresses.[N].ip
    string    **参数说明**：服务的对应IP
  actions.[N].channel_detail.mrs_kafka_forwarding.addresses.[N].port
    integer    **参数说明**：服务对应端口
  actions.[N].channel_detail.mrs_kafka_forwarding.addresses.[N].domain
    string    **参数说明**：服务对应的域名
  actions.[N].channel_detail.mrs_kafka_forwarding.topic
    string    **参数说明**：转发kafka消息关联的topic信息。
  actions.[N].channel_detail.mrs_kafka_forwarding.kerberos_authentication
    boolean    是否Kerberos认证，默认为false。
  actions.[N].channel_detail.dms_rocketmq_forwarding.addresses.[N].ip
    string    **参数说明**：服务的对应IP
  actions.[N].channel_detail.dms_rocketmq_forwarding.addresses.[N].port
    integer    **参数说明**：服务对应端口
  actions.[N].channel_detail.dms_rocketmq_forwarding.addresses.[N].domain
    string    **参数说明**：服务对应的域名
  actions.[N].channel_detail.dms_rocketmq_forwarding.topic
    string    **参数说明**：转发rocketMQ消息关联的topic信息。
  actions.[N].channel_detail.dms_rocketmq_forwarding.username
    string    **参数说明**：转发rocketMQ关联的用户名信息。
  actions.[N].channel_detail.dms_rocketmq_forwarding.password
    string    **参数说明**：转发rocketMQ关联的密码信息。
  actions.[N].channel_detail.dms_rocketmq_forwarding.enable_ssl
    boolean    是否开启SSL，默认为true。
  actions.[N].channel_detail.mqtt_device_forwarding.topic
    string    **参数说明**：消息重发布topic
  actions.[N].channel_detail.mqtt_device_forwarding.ttl
    integer    **参数说明**：消息重发布过期时间，单位为分钟
  count
    integer    满足查询条件的记录总数。
  marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "action_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0",
      "app_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce2",
      "channel": "HTTP_FORWARDING",
      "channel_detail": {
        "amqp_forwarding": {
          "queue_name": "test"
        },
        "dis_forwarding": {
          "project_id": "project_id",
          "region_name": "region_name",
          "stream_id": "stream_id",
          "stream_name": "stream_name"
        },
        "dms_kafka_forwarding": {
          "addresses": [
            {
              "domain": "huawei.com",
              "ip": "host",
              "port": 443
            }
          ],
          "mechanism": "PLAIN",
          "password": "password",
          "project_id": "project_id",
          "region_name": "region_name",
          "security_protocol": "SASL_SSL",
          "topic": "topic",
          "username": "username"
        },
        "http_forwarding": {
          "cert_id": "0ae892cfeff641158920300b2292d2ca",
          "cn_name": "domain:8443",
          "sni_enable": false,
          "url": "http://host:port/callbackurltest"
        },
        "obs_forwarding": {
          "bucket_name": "bucket_name",
          "file_path": "device_property_report/{YYYY}/{MM}/{DD}/{HH}",
          "location": "location",
          "project_id": "project_id",
          "region_name": "region_name"
        }
      },
      "rule_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce1"
    }
  ],
  "count": 10,
  "marker": "5c90fa7d3c4e4405e8525079"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
