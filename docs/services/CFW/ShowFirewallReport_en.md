# ShowFirewallReport

This API is used to query security reports.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/report/{{report_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_id
    required    string    path    **Definition**
    Security report ID, which can be obtained by calling the API for [querying the security report sending history]. The value is obtained from **data.records.report_id** in the return value.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --report_profile_id
    required    string    query    **Definition**
    Security report template ID.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ShowFirewallReport --cli-profile=profileName --project_id=value --report_id=value --fw_instance_id=value --report_profile_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.attack_info.dst_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.attack_info.dst_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.attack_info.dst_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.attack_info.ips_mode
    integer    **Definition**
    Intrusion prevention status.
    **Range**
    N/A
  data.attack_info.level.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.attack_info.level.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.attack_info.level.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.attack_info.rule.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.attack_info.rule.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.attack_info.rule.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.attack_info.src_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.attack_info.src_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.attack_info.src_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.attack_info.trend.[N].agg_time
    integer    **Definition**
    Aggregation time.
    **Range**
    N/A
  data.attack_info.trend.[N].bps
    number    **Definition**
    Bandwidth.
    **Range**
    N/A
  data.attack_info.trend.[N].deny
    integer    **Definition**
    Number of blocked objects.
    **Range**
    N/A
  data.attack_info.trend.[N].in_bps
    number    **Definition**
    Inbound bps.
    **Range**
    N/A
  data.attack_info.trend.[N].out_bps
    number    **Definition**
    Outbound bps.
    **Range**
    N/A
  data.attack_info.trend.[N].permit
    integer    **Definition**
    Allowed quantity.
    **Range**
    N/A
  data.attack_info.type.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.attack_info.type.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.attack_info.type.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.category
    string    **Definition**
    Report type.
    **Range**
    N/A
  data.internet_firewall.eip.protected.changed
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.internet_firewall.eip.protected.total
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.internet_firewall.eip.protected.value
    integer    **Definition**
    Quantity.
    **Range**
    N/A
  data.internet_firewall.eip.total
    integer    **Definition**
    Number of EIPs.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_host.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_host.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_host.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_port.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_port.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.internet_firewall.in2out.dst_port.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.internet_firewall.in2out.src_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.internet_firewall.in2out.src_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.internet_firewall.in2out.src_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.internet_firewall.out2in.dst_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.internet_firewall.out2in.dst_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.internet_firewall.out2in.dst_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.internet_firewall.out2in.dst_port.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.internet_firewall.out2in.dst_port.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.internet_firewall.out2in.dst_port.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.internet_firewall.out2in.src_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.internet_firewall.out2in.src_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.internet_firewall.out2in.src_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.internet_firewall.overview.access_policies.changed
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.internet_firewall.overview.access_policies.eip
    integer    **Definition**
    EIP access control policy.
    **Range**
    N/A
  data.internet_firewall.overview.access_policies.nat
    integer    **Definition**
    NAT access control policy.
    **Range**
    N/A
  data.internet_firewall.overview.access_policies.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
  data.internet_firewall.overview.assets.changed
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.internet_firewall.overview.assets.total
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.internet_firewall.overview.assets.value
    integer    **Definition**
    Quantity.
    **Range**
    N/A
  data.internet_firewall.overview.attack_event.changed
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.internet_firewall.overview.attack_event.deny
    integer    **Definition**
    Number of blocked objects.
    **Range**
    N/A
  data.internet_firewall.overview.attack_event.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
  data.internet_firewall.overview.traffic_peak.agg_time
    integer    **Definition**
    Aggregation time.
    **Range**
    N/A
  data.internet_firewall.overview.traffic_peak.bps
    number    **Definition**
    Bandwidth.
    **Range**
    N/A
  data.internet_firewall.overview.traffic_peak.deny
    integer    **Definition**
    Number of blocked objects.
    **Range**
    N/A
  data.internet_firewall.overview.traffic_peak.in_bps
    number    **Definition**
    Inbound bps.
    **Range**
    N/A
  data.internet_firewall.overview.traffic_peak.out_bps
    number    **Definition**
    Outbound bps.
    **Range**
    N/A
  data.internet_firewall.overview.traffic_peak.permit
    integer    **Definition**
    Allowed quantity.
    **Range**
    N/A
  data.internet_firewall.traffic_trend.[N].agg_time
    integer    **Definition**
    Aggregation time.
    **Range**
    N/A
  data.internet_firewall.traffic_trend.[N].bps
    number    **Definition**
    Bandwidth.
    **Range**
    N/A
  data.internet_firewall.traffic_trend.[N].deny
    integer    **Definition**
    Number of blocked objects.
    **Range**
    N/A
  data.internet_firewall.traffic_trend.[N].in_bps
    number    **Definition**
    Inbound bps.
    **Range**
    N/A
  data.internet_firewall.traffic_trend.[N].out_bps
    number    **Definition**
    Outbound bps.
    **Range**
    N/A
  data.internet_firewall.traffic_trend.[N].permit
    integer    **Definition**
    Allowed quantity.
    **Range**
    N/A
  data.send_time
    integer    **Definition**
    Sending time.
    **Range**
    N/A
  data.statistic_period.end_time
    integer    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  data.statistic_period.start_time
    integer    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  data.vpc_firewall.app.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.vpc_firewall.app.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.vpc_firewall.app.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.vpc_firewall.dst_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.vpc_firewall.dst_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.vpc_firewall.dst_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.vpc_firewall.overview.access_policies.changed
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.vpc_firewall.overview.access_policies.eip
    integer    **Definition**
    EIP access control policy.
    **Range**
    N/A
  data.vpc_firewall.overview.access_policies.nat
    integer    **Definition**
    NAT access control policy.
    **Range**
    N/A
  data.vpc_firewall.overview.access_policies.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
  data.vpc_firewall.overview.assets.changed
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.vpc_firewall.overview.assets.total
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.vpc_firewall.overview.assets.value
    integer    **Definition**
    Quantity.
    **Range**
    N/A
  data.vpc_firewall.overview.attack_event.changed
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.vpc_firewall.overview.attack_event.deny
    integer    **Definition**
    Number of blocked objects.
    **Range**
    N/A
  data.vpc_firewall.overview.attack_event.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
  data.vpc_firewall.overview.traffic_peak.agg_time
    integer    **Definition**
    Aggregation time.
    **Range**
    N/A
  data.vpc_firewall.overview.traffic_peak.bps
    number    **Definition**
    Bandwidth.
    **Range**
    N/A
  data.vpc_firewall.overview.traffic_peak.deny
    integer    **Definition**
    Number of blocked objects.
    **Range**
    N/A
  data.vpc_firewall.overview.traffic_peak.in_bps
    number    **Definition**
    Inbound bps.
    **Range**
    N/A
  data.vpc_firewall.overview.traffic_peak.out_bps
    number    **Definition**
    Outbound bps.
    **Range**
    N/A
  data.vpc_firewall.overview.traffic_peak.permit
    integer    **Definition**
    Allowed quantity.
    **Range**
    N/A
  data.vpc_firewall.src_ip.[N].key
    string    **Definition**
    Aggregation item.
    **Range**
    N/A
  data.vpc_firewall.src_ip.[N].name
    string    **Definition**
    Aggregation item name.
    **Range**
    N/A
  data.vpc_firewall.src_ip.[N].value
    integer    **Definition**
    Statistical value.
    **Range**
    N/A
  data.vpc_firewall.traffic_trend.[N].agg_time
    integer    **Definition**
    Aggregation time.
    **Range**
    N/A
  data.vpc_firewall.traffic_trend.[N].bps
    number    **Definition**
    Bandwidth.
    **Range**
    N/A
  data.vpc_firewall.traffic_trend.[N].deny
    integer    **Definition**
    Number of blocked objects.
    **Range**
    N/A
  data.vpc_firewall.traffic_trend.[N].in_bps
    number    **Definition**
    Inbound bps.
    **Range**
    N/A
  data.vpc_firewall.traffic_trend.[N].out_bps
    number    **Definition**
    Outbound bps.
    **Range**
    N/A
  data.vpc_firewall.traffic_trend.[N].permit
    integer    **Definition**
    Allowed quantity.
    **Range**
    N/A
  data.vpc_firewall.vpc.protected.changed
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.vpc_firewall.vpc.protected.total
    integer    **Definition**
    Number of changes.
    **Range**
    N/A
  data.vpc_firewall.vpc.protected.value
    integer    **Definition**
    Quantity.
    **Range**
    N/A
  data.vpc_firewall.vpc.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "attack_info": {
      "dst_ip": [
        {
          "key": "120.52.95.246",
          "value": 47
        }
      ],
      "ips_mode": 1,
      "level": [
        {
          "key": "CRITICAL",
          "value": 119
        }
      ],
      "rule": [
        {
          "key": "Realtek Jungle SDK Command Injection Vulnerability (CVE-2021-35394)",
          "value": 30
        }
      ],
      "src_ip": [
        {
          "key": "120.46.56.58",
          "value": 66
        }
      ],
      "trend": [
        {
          "agg_time": 1748966700000,
          "deny": 2,
          "permit": 1
        }
      ],
      "type": [
        {
          "key": "Vulnerability Exploit Attack",
          "value": 30
        }
      ]
    },
    "category": "custom",
    "internet_firewall": {
      "eip": {
        "protected": {
          "value": 3
        },
        "total": 5
      },
      "in2out": {
        "dst_host": [
          {
            "key": "repo.huaweicloud.com",
            "value": 58511700
          }
        ],
        "dst_port": [
          {
            "key": "22",
            "value": 12062960684
          }
        ],
        "src_ip": [
          {
            "key": "172.18.0.90",
            "value": 12062961860
          }
        ]
      },
      "out2in": {
        "dst_ip": [
          {
            "key": "120.46.56.58",
            "value": 41828474
          }
        ],
        "dst_port": [
          {
            "key": "23",
            "value": 925712
          }
        ],
        "src_ip": [
          {
            "key": "114.116.217.114",
            "value": 4008768
          }
        ]
      },
      "overview": {
        "access_policies": {
          "eip": 18,
          "nat": 105,
          "total": 123
        },
        "assets": {
          "total": 5
        },
        "attack_event": {
          "deny": 30,
          "total": 119
        },
        "traffic_peak": {
          "in_bps": 2381284,
          "out_bps": 3977
        }
      },
      "traffic_trend": [
        {
          "agg_time": 1748966400000,
          "bps": 0,
          "in_bps": 3238,
          "out_bps": 808
        }
      ]
    },
    "send_time": 1749698298872,
    "statistic_period": {
      "end_time": 1749657599999,
      "start_time": 1748966400000
    },
    "vpc_firewall": {
      "app": [
        {
          "key": "SSH",
          "value": 33901440538
        },
        {
          "key": "PING",
          "value": 784
        }
      ],
      "dst_ip": [
        {
          "key": "172.17.0.192",
          "value": 33900674752
        },
        {
          "key": "172.18.0.90",
          "value": 766570
        }
      ],
      "overview": {
        "access_policies": {
          "total": 10
        },
        "assets": {
          "total": 17
        },
        "attack_event": {
          "deny": 0,
          "total": 0
        },
        "traffic_peak": {
          "bps": 711475757
        }
      },
      "src_ip": [
        {
          "key": "172.18.0.90",
          "value": 33900674752
        },
        {
          "key": "172.17.0.192",
          "value": 766570
        }
      ],
      "traffic_trend": [
        {
          "agg_time": 1748966400000,
          "bps": 0,
          "in_bps": 0,
          "out_bps": 0
        }
      ],
      "vpc": {
        "protected": {
          "value": 2
        },
        "total": 17
      }
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
