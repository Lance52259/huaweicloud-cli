# ShowFirewallReport

查询安全报告

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/report/{{report_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_id
    required    string    path    **参数解释**：
    安全报告ID，可以通过调用[查询安全报告发送历史接口]获得，通过返回值中的data.records.report_id获得
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --report_profile_id
    required    string    query    **参数解释**：
    安全报告模板ID
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CFW ShowFirewallReport --cli-profile=profileName --project_id=value --report_id=value --fw_instance_id=value --report_profile_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.attack_info.dst_ip.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.attack_info.dst_ip.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.attack_info.dst_ip.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.attack_info.ips_mode
    integer    **参数解释**：
    入侵防御状态
    **取值范围**：
    不涉及
  data.attack_info.level.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.attack_info.level.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.attack_info.level.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.attack_info.rule.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.attack_info.rule.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.attack_info.rule.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.attack_info.src_ip.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.attack_info.src_ip.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.attack_info.src_ip.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.attack_info.trend.[N].agg_time
    integer    **参数解释**：
    聚合时间
    **取值范围**：
    不涉及
  data.attack_info.trend.[N].bps
    number    **参数解释**：
    带宽
    **取值范围**：
    不涉及
  data.attack_info.trend.[N].deny
    integer    **参数解释**：
    阻断数量
    **取值范围**：
    不涉及
  data.attack_info.trend.[N].in_bps
    number    **参数解释**：
    入方向bps
    **取值范围**：
    不涉及
  data.attack_info.trend.[N].out_bps
    number    **参数解释**：
    出方向bps
    **取值范围**：
    不涉及
  data.attack_info.trend.[N].permit
    integer    **参数解释**：
    允许数量
    **取值范围**：
    不涉及
  data.attack_info.type.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.attack_info.type.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.attack_info.type.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.category
    string    **参数解释**：
    报告类型
    **取值范围**：
    不涉及
  data.internet_firewall.eip.protected.changed
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.internet_firewall.eip.protected.total
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.internet_firewall.eip.protected.value
    integer    **参数解释**：
    数量
    **取值范围**：
    不涉及
  data.internet_firewall.eip.total
    integer    **参数解释**：
    EIP数量
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_host.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_host.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_host.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_ip.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_ip.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_ip.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_port.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_port.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.dst_port.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.src_ip.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.src_ip.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.internet_firewall.in2out.src_ip.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.dst_ip.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.dst_ip.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.dst_ip.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.dst_port.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.dst_port.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.dst_port.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.src_ip.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.src_ip.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.internet_firewall.out2in.src_ip.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.internet_firewall.overview.access_policies.changed
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.internet_firewall.overview.access_policies.eip
    integer    **参数解释**：
    EIP访问控制策略
    **取值范围**：
    不涉及
  data.internet_firewall.overview.access_policies.nat
    integer    **参数解释**：
    NAT访问控制策略
    **取值范围**：
    不涉及
  data.internet_firewall.overview.access_policies.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
  data.internet_firewall.overview.assets.changed
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.internet_firewall.overview.assets.total
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.internet_firewall.overview.assets.value
    integer    **参数解释**：
    数量
    **取值范围**：
    不涉及
  data.internet_firewall.overview.attack_event.changed
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.internet_firewall.overview.attack_event.deny
    integer    **参数解释**：
    阻断数量
    **取值范围**：
    不涉及
  data.internet_firewall.overview.attack_event.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
  data.internet_firewall.overview.traffic_peak.agg_time
    integer    **参数解释**：
    聚合时间
    **取值范围**：
    不涉及
  data.internet_firewall.overview.traffic_peak.bps
    number    **参数解释**：
    带宽
    **取值范围**：
    不涉及
  data.internet_firewall.overview.traffic_peak.deny
    integer    **参数解释**：
    阻断数量
    **取值范围**：
    不涉及
  data.internet_firewall.overview.traffic_peak.in_bps
    number    **参数解释**：
    入方向bps
    **取值范围**：
    不涉及
  data.internet_firewall.overview.traffic_peak.out_bps
    number    **参数解释**：
    出方向bps
    **取值范围**：
    不涉及
  data.internet_firewall.overview.traffic_peak.permit
    integer    **参数解释**：
    允许数量
    **取值范围**：
    不涉及
  data.internet_firewall.traffic_trend.[N].agg_time
    integer    **参数解释**：
    聚合时间
    **取值范围**：
    不涉及
  data.internet_firewall.traffic_trend.[N].bps
    number    **参数解释**：
    带宽
    **取值范围**：
    不涉及
  data.internet_firewall.traffic_trend.[N].deny
    integer    **参数解释**：
    阻断数量
    **取值范围**：
    不涉及
  data.internet_firewall.traffic_trend.[N].in_bps
    number    **参数解释**：
    入方向bps
    **取值范围**：
    不涉及
  data.internet_firewall.traffic_trend.[N].out_bps
    number    **参数解释**：
    出方向bps
    **取值范围**：
    不涉及
  data.internet_firewall.traffic_trend.[N].permit
    integer    **参数解释**：
    允许数量
    **取值范围**：
    不涉及
  data.send_time
    integer    **参数解释**：
    发送时间
    **取值范围**：
    不涉及
  data.statistic_period.end_time
    integer    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  data.statistic_period.start_time
    integer    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  data.vpc_firewall.app.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.vpc_firewall.app.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.vpc_firewall.app.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.vpc_firewall.dst_ip.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.vpc_firewall.dst_ip.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.vpc_firewall.dst_ip.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.access_policies.changed
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.access_policies.eip
    integer    **参数解释**：
    EIP访问控制策略
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.access_policies.nat
    integer    **参数解释**：
    NAT访问控制策略
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.access_policies.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.assets.changed
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.assets.total
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.assets.value
    integer    **参数解释**：
    数量
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.attack_event.changed
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.attack_event.deny
    integer    **参数解释**：
    阻断数量
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.attack_event.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.traffic_peak.agg_time
    integer    **参数解释**：
    聚合时间
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.traffic_peak.bps
    number    **参数解释**：
    带宽
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.traffic_peak.deny
    integer    **参数解释**：
    阻断数量
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.traffic_peak.in_bps
    number    **参数解释**：
    入方向bps
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.traffic_peak.out_bps
    number    **参数解释**：
    出方向bps
    **取值范围**：
    不涉及
  data.vpc_firewall.overview.traffic_peak.permit
    integer    **参数解释**：
    允许数量
    **取值范围**：
    不涉及
  data.vpc_firewall.src_ip.[N].key
    string    **参数解释**：
    聚合项
    **取值范围**：
    不涉及
  data.vpc_firewall.src_ip.[N].name
    string    **参数解释**：
    聚合项名称
    **取值范围**：
    不涉及
  data.vpc_firewall.src_ip.[N].value
    integer    **参数解释**：
    统计值
    **取值范围**：
    不涉及
  data.vpc_firewall.traffic_trend.[N].agg_time
    integer    **参数解释**：
    聚合时间
    **取值范围**：
    不涉及
  data.vpc_firewall.traffic_trend.[N].bps
    number    **参数解释**：
    带宽
    **取值范围**：
    不涉及
  data.vpc_firewall.traffic_trend.[N].deny
    integer    **参数解释**：
    阻断数量
    **取值范围**：
    不涉及
  data.vpc_firewall.traffic_trend.[N].in_bps
    number    **参数解释**：
    入方向bps
    **取值范围**：
    不涉及
  data.vpc_firewall.traffic_trend.[N].out_bps
    number    **参数解释**：
    出方向bps
    **取值范围**：
    不涉及
  data.vpc_firewall.traffic_trend.[N].permit
    integer    **参数解释**：
    允许数量
    **取值范围**：
    不涉及
  data.vpc_firewall.vpc.protected.changed
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.vpc_firewall.vpc.protected.total
    integer    **参数解释**：
    变化数量
    **取值范围**：
    不涉及
  data.vpc_firewall.vpc.protected.value
    integer    **参数解释**：
    数量
    **取值范围**：
    不涉及
  data.vpc_firewall.vpc.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
