# ListNewConfigs

Querying Optional Anti-DDoS Defense Policies

- Service: AntiDDoS (AntiDDoS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/antiddos/query-config-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud AntiDDoS ListNewConfigs/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  traffic_limited_list.[N].traffic_pos_id
    integer    Position ID of traffic
  traffic_limited_list.[N].traffic_per_second
    integer    Threshold of traffic per second (Mbit/s)
  traffic_limited_list.[N].packet_per_second
    integer    Threshold of number of packets per second
  http_limited_list.[N].http_request_pos_id
    integer    Position ID of number of HTTP requests
  http_limited_list.[N].http_packet_per_second
    integer    Threshold of number of HTTP requests per second
  connection_limited_list.[N].cleaning_access_pos_id
    integer    Position ID of access limit during cleaning
  connection_limited_list.[N].new_connection_limited
    integer    Number of new connections of a source IP address
  connection_limited_list.[N].total_connection_limited
    integer    Total number of connections of a source IP address
  extend_ddos_config.[N].SetID
    integer    Position ID of config
  extend_ddos_config.[N].new_connection_limited
    integer    Number of new connections of a source IP address
  extend_ddos_config.[N].total_connection_limited
    integer    Total number of connections of a source IP address
  extend_ddos_config.[N].http_packet_per_second
    integer    Threshold of number of HTTP requests per second
  extend_ddos_config.[N].traffic_per_second
    integer    Threshold of traffic per second (Mbit/s)
  extend_ddos_config.[N].packet_per_second
    integer    Threshold of number of packets per second
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
