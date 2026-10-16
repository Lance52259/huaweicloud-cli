# ListNewConfigs

查询系统支持的Anti-DDoS防护策略配置的可选范围，用户根据范围列表选择适合自已业务的防护策略进行Anti-DDoS流量清洗。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/antiddos/query-config-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud AntiDDoS ListNewConfigs/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  traffic_limited_list.[N].traffic_pos_id
    integer    流量分段ID，取值范围：1：10M;2：30M;3：50M;4：70M;5：100M;6：150M;7：200M;8：250M;9：300M;10：500M;11：800M;88：1000M;99：默认防护。
  traffic_limited_list.[N].traffic_per_second
    integer    每秒流量（Mbit/s）阈值
  traffic_limited_list.[N].packet_per_second
    integer    每秒报文数（个/s）阈值
  http_limited_list.[N].http_request_pos_id
    integer    HTTP请求数分段ID，固定值为1
  http_limited_list.[N].http_packet_per_second
    integer    每秒HTTP请求数（个/s）阈值
  connection_limited_list.[N].cleaning_access_pos_id
    integer    清洗时访问限制分段ID，取值范围：1：10M;2：30M;3：50M;4：70M;5：100M;6：150M;7：200M;8：250M;9：300M;10：500M;11：800M;88：1000M;99：默认防护。
  connection_limited_list.[N].new_connection_limited
    integer    单一源IP新建连接个数
  connection_limited_list.[N].total_connection_limited
    integer    单一源IP连接数总个数
  extend_ddos_config.[N].SetID
    integer    配置分段ID
  extend_ddos_config.[N].new_connection_limited
    integer    单一源IP新建连接个数
  extend_ddos_config.[N].total_connection_limited
    integer    单一源IP连接数总个数
  extend_ddos_config.[N].http_packet_per_second
    integer    每秒HTTP请求数（个/s）阈值
  extend_ddos_config.[N].traffic_per_second
    integer    每秒流量（Mbit/s）阈值
  extend_ddos_config.[N].packet_per_second
    integer    每秒报文数（个/s）阈值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connection_limited_list": [
    {
      "cleaning_access_pos_id": 1,
      "new_connection_limited": 10,
      "total_connection_limited": 30
    },
    {
      "cleaning_access_pos_id": 2,
      "new_connection_limited": 20,
      "total_connection_limited": 100
    },
    {
      "cleaning_access_pos_id": 3,
      "new_connection_limited": 30,
      "total_connection_limited": 200
    },
    {
      "cleaning_access_pos_id": 4,
      "new_connection_limited": 40,
      "total_connection_limited": 250
    },
    {
      "cleaning_access_pos_id": 5,
      "new_connection_limited": 50,
      "total_connection_limited": 300
    },
    {
      "cleaning_access_pos_id": 6,
      "new_connection_limited": 60,
      "total_connection_limited": 500
    },
    {
      "cleaning_access_pos_id": 7,
      "new_connection_limited": 70,
      "total_connection_limited": 600
    },
    {
      "cleaning_access_pos_id": 8,
      "new_connection_limited": 80,
      "total_connection_limited": 700
    }
  ],
  "extend_ddos_config": [],
  "http_limited_list": [
    {
      "http_packet_per_second": 100,
      "http_request_pos_id": 1
    },
    {
      "http_packet_per_second": 150,
      "http_request_pos_id": 2
    },
    {
      "http_packet_per_second": 240,
      "http_request_pos_id": 3
    },
    {
      "http_packet_per_second": 350,
      "http_request_pos_id": 4
    },
    {
      "http_packet_per_second": 480,
      "http_request_pos_id": 5
    },
    {
      "http_packet_per_second": 550,
      "http_request_pos_id": 6
    },
    {
      "http_packet_per_second": 700,
      "http_request_pos_id": 7
    },
    {
      "http_packet_per_second": 850,
      "http_request_pos_id": 8
    },
    {
      "http_packet_per_second": 1000,
      "http_request_pos_id": 9
    },
    {
      "http_packet_per_second": 1500,
      "http_request_pos_id": 10
    },
    {
      "http_packet_per_second": 2000,
      "http_request_pos_id": 11
    },
    {
      "http_packet_per_second": 3000,
      "http_request_pos_id": 12
    },
    {
      "http_packet_per_second": 5000,
      "http_request_pos_id": 13
    },
    {
      "http_packet_per_second": 10000,
      "http_request_pos_id": 14
    },
    {
      "http_packet_per_second": 20000,
      "http_request_pos_id": 15
    }
  ],
  "traffic_limited_list": [
    {
      "packet_per_second": 2000,
      "traffic_per_second": 10,
      "traffic_pos_id": 1
    },
    {
      "packet_per_second": 6000,
      "traffic_per_second": 30,
      "traffic_pos_id": 2
    },
    {
      "packet_per_second": 10000,
      "traffic_per_second": 50,
      "traffic_pos_id": 3
    },
    {
      "packet_per_second": 15000,
      "traffic_per_second": 70,
      "traffic_pos_id": 4
    },
    {
      "packet_per_second": 20000,
      "traffic_per_second": 100,
      "traffic_pos_id": 5
    },
    {
      "packet_per_second": 25000,
      "traffic_per_second": 150,
      "traffic_pos_id": 6
    },
    {
      "packet_per_second": 35000,
      "traffic_per_second": 200,
      "traffic_pos_id": 7
    },
    {
      "packet_per_second": 50000,
      "traffic_per_second": 250,
      "traffic_pos_id": 8
    },
    {
      "packet_per_second": 70000,
      "traffic_per_second": 300,
      "traffic_pos_id": 9
    },
    {
      "packet_per_second": 300000,
      "traffic_per_second": 1000,
      "traffic_pos_id": 88
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
