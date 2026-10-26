# ListRuleActions

This API is used by an application to query the rule action list on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/routing-rule/actions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. You can log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID.
  --app_id
    optional    string    query    **Parameter description**: resource space ID. This parameter is optional. This parameter is valid only when **rule_id** is not carried and **app_type** is set to **APP**. If **app_id** is specified, rule actions in the specified resource space are queried. If **app_id** is not specified, rule actions in the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0) are queried.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --app_type
    optional    string    query    **Parameter description**: application scope of the tenant rule.
    **Options**:
    - **GLOBAL**: The rule takes effect for all resources under the tenant.
    - **APP**: The rule takes effect for resources in a resource space. If **app_id** is specified, rule actions in the specified resource space are queried. If **app_id** is not specified, rule actions in the [default resource space](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0006.html#section0) are queried.
  --channel
    optional    string    query    **Parameter description**: type of the rule action.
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
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page. By default, 10 records are displayed on each page. A maximum of 50 records can be displayed on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: The value is a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. - To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
  --rule_id
    optional    string    query    **Parameter description**: ID of the rule triggering condition.
    **Value**: The value can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListRuleActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListRuleActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListRuleActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  actions.[N].action_id
    string    Unique rule ID, which is allocated by the platform during rule creation. You do not need to carry this parameter when creating a rule.
  actions.[N].rule_id
    string    ID of the rule triggering condition corresponding to the rule action.
  actions.[N].app_id
    string    Resource space ID.
  actions.[N].channel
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
  actions.[N].channel_detail.http_forwarding.url
    string    **Parameter description**: IP address of the HTTP server for receiving data that meets the rule triggering condition.
  actions.[N].channel_detail.http_forwarding.cert_id
    string    **Parameter description**: certificate ID. For details about how to obtain a certificate ID, see [[step 3 in Loading the CA Certificate](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section3)](tag:hws)[[step 3 in Loading the CA Certificate](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section3)](tag:hws_hk).
  actions.[N].channel_detail.http_forwarding.cn_name
    string    **Parameter description**: If **sni_enable** is set to **true**, this parameter is mandatory and the value is the domain name of the server certificate, for example, **domain:8443**. If **sni_enable** is set to **false**, this parameter is left blank by default.
  actions.[N].channel_detail.http_forwarding.sni_enable
    boolean    **Parameter description**: The HTTPS server and client must support this function. The default value is **false**. If this parameter is set to **true**, the HTTPS client needs to carry **cn_name** when initiating a request. The HTTPS server returns the corresponding certificate based on **cn_name**. If this parameter is set to **false**, this function is disabled.
  actions.[N].channel_detail.http_forwarding.signature_enable
    boolean    **Parameter description**: whether to enable a signature. The token takes effect only when this parameter is set to **true**. You are advised to set this parameter to **true** to use the token signature to check whether messages are from the platform.
  actions.[N].channel_detail.http_forwarding.token
    string    **Parameter description**: Token used to generate a signature. The client can use the token to generate a signature based on rules and compare the signature with that carried in the push message for security verification. **Value**: The value can contain 3 to 32 characters. Only letters and digits are allowed. For details, see [[Token-based IoT Platform Authentication for HTTP/HTTPS Subscription/Push](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0001.html#section6)].
  actions.[N].channel_detail.dis_forwarding.region_name
    string    **Parameter description**: region where the DIS service is deployed.
  actions.[N].channel_detail.dis_forwarding.project_id
    string    **Parameter description**: ID of the project to which the DIS service belongs.
  actions.[N].channel_detail.dis_forwarding.stream_name
    string    **Parameter description**: DIS stream name. Either **stream_id** or **stream_name** must be carried. If both parameters are carried, **stream_id** is used.
  actions.[N].channel_detail.dis_forwarding.stream_id
    string    **Parameter description**: DIS stream ID. Either **stream_id** or **stream_name** must be carried. If both parameters are carried, **stream_id** is used.
  actions.[N].channel_detail.obs_forwarding.region_name
    string    **Parameter description**: region where the OBS service is deployed.
  actions.[N].channel_detail.obs_forwarding.project_id
    string    **Parameter description**: ID of the project to which the OBS service belongs.
  actions.[N].channel_detail.obs_forwarding.bucket_name
    string    **Parameter description**: OBS bucket name.
  actions.[N].channel_detail.obs_forwarding.location
    string    **Parameter description**: region where the OBS bucket is deployed.
  actions.[N].channel_detail.obs_forwarding.file_path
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
  actions.[N].channel_detail.amqp_forwarding.queue_name
    string    **Parameter description**: AMQP queue for receiving data that meets the rule triggering condition.
  actions.[N].channel_detail.dms_kafka_forwarding.region_name
    string    **Parameter description**: region where the Kafka service is deployed.
  actions.[N].channel_detail.dms_kafka_forwarding.project_id
    string    **Parameter description**: ID of the project to which the Kafka service belongs.
  actions.[N].channel_detail.dms_kafka_forwarding.addresses.[N].ip
    string    **Parameter description**: IP address of the service.
  actions.[N].channel_detail.dms_kafka_forwarding.addresses.[N].port
    integer    **Parameter description**: port number of the service.
  actions.[N].channel_detail.dms_kafka_forwarding.addresses.[N].domain
    string    **Parameter description**: domain name of the service.
  actions.[N].channel_detail.dms_kafka_forwarding.topic
    string    **Parameter description**: topic associated with the message to be forwarded to Kafka.
  actions.[N].channel_detail.dms_kafka_forwarding.username
    string    **Parameter description**: username associated with the message to be forwarded to Kafka.
  actions.[N].channel_detail.dms_kafka_forwarding.password
    string    **Parameter description**: password associated with the message to be forwarded to Kafka.
  actions.[N].channel_detail.dms_kafka_forwarding.mechanism
    string    **Parameter description**: SASL authentication mechanism associated with the message to be forwarded to Kafka.
    **Options**:
    - **PAAS**: In this mode, data is not encrypted and transmitted in plaintext, which is insecure. You are advised to use a more secure data encryption mode.
    - **PLAIN**: SASL/PLAIN authentication. You must enter the username and password. It is a simple username and password verification mechanism. It is not recommended in the SASL_PLAINTEXT scenario.
    - **SCRAM-SHA-512**: SASL/SCRAM-SHA-512 authentication. You must enter the username and password. This mechanism uses the hash algorithm to generate credentials for usernames and passwords to verify identities. SCRAM-SHA-512 is more secure than PLAIN.
  actions.[N].channel_detail.dms_kafka_forwarding.security_protocol
    string    **Parameter description**: Kafka transmission security protocol. If this parameter is left blank, the default value **SASL_SSL** is used. This parameter does not take effect when **mechanism** is set to **PAAS** or left empty.
    **Options**:
    - **SASL_SSL**: Data is encrypted with SSL certificates for high-security transmission. Account and password authentication is supported.
    - **SASL_PLAINTEXT**: Data is transmitted in plaintext with username and password authentication. It is recommended that **mechanism** is set to **SCRAM-SHA-512**.
  actions.[N].channel_detail.roma_forwarding.addresses.[N].ip
    string    **Parameter description**: IP address of the service.
  actions.[N].channel_detail.roma_forwarding.addresses.[N].port
    integer    **Parameter description**: port number of the service.
  actions.[N].channel_detail.roma_forwarding.addresses.[N].domain
    string    **Parameter description**: domain name of the service.
  actions.[N].channel_detail.roma_forwarding.topic
    string    **Parameter description**: topic associated with the message to be forwarded to ROMA Connect.
  actions.[N].channel_detail.roma_forwarding.username
    string    **Parameter description**: username associated with the message to be forwarded to ROMA Connect.
  actions.[N].channel_detail.roma_forwarding.password
    string    **Parameter description**: password associated with the message to be forwarded to ROMA Connect.
  actions.[N].channel_detail.mysql_forwarding.address.ip
    string    **Parameter description**: IP address of the service.
  actions.[N].channel_detail.mysql_forwarding.address.port
    integer    **Parameter description**: port number of the service.
  actions.[N].channel_detail.mysql_forwarding.address.domain
    string    **Parameter description**: domain name of the service.
  actions.[N].channel_detail.mysql_forwarding.db_name
    string    **Parameter description**: name of the MySQL database to be connected.
    **Value**: The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  actions.[N].channel_detail.mysql_forwarding.username
    string    **Parameter description**: username of the MySQL database to be connected.
  actions.[N].channel_detail.mysql_forwarding.password
    string    **Parameter description**: password of the MySQL database to be connected.
  actions.[N].channel_detail.mysql_forwarding.enable_ssl
    boolean    ** Parameter description**: whether the client uses SSL to connect to the server. The default value is **true**.
  actions.[N].channel_detail.mysql_forwarding.table_name
    string    **Parameter description**: table name of the MySQL database.
  actions.[N].channel_detail.mysql_forwarding.column_mappings.[N].column_name
    string    **Parameter description**: database column name.
  actions.[N].channel_detail.mysql_forwarding.column_mappings.[N].json_key
    string    **Parameter description**: attribute name of the data to be forwarded.
  actions.[N].channel_detail.influxdb_forwarding.address.ip
    string    **Parameter description**: IP address of the service.
  actions.[N].channel_detail.influxdb_forwarding.address.port
    integer    **Parameter description**: port number of the service.
  actions.[N].channel_detail.influxdb_forwarding.address.domain
    string    **Parameter description**: domain name of the service.
  actions.[N].channel_detail.influxdb_forwarding.db_name
    string    **Parameter description**: name of the InfluxDB database to be connected. The database will be automatically created if it does not exist.
  actions.[N].channel_detail.influxdb_forwarding.username
    string    **Parameter description**: username of the InfluxDB database to be connected.
  actions.[N].channel_detail.influxdb_forwarding.password
    string    **Parameter description**: password of the InfluxDB database to be connected.
  actions.[N].channel_detail.influxdb_forwarding.measurement
    string    **Parameter description**: measurement of the InfluxDB database. The measurement will be automatically created if it does not exist.
  actions.[N].channel_detail.influxdb_forwarding.column_mappings.[N].column_name
    string    **Parameter description**: database column name.
  actions.[N].channel_detail.influxdb_forwarding.column_mappings.[N].json_key
    string    **Parameter description**: attribute name of the data to be forwarded.
  actions.[N].channel_detail.functiongraph_forwarding.func_urn
    string    **Parameter description**: Function Uniform Resource Name (URN), which uniquely identifies a function.
  actions.[N].channel_detail.functiongraph_forwarding.func_name
    string    **Parameter description**: function name.
  actions.[N].channel_detail.mrs_kafka_forwarding.addresses.[N].ip
    string    **Parameter description**: IP address of the service.
  actions.[N].channel_detail.mrs_kafka_forwarding.addresses.[N].port
    integer    **Parameter description**: port number of the service.
  actions.[N].channel_detail.mrs_kafka_forwarding.addresses.[N].domain
    string    **Parameter description**: domain name of the service.
  actions.[N].channel_detail.mrs_kafka_forwarding.topic
    string    **Parameter description**: topic associated with the message to be forwarded to Kafka.
  actions.[N].channel_detail.mrs_kafka_forwarding.kerberos_authentication
    boolean    Whether to enable Kerberos authentication. The default value is **false**.
  actions.[N].channel_detail.dms_rocketmq_forwarding.addresses.[N].ip
    string    **Parameter description**: IP address of the service.
  actions.[N].channel_detail.dms_rocketmq_forwarding.addresses.[N].port
    integer    **Parameter description**: port number of the service.
  actions.[N].channel_detail.dms_rocketmq_forwarding.addresses.[N].domain
    string    **Parameter description**: domain name of the service.
  actions.[N].channel_detail.dms_rocketmq_forwarding.topic
    string    **Parameter description**: topic associated with the message to be forwarded to RocketMQ.
  actions.[N].channel_detail.dms_rocketmq_forwarding.username
    string    **Parameter description**: username associated with the message to be forwarded to RocketMQ.
  actions.[N].channel_detail.dms_rocketmq_forwarding.password
    string    **Parameter description**: password associated with the message to be forwarded to RocketMQ.
  actions.[N].channel_detail.dms_rocketmq_forwarding.enable_ssl
    boolean    Whether to enable SSL. The default value is **true**.
  actions.[N].channel_detail.mqtt_device_forwarding.topic
    string    **Parameter description**: MQTT topic for message re-publishing.
  actions.[N].channel_detail.mqtt_device_forwarding.ttl
    integer    **Parameter description**：Message re-publishing expiration time, in minutes.
  count
    integer    Total number of records that meet the query conditions.
  marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
