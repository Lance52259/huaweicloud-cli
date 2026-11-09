# CreatePushChannel

创建外部推送通道

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/push-channels`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --channel
    required    string    body    通道
  --endpoint
    required    string    body    推送的地址
  --name
    required    string    body    推送通道名称
  --channel_id
    optional    string    body    推送通道ID,非必填，若用户不填，则系统自动生成
  --description
    optional    string    body    推送通道描述
  --influxdb2_channel_detail.connection_info.token
    optional    string    body    鉴权token
  --influxdb2_channel_detail.connection_info.trust_certs
    optional    object    body    客户端信任证书列表
  --influxdb2_channel_detail.connection_info.verify_hostname
    optional    boolean    body    客户端是否开启校验域名
  --influxdb2_channel_detail.push_info.device_data.bucket
    optional    string    body    数据存储的地方，结合了数据库和存储周期的概念
  --influxdb2_channel_detail.push_info.device_data.format
    optional    string    body    数据格式转换类型
  --influxdb2_channel_detail.push_info.device_data.organization
    optional    string    body    一组用户的工作空间，一组用户下可以创建多个bucket
  --iotdb_channel_detail.connection_info.password
    optional    string    body    鉴权密码
  --iotdb_channel_detail.connection_info.username
    optional    string    body    鉴权用户名
  --iotdb_channel_detail.push_info.device_data.format
    optional    string    body    数据格式转换类型
  --iotdb_channel_detail.push_info.device_data.storage_group
    optional    string    body    数据存储的存储组
  --mqtt_channel_detail.connection_info.password
    optional    string    body    鉴权密码
  --mqtt_channel_detail.connection_info.trust_certs
    optional    object    body    客户端信任证书列表
  --mqtt_channel_detail.connection_info.username
    optional    string    body    鉴权用户名
  --mqtt_channel_detail.connection_info.verify_hostname
    optional    boolean    body    客户端是否开启校验域名
  --mqtt_channel_detail.push_info.device_data.format
    optional    string    body    数据格式转换类型
  --mqtt_channel_detail.push_info.device_data.qos
    optional    integer    body    Mqtt的服务质量
  --mqtt_channel_detail.push_info.device_data.topic
    optional    string    body    client推送的topic
  --pulsar_channel_detail.connection_info.token
    optional    string    body    鉴权token
  --pulsar_channel_detail.push_info.device_data.topic
    optional    string    body    client推送的topic
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge CreatePushChannel/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreatePushChannel/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "channel": "MQTT|IoTDB|InfluxDB2|Pulsar",
    "channel_id": "123456",
    "description": "这是一个推送通道",
    "endpoint": "ssl://127.0.0.1:8080|https://127.0.0.1:8080|http://127.0.0.1:8080|127.0.0.1:8080|pulsar+ssl://127.0.0.1:6651",
    "influxdb2_channel_detail": {
      "connection_info": {
        "token": "string",
        "trust_certs": [
          ""
        ],
        "verify_hostname": true
      },
      "push_info": {
        "device_data": {
          "bucket": "edge",
          "format": "iotda_1.0",
          "organization": "edge"
        }
      }
    },
    "iotdb_channel_detail": {
      "connection_info": {
        "password": "string",
        "username": "string"
      },
      "push_info": {
        "device_data": {
          "format": "iotda_1.0",
          "storage_group": "edge"
        }
      }
    },
    "mqtt_channel_detail": {
      "connection_info": {
        "password": "string",
        "trust_certs": [
          ""
        ],
        "username": "string",
        "verify_hostname": true
      },
      "push_info": {
        "device_data": {
          "format": "iotda_1.0",
          "qos": 1,
          "topic": "$oc/gateway/properties/report"
        }
      }
    },
    "name": "规则1",
    "pulsar_channel_detail": {
      "connection_info": {
        "token": "string"
      },
      "push_info": {
        "device_data": {
          "topic": "string"
        }
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge CreatePushChannel/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  channel_id
    string    推送通道ID
  name
    string    推送通道名称
  channel
    string    通道
  description
    string    推送通道描述
  endpoint
    string    推送的地址
  mqtt_channel_detail.connection_info.username
    string    鉴权用户名
  mqtt_channel_detail.connection_info.trust_certs
    object    客户端信任证书列表
  mqtt_channel_detail.connection_info.verify_hostname
    boolean    客户端是否开启校验域名
  mqtt_channel_detail.push_info.device_data.topic
    string    client推送的topic
  mqtt_channel_detail.push_info.device_data.format
    string    数据格式转换类型
  mqtt_channel_detail.push_info.device_data.qos
    integer    MQTT的服务质量
  iotdb_channel_detail.connection_info.username
    string    鉴权用户名
  iotdb_channel_detail.connection_info.password
    string    鉴权密码
  iotdb_channel_detail.push_info.device_data.storage_group
    string    数据存储的存储组
  iotdb_channel_detail.push_info.device_data.format
    string    数据格式转换类型
  influxdb2_channel_detail.connection_info.token
    string    鉴权token
  influxdb2_channel_detail.connection_info.trust_certs
    object    客户端信任证书列表
  influxdb2_channel_detail.connection_info.verify_hostname
    boolean    客户端是否开启校验域名
  influxdb2_channel_detail.push_info.device_data.organization
    string    一组用户的工作空间，一组用户下可以创建多个bucket
  influxdb2_channel_detail.push_info.device_data.bucket
    string    数据存储的地方，结合了数据库和存储周期的概念
  influxdb2_channel_detail.push_info.device_data.format
    string    数据格式转换类型
  pulsar_channel_detail.connection_info.token
    string    鉴权token
  pulsar_channel_detail.push_info.device_data.topic
    string    client推送的topic
  create_time
    string    创建时间
  update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "channel": "MQTT",
  "channel_id": "123456",
  "create_time": "2020-05-28T11:31:29.740Z",
  "description": "这是一个推送通道",
  "endpoint": "ssl://068b72f3b75444dda67cc6e2286a4c20.apic.cn-south-1.huaweicloudapis.com",
  "mqtt_channel_detail": {
    "connection_info": {
      "trust_certs": [
        "cert1"
      ],
      "username": "admin",
      "verify_hostname": true
    },
    "push_info": {
      "device_data": {
        "format": "iotda_1.0",
        "qos": 1,
        "topic": "$oc/gateway/properties/report"
      }
    }
  },
  "name": "规则1",
  "update_time": "2020-05-28T11:31:29.740Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
