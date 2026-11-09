# CreateRuleAction

This API is used by an application to create a rule action on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/routing-rule/actions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --channel
    required    string    body    **Parameter description**: type of the rule action.
    **Options**:
    - **HTTP_FORWARDING**: HTTP service message forwarding.
    - **DIS_FORWARDING**: DIS service message forwarding.
    - **OBS_FORWARDING**: OBS service message forwarding.
    - **AMQP_FORWARDING**: AMQP service message forwarding.
    - **DMS_KAFKA_FORWARDING**: Kafka message forwarding. [
    - **ROMA_FORWARDING**: ROMA Connect message forwarding. (This function is supported only by the Enterprise edition.)
    - **INFLUXDB_FORWARDING**: InfluxDB message forwarding. (This function is supported only by the Standard and Enterprise editions.)
    - **MYSQL_FORWARDING**: MySQL message forwarding. (This function is supported only by the Standard and Enterprise editions.)
    - **FUNCTIONGRAPH_FORWARDING**: FunctionGraph message forwarding. (This function is supported only by the Standard and Enterprise editions.)
    - **MRS_KAFKA_FORWARDING**: MRS Kafka message forwarding. (This function is supported only by the Enterprise edition.)
    - **DMS_ROCKETMQ_FORWARDING**: RocketMQ message forwarding. (This function is supported only by the Standard and Enterprise editions.)
    - **MQTT_DEVICE_FORWARDING**: Mqtt device forwarding.(This function is supported only by the Standard and Enterprise editions.)](tag:hws)[
    - **INFLUXDB_FORWARDING**: InfluxDB message forwarding.
    - **MYSQL_FORWARDING**: MySQL message forwarding.
    - **FUNCTIONGRAPH_FORWARDING**: FunctionGraph message forwarding.
    - **MQTT_DEVICE_FORWARDING**: Mqtt device forwarding.](tag:hws_hk)
  --rule_id
    required    string    body    **Parameter description**: unique ID of a rule triggering condition. The value is allocated by the platform during rule creation.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --channel_detail.amqp_forwarding.queue_name
    optional    string    body    **Parameter description**: AMQP queue for receiving data that meets the rule triggering condition.
  --channel_detail.dis_forwarding.project_id
    optional    string    body    **Parameter description**: ID of the project to which the DIS service belongs.
  --channel_detail.dis_forwarding.region_name
    optional    string    body    **Parameter description**: region where the DIS service is deployed.
  --channel_detail.dis_forwarding.stream_id
    optional    string    body    **Parameter description**: DIS stream ID. Either **stream_id** or **stream_name** must be carried. If both parameters are carried, **stream_id** is used.
  --channel_detail.dis_forwarding.stream_name
    optional    string    body    **Parameter description**: DIS stream name. Either **stream_id** or **stream_name** must be carried. If both parameters are carried, **stream_id** is used.
  --channel_detail.dms_kafka_forwarding.addresses.[N].domain
    optional    string    body    **Parameter description**: domain name of the service.
  --channel_detail.dms_kafka_forwarding.addresses.[N].ip
    optional    string    body    **Parameter description**: IP address of the service.
  --channel_detail.dms_kafka_forwarding.addresses.[N].port
    optional    integer    body    **Parameter description**: port number of the service.
  --channel_detail.dms_kafka_forwarding.mechanism
    optional    string    body    **Parameter description**: SASL authentication mechanism associated with the message to be forwarded to Kafka.
    **Options**:
    - **PAAS**: In this mode, data is not encrypted and transmitted in plaintext, which is insecure. You are advised to use a more secure data encryption mode.
    - **PLAIN**: SASL/PLAIN authentication. You must enter the username and password. It is a simple username and password verification mechanism. It is not recommended in the SASL_PLAINTEXT scenario.
    - **SCRAM-SHA-512**: SASL/SCRAM-SHA-512 authentication. You must enter the username and password. This mechanism uses the hash algorithm to generate credentials for usernames and passwords to verify identities. SCRAM-SHA-512 is more secure than PLAIN.
  --channel_detail.dms_kafka_forwarding.password
    optional    string    body    **Parameter description**: password associated with the message to be forwarded to Kafka.
  --channel_detail.dms_kafka_forwarding.project_id
    optional    string    body    **Parameter description**: ID of the project to which the Kafka service belongs.
  --channel_detail.dms_kafka_forwarding.region_name
    optional    string    body    **Parameter description**: region where the Kafka service is deployed.
  --channel_detail.dms_kafka_forwarding.security_protocol
    optional    string    body    **Parameter description**: Kafka transmission security protocol. If this parameter is left blank, the default value **SASL_SSL** is used. This parameter does not take effect when **mechanism** is set to **PAAS** or left empty.
    **Options**:
    - **SASL_SSL**: Data is encrypted with SSL certificates for high-security transmission. Account and password authentication is supported.
    - **SASL_PLAINTEXT**: Data is transmitted in plaintext with username and password authentication. It is recommended that **mechanism** is set to **SCRAM-SHA-512**.
  --channel_detail.dms_kafka_forwarding.topic
    optional    string    body    **Parameter description**: topic associated with the message to be forwarded to Kafka.
  --channel_detail.dms_kafka_forwarding.username
    optional    string    body    **Parameter description**: username associated with the message to be forwarded to Kafka.
  --channel_detail.dms_rocketmq_forwarding.addresses.[N].domain
    optional    string    body    **Parameter description**: domain name of the service.
  --channel_detail.dms_rocketmq_forwarding.addresses.[N].ip
    optional    string    body    **Parameter description**: IP address of the service.
  --channel_detail.dms_rocketmq_forwarding.addresses.[N].port
    optional    integer    body    **Parameter description**: port number of the service.
  --channel_detail.dms_rocketmq_forwarding.enable_ssl
    optional    boolean    body    Whether to enable SSL. The default value is **true**.
  --channel_detail.dms_rocketmq_forwarding.password
    optional    string    body    **Parameter description**: password associated with the message to be forwarded to RocketMQ.
  --channel_detail.dms_rocketmq_forwarding.topic
    optional    string    body    **Parameter description**: topic associated with the message to be forwarded to RocketMQ.
  --channel_detail.dms_rocketmq_forwarding.username
    optional    string    body    **Parameter description**: username associated with the message to be forwarded to RocketMQ.
  --channel_detail.functiongraph_forwarding.func_name
    optional    string    body    **Parameter description**: function name.
  --channel_detail.functiongraph_forwarding.func_urn
    optional    string    body    **Parameter description**: Function Uniform Resource Name (URN), which uniquely identifies a function.
  --channel_detail.http_forwarding.cert_id
    optional    string    body    **Parameter description**: certificate ID. For details about how to obtain a certificate ID, see [[step 3 in Loading the CA Certificate](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section3)](tag:hws)[[step 3 in Loading the CA Certificate](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section3)](tag:hws_hk).
  --channel_detail.http_forwarding.cn_name
    optional    string    body    **Parameter description**: If **sni_enable** is set to **true**, this parameter is mandatory and the value is the domain name of the server certificate, for example, **domain:8443**. If **sni_enable** is set to **false**, this parameter is left blank by default.
  --channel_detail.http_forwarding.signature_enable
    optional    boolean    body    **Parameter description**: whether to enable a signature. The token takes effect only when this parameter is set to **true**. You are advised to set this parameter to **true** to use the token signature to check whether messages are from the platform.
  --channel_detail.http_forwarding.sni_enable
    optional    boolean    body    **Parameter description**: The HTTPS server and client must support this function. The default value is **false**. If this parameter is set to **true**, the HTTPS client needs to carry **cn_name** when initiating a request. The HTTPS server returns the corresponding certificate based on **cn_name**. If this parameter is set to **false**, this function is disabled.
  --channel_detail.http_forwarding.token
    optional    string    body    **Parameter description**: Token used to generate a signature. The client can use the token to generate a signature based on rules and compare the signature with that carried in the push message for security verification. **Value**: The value can contain 3 to 32 characters. Only letters and digits are allowed. For details, see [[Token-based IoT Platform Authentication for HTTP/HTTPS Subscription/Push](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section6)].
  --channel_detail.http_forwarding.url
    optional    string    body    **Parameter description**: IP address of the HTTP server for receiving data that meets the rule triggering condition.
  --channel_detail.influxdb_forwarding.address.domain
    optional    string    body    **Parameter description**: domain name of the service.
  --channel_detail.influxdb_forwarding.address.ip
    optional    string    body    **Parameter description**: IP address of the service.
  --channel_detail.influxdb_forwarding.address.port
    optional    integer    body    **Parameter description**: port number of the service.
  --channel_detail.influxdb_forwarding.column_mappings.[N].column_name
    optional    string    body    **Parameter description**: database column name.
  --channel_detail.influxdb_forwarding.column_mappings.[N].json_key
    optional    string    body    **Parameter description**: attribute name of the data to be forwarded.
  --channel_detail.influxdb_forwarding.db_name
    optional    string    body    **Parameter description**: name of the InfluxDB database to be connected. The database will be automatically created if it does not exist.
  --channel_detail.influxdb_forwarding.measurement
    optional    string    body    **Parameter description**: measurement of the InfluxDB database. The measurement will be automatically created if it does not exist.
  --channel_detail.influxdb_forwarding.password
    optional    string    body    **Parameter description**: password of the InfluxDB database to be connected.
  --channel_detail.influxdb_forwarding.username
    optional    string    body    **Parameter description**: username of the InfluxDB database to be connected.
  --channel_detail.mqtt_device_forwarding.topic
    optional    string    body    **Parameter description**: MQTT topic for message re-publishing.
  --channel_detail.mqtt_device_forwarding.ttl
    optional    integer    body    **Parameter description**：Message re-publishing expiration time, in minutes.
  --channel_detail.mrs_kafka_forwarding.addresses.[N].domain
    optional    string    body    **Parameter description**: domain name of the service.
  --channel_detail.mrs_kafka_forwarding.addresses.[N].ip
    optional    string    body    **Parameter description**: IP address of the service.
  --channel_detail.mrs_kafka_forwarding.addresses.[N].port
    optional    integer    body    **Parameter description**: port number of the service.
  --channel_detail.mrs_kafka_forwarding.kerberos_authentication
    optional    boolean    body    Whether to enable Kerberos authentication. The default value is **false**.
  --channel_detail.mrs_kafka_forwarding.topic
    optional    string    body    **Parameter description**: topic associated with the message to be forwarded to Kafka.
  --channel_detail.mysql_forwarding.address.domain
    optional    string    body    **Parameter description**: domain name of the service.
  --channel_detail.mysql_forwarding.address.ip
    optional    string    body    **Parameter description**: IP address of the service.
  --channel_detail.mysql_forwarding.address.port
    optional    integer    body    **Parameter description**: port number of the service.
  --channel_detail.mysql_forwarding.column_mappings.[N].column_name
    optional    string    body    **Parameter description**: database column name.
  --channel_detail.mysql_forwarding.column_mappings.[N].json_key
    optional    string    body    **Parameter description**: attribute name of the data to be forwarded.
  --channel_detail.mysql_forwarding.db_name
    optional    string    body    **Parameter description**: name of the MySQL database to be connected.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --channel_detail.mysql_forwarding.enable_ssl
    optional    boolean    body    ** Parameter description**: whether the client uses SSL to connect to the server. The default value is **true**.
  --channel_detail.mysql_forwarding.password
    optional    string    body    **Parameter description**: password of the MySQL database to be connected.
  --channel_detail.mysql_forwarding.table_name
    optional    string    body    **Parameter description**: table name of the MySQL database.
  --channel_detail.mysql_forwarding.username
    optional    string    body    **Parameter description**: username of the MySQL database to be connected.
  --channel_detail.obs_forwarding.bucket_name
    optional    string    body    **Parameter description**: OBS bucket name.
  --channel_detail.obs_forwarding.file_path
    optional    string    body    **Parameter description**: custom directory to store files that will be dumped to OBS. Different directory levels are separated by slashes (/). The directory cannot start or end with a slash (/) or contain two or more consecutive slashes (/).
    **Value**: The value can contain a maximum of 256 characters. Only letters (a–z and A–Z), digits (0–9), underscores (_), hyphens (-), slashes (/), and braces ({}) are allowed. Braces can be used only for template parameters.
    **Template parameters**:
      - *\{YYYY\}*: year
      - *\{MM\}*: month
      - *\{DD\}*: day
      - *\{HH\}*: hour
      - *\{appId\}*: application ID
      - *\{deviceId\}*: device ID
    For example, if the custom directory structure is *\{YYYY\}/\{MM\}/\{DD\}/\{HH\}*, data is generated in the corresponding directory structure **2021>08>11>09** based on the current time during data forwarding.
  --channel_detail.obs_forwarding.location
    optional    string    body    **Parameter description**: region where the OBS bucket is deployed.
  --channel_detail.obs_forwarding.project_id
    optional    string    body    **Parameter description**: ID of the project to which the OBS service belongs.
  --channel_detail.obs_forwarding.region_name
    optional    string    body    **Parameter description**: region where the OBS service is deployed.
  --channel_detail.roma_forwarding.addresses.[N].domain
    optional    string    body    **Parameter description**: domain name of the service.
  --channel_detail.roma_forwarding.addresses.[N].ip
    optional    string    body    **Parameter description**: IP address of the service.
  --channel_detail.roma_forwarding.addresses.[N].port
    optional    integer    body    **Parameter description**: port number of the service.
  --channel_detail.roma_forwarding.password
    optional    string    body    **Parameter description**: password associated with the message to be forwarded to ROMA Connect.
  --channel_detail.roma_forwarding.topic
    optional    string    body    **Parameter description**: topic associated with the message to be forwarded to ROMA Connect.
  --channel_detail.roma_forwarding.username
    optional    string    body    **Parameter description**: username associated with the message to be forwarded to ROMA Connect.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateRuleAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateRuleAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
        "mechanism": "SCRAM-SHA-512",
        "password": "password",
        "project_id": "project_id",
        "region_name": "region_name",
        "security_protocol": "SASL_SSL",
        "topic": "topic",
        "username": "username"
      },
      "dms_rocketmq_forwarding": {
        "addresses": [
          {
            "domain": "huawei.com",
            "ip": "host",
            "port": 443
          }
        ],
        "enable_ssl": true,
        "password": "password",
        "topic": "topic",
        "username": "username"
      },
      "functiongraph_forwarding": {
        "func_name": "test2-1",
        "func_urn": "urn:fss:cn-north-4:46b6f338fc3445b8846c71dfb1fbd9e8:function:csharp:test2-1"
      },
      "http_forwarding": {
        "cert_id": "0ae892cfeff641158920300b2292d2ca",
        "cn_name": "domain:8443",
        "signature_enable": true,
        "sni_enable": false,
        "token": "0ae892cfeff641158920300b2292d2ca",
        "url": "http://host:port/callbackurltest"
      },
      "influxdb_forwarding": {
        "address": {
          "domain": "huawei.com",
          "ip": "host",
          "port": 443
        },
        "column_mappings": [
          {
            "column_name": "column_name",
            "json_key": "json_key"
          }
        ],
        "db_name": "db_name",
        "measurement": "measurement",
        "password": "password",
        "username": "username"
      },
      "mqtt_device_forwarding": {
        "topic": "$topic()/test1",
        "ttl": 0
      },
      "mrs_kafka_forwarding": {
        "addresses": [
          {
            "domain": "huawei.com",
            "ip": "host",
            "port": 443
          }
        ],
        "kerberos_authentication": true,
        "topic": "topic"
      },
      "mysql_forwarding": {
        "address": {
          "domain": "huawei.com",
          "ip": "host",
          "port": 443
        },
        "column_mappings": [
          {
            "column_name": "column_name",
            "json_key": "json_key"
          }
        ],
        "db_name": "db_name",
        "enable_ssl": true,
        "password": "password",
        "table_name": "table_name",
        "username": "username"
      },
      "obs_forwarding": {
        "bucket_name": "bucket_name",
        "file_path": "device_property_report/{YYYY}/{MM}/{DD}/{HH}",
        "location": "location",
        "project_id": "project_id",
        "region_name": "region_name"
      },
      "roma_forwarding": {
        "addresses": [
          {
            "domain": "huawei.com",
            "ip": "host",
            "port": 443
          }
        ],
        "password": "password",
        "topic": "topic",
        "username": "username"
      }
    },
    "rule_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateRuleAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  action_id
    string    Unique rule ID, which is allocated by the platform during rule creation. You do not need to carry this parameter when creating a rule.
  rule_id
    string    ID of the rule triggering condition corresponding to the rule action.
  app_id
    string    Resource space ID.
  channel
    string    Rule action type. Options:
    - **HTTP_FORWARDING**: HTTP service message forwarding.
    - **DIS_FORWARDING**: DIS service message forwarding.
    - **OBS_FORWARDING**: OBS service message forwarding.
    - **AMQP_FORWARDING**: AMQP service message forwarding.
    - **DMS_KAFKA_FORWARDING**: Kafka message forwarding.
    [- **ROMA_FORWARDING**: ROMA Connect message forwarding. (This function is supported only by the Enterprise edition)](tag:hws)
    - **INFLUXDB_FORWARDING**: InfluxDB message forwarding. [(This function is supported only by the Standard and Enterprise editions.)](tag:hws)
    - **MYSQL_FORWARDING**: MySQL message forwarding. [(This function is supported only by the Standard and Enterprise editions.)](tag:hws)
    - **FUNCTIONGRAPH_FORWARDING**: FunctionGraph message forwarding. [(This function is supported only by the Standard and Enterprise editions.)](tag:hws)
    - **MQTT_DEVICE_FORWARDING**: Mqtt device forwarding.[(This function is supported only by the Standard and Enterprise editions.)](tag:hws)
    [- **MRS_KAFKA_FORWARDING**: MRS Kafka message forwarding. (This function is supported only by the Enterprise edition)](tag:hws)
    [- **DMS_ROCKETMQ_FORWARDING**: RocketMQ message forwarding. (This function is supported only by the Standard and Enterprise editions.)](tag:hws)
  channel_detail.http_forwarding.url
    string    **Parameter description**: IP address of the HTTP server for receiving data that meets the rule triggering condition.
  channel_detail.http_forwarding.cert_id
    string    **Parameter description**: certificate ID. For details about how to obtain a certificate ID, see [[step 3 in Loading the CA Certificate](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section3)](tag:hws)[[step 3 in Loading the CA Certificate](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section3)](tag:hws_hk).
  channel_detail.http_forwarding.cn_name
    string    **Parameter description**: If **sni_enable** is set to **true**, this parameter is mandatory and the value is the domain name of the server certificate, for example, **domain:8443**. If **sni_enable** is set to **false**, this parameter is left blank by default.
  channel_detail.http_forwarding.sni_enable
    boolean    **Parameter description**: The HTTPS server and client must support this function. The default value is **false**. If this parameter is set to **true**, the HTTPS client needs to carry **cn_name** when initiating a request. The HTTPS server returns the corresponding certificate based on **cn_name**. If this parameter is set to **false**, this function is disabled.
  channel_detail.http_forwarding.signature_enable
    boolean    **Parameter description**: whether to enable a signature. The token takes effect only when this parameter is set to **true**. You are advised to set this parameter to **true** to use the token signature to check whether messages are from the platform.
  channel_detail.http_forwarding.token
    string    **Parameter description**: Token used to generate a signature. The client can use the token to generate a signature based on rules and compare the signature with that carried in the push message for security verification. **Value**: The value can contain 3 to 32 characters. Only letters and digits are allowed. For details, see [[Token-based IoT Platform Authentication for HTTP/HTTPS Subscription/Push](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section6)].
  channel_detail.dis_forwarding.region_name
    string    **Parameter description**: region where the DIS service is deployed.
  channel_detail.dis_forwarding.project_id
    string    **Parameter description**: ID of the project to which the DIS service belongs.
  channel_detail.dis_forwarding.stream_name
    string    **Parameter description**: DIS stream name. Either **stream_id** or **stream_name** must be carried. If both parameters are carried, **stream_id** is used.
  channel_detail.dis_forwarding.stream_id
    string    **Parameter description**: DIS stream ID. Either **stream_id** or **stream_name** must be carried. If both parameters are carried, **stream_id** is used.
  channel_detail.obs_forwarding.region_name
    string    **Parameter description**: region where the OBS service is deployed.
  channel_detail.obs_forwarding.project_id
    string    **Parameter description**: ID of the project to which the OBS service belongs.
  channel_detail.obs_forwarding.bucket_name
    string    **Parameter description**: OBS bucket name.
  channel_detail.obs_forwarding.location
    string    **Parameter description**: region where the OBS bucket is deployed.
  channel_detail.obs_forwarding.file_path
    string    **Parameter description**: custom directory to store files that will be dumped to OBS. Different directory levels are separated by slashes (/). The directory cannot start or end with a slash (/) or contain two or more consecutive slashes (/).
    **Value**: The value can contain a maximum of 256 characters. Only letters (a–z and A–Z), digits (0–9), underscores (_), hyphens (-), slashes (/), and braces ({}) are allowed. Braces can be used only for template parameters.
    **Template parameters**:
      - *\{YYYY\}*: year
      - *\{MM\}*: month
      - *\{DD\}*: day
      - *\{HH\}*: hour
      - *\{appId\}*: application ID
      - *\{deviceId\}*: device ID
    For example, if the custom directory structure is *\{YYYY\}/\{MM\}/\{DD\}/\{HH\}*, data is generated in the corresponding directory structure **2021>08>11>09** based on the current time during data forwarding.
  channel_detail.amqp_forwarding.queue_name
    string    **Parameter description**: AMQP queue for receiving data that meets the rule triggering condition.
  channel_detail.dms_kafka_forwarding.region_name
    string    **Parameter description**: region where the Kafka service is deployed.
  channel_detail.dms_kafka_forwarding.project_id
    string    **Parameter description**: ID of the project to which the Kafka service belongs.
  channel_detail.dms_kafka_forwarding.addresses.[N].ip
    string    **Parameter description**: IP address of the service.
  channel_detail.dms_kafka_forwarding.addresses.[N].port
    integer    **Parameter description**: port number of the service.
  channel_detail.dms_kafka_forwarding.addresses.[N].domain
    string    **Parameter description**: domain name of the service.
  channel_detail.dms_kafka_forwarding.topic
    string    **Parameter description**: topic associated with the message to be forwarded to Kafka.
  channel_detail.dms_kafka_forwarding.username
    string    **Parameter description**: username associated with the message to be forwarded to Kafka.
  channel_detail.dms_kafka_forwarding.password
    string    **Parameter description**: password associated with the message to be forwarded to Kafka.
  channel_detail.dms_kafka_forwarding.mechanism
    string    **Parameter description**: SASL authentication mechanism associated with the message to be forwarded to Kafka.
    **Options**:
    - **PAAS**: In this mode, data is not encrypted and transmitted in plaintext, which is insecure. You are advised to use a more secure data encryption mode.
    - **PLAIN**: SASL/PLAIN authentication. You must enter the username and password. It is a simple username and password verification mechanism. It is not recommended in the SASL_PLAINTEXT scenario.
    - **SCRAM-SHA-512**: SASL/SCRAM-SHA-512 authentication. You must enter the username and password. This mechanism uses the hash algorithm to generate credentials for usernames and passwords to verify identities. SCRAM-SHA-512 is more secure than PLAIN.
  channel_detail.dms_kafka_forwarding.security_protocol
    string    **Parameter description**: Kafka transmission security protocol. If this parameter is left blank, the default value **SASL_SSL** is used. This parameter does not take effect when **mechanism** is set to **PAAS** or left empty.
    **Options**:
    - **SASL_SSL**: Data is encrypted with SSL certificates for high-security transmission. Account and password authentication is supported.
    - **SASL_PLAINTEXT**: Data is transmitted in plaintext with username and password authentication. It is recommended that **mechanism** is set to **SCRAM-SHA-512**.
  channel_detail.roma_forwarding.addresses.[N].ip
    string    **Parameter description**: IP address of the service.
  channel_detail.roma_forwarding.addresses.[N].port
    integer    **Parameter description**: port number of the service.
  channel_detail.roma_forwarding.addresses.[N].domain
    string    **Parameter description**: domain name of the service.
  channel_detail.roma_forwarding.topic
    string    **Parameter description**: topic associated with the message to be forwarded to ROMA Connect.
  channel_detail.roma_forwarding.username
    string    **Parameter description**: username associated with the message to be forwarded to ROMA Connect.
  channel_detail.roma_forwarding.password
    string    **Parameter description**: password associated with the message to be forwarded to ROMA Connect.
  channel_detail.mysql_forwarding.address.ip
    string    **Parameter description**: IP address of the service.
  channel_detail.mysql_forwarding.address.port
    integer    **Parameter description**: port number of the service.
  channel_detail.mysql_forwarding.address.domain
    string    **Parameter description**: domain name of the service.
  channel_detail.mysql_forwarding.db_name
    string    **Parameter description**: name of the MySQL database to be connected.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  channel_detail.mysql_forwarding.username
    string    **Parameter description**: username of the MySQL database to be connected.
  channel_detail.mysql_forwarding.password
    string    **Parameter description**: password of the MySQL database to be connected.
  channel_detail.mysql_forwarding.enable_ssl
    boolean    ** Parameter description**: whether the client uses SSL to connect to the server. The default value is **true**.
  channel_detail.mysql_forwarding.table_name
    string    **Parameter description**: table name of the MySQL database.
  channel_detail.mysql_forwarding.column_mappings.[N].column_name
    string    **Parameter description**: database column name.
  channel_detail.mysql_forwarding.column_mappings.[N].json_key
    string    **Parameter description**: attribute name of the data to be forwarded.
  channel_detail.influxdb_forwarding.address.ip
    string    **Parameter description**: IP address of the service.
  channel_detail.influxdb_forwarding.address.port
    integer    **Parameter description**: port number of the service.
  channel_detail.influxdb_forwarding.address.domain
    string    **Parameter description**: domain name of the service.
  channel_detail.influxdb_forwarding.db_name
    string    **Parameter description**: name of the InfluxDB database to be connected. The database will be automatically created if it does not exist.
  channel_detail.influxdb_forwarding.username
    string    **Parameter description**: username of the InfluxDB database to be connected.
  channel_detail.influxdb_forwarding.password
    string    **Parameter description**: password of the InfluxDB database to be connected.
  channel_detail.influxdb_forwarding.measurement
    string    **Parameter description**: measurement of the InfluxDB database. The measurement will be automatically created if it does not exist.
  channel_detail.influxdb_forwarding.column_mappings.[N].column_name
    string    **Parameter description**: database column name.
  channel_detail.influxdb_forwarding.column_mappings.[N].json_key
    string    **Parameter description**: attribute name of the data to be forwarded.
  channel_detail.functiongraph_forwarding.func_urn
    string    **Parameter description**: Function Uniform Resource Name (URN), which uniquely identifies a function.
  channel_detail.functiongraph_forwarding.func_name
    string    **Parameter description**: function name.
  channel_detail.mrs_kafka_forwarding.addresses.[N].ip
    string    **Parameter description**: IP address of the service.
  channel_detail.mrs_kafka_forwarding.addresses.[N].port
    integer    **Parameter description**: port number of the service.
  channel_detail.mrs_kafka_forwarding.addresses.[N].domain
    string    **Parameter description**: domain name of the service.
  channel_detail.mrs_kafka_forwarding.topic
    string    **Parameter description**: topic associated with the message to be forwarded to Kafka.
  channel_detail.mrs_kafka_forwarding.kerberos_authentication
    boolean    Whether to enable Kerberos authentication. The default value is **false**.
  channel_detail.dms_rocketmq_forwarding.addresses.[N].ip
    string    **Parameter description**: IP address of the service.
  channel_detail.dms_rocketmq_forwarding.addresses.[N].port
    integer    **Parameter description**: port number of the service.
  channel_detail.dms_rocketmq_forwarding.addresses.[N].domain
    string    **Parameter description**: domain name of the service.
  channel_detail.dms_rocketmq_forwarding.topic
    string    **Parameter description**: topic associated with the message to be forwarded to RocketMQ.
  channel_detail.dms_rocketmq_forwarding.username
    string    **Parameter description**: username associated with the message to be forwarded to RocketMQ.
  channel_detail.dms_rocketmq_forwarding.password
    string    **Parameter description**: password associated with the message to be forwarded to RocketMQ.
  channel_detail.dms_rocketmq_forwarding.enable_ssl
    boolean    Whether to enable SSL. The default value is **true**.
  channel_detail.mqtt_device_forwarding.topic
    string    **Parameter description**: MQTT topic for message re-publishing.
  channel_detail.mqtt_device_forwarding.ttl
    integer    **Parameter description**：Message re-publishing expiration time, in minutes.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "action_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce1",
  "app_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce2",
  "channel": "HTTP_FORWARDING",
  "channel_detail": {
    "http_forwarding": {
      "url": "http://host:port/callbackurltest"
    }
  },
  "rule_id": "1a7ffc5c-d89c-44dd-8265-b1653d951ce0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
