# ShowLoadBalancerTopology

查询负载均衡拓扑，将负载均衡器及其包含的监听器、后端服务器组以拓扑的形式展示。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/topology`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --loadbalancer_id
    required    string    path    **参数解释**：负载均衡器ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener_id
    optional    string    query    **参数解释**：监听器的ID。
    
    支持多值查询，查询条件格式：*listener_id=xxx&listener_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener_name
    optional    string    query    **参数解释**：监听器的名称。
    
    支持多值查询，查询条件格式：*listener_name=xxx&listener_name=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener_protocol
    optional    string    query    **参数解释**：监听器的协议。
    
    支持多值查询，查询条件格式：*listener_protocol=xxx&listener_protocol=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --listener_protocol_port
    optional    integer    query    **参数解释**：监听器的监听端口。
    
    支持多值查询，查询条件格式：*listener_protocol_port=xxx&listener_protocol_port=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool_id
    optional    string    query    **参数解释**：后端服务器组的ID。
    
    支持多值查询，查询条件格式：*pool_id=xxx&pool_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --pool_name
    optional    string    query    **参数解释**：后端服务器组的名称。
    
    支持多值查询，查询条件格式：*pool_name=xxx&pool_name=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ShowLoadBalancerTopology/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ShowLoadBalancerTopology/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  },
  "query": {
    "listener_id": "value",
    "listener_name": "value",
    "listener_protocol": "value",
    "listener_protocol_port": 1,
    "pool_id": "value",
    "pool_name": "value"
  }
}
```

```bash
hcloud ELB ShowLoadBalancerTopology/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topology.nodes.loadbalancers.[N].id
    string    **参数解释**：负载均衡器id。
    
    **取值范围**：不涉及
  topology.nodes.loadbalancers.[N].name
    string    **参数解释**：负载均衡器名称。
    
    **取值范围**：不涉及
  topology.nodes.loadbalancers.[N].guaranteed
    boolean    **参数解释**：是否独享型LB。
    
    **取值范围**：
    - false：共享型。
    - true：独享型。
  topology.nodes.loadbalancers.[N].l4_flavor_id
    string    **参数解释**：网络型规格ID。
    
    **取值范围**：不涉及
  topology.nodes.loadbalancers.[N].l7_flavor_id
    string    **参数解释**：应用型规格ID。
    
    **取值范围**：不涉及
  topology.nodes.loadbalancers.[N].vip_address
    string    **参数解释**：ipv4地址。
    
    **取值范围**：不涉及
  topology.nodes.loadbalancers.[N].ipv6_vip_address
    string    **参数解释**：ipv6地址。
    
    **取值范围**：不涉及
  topology.nodes.loadbalancers.[N].availability_zone_list.[N]
    array<string>    **参数解释**：负载均衡器所在的可用区列表。
    
    **取值范围**：不涉及
  topology.nodes.eips.[N].id
    string    **参数解释**：不涉及EIP id。
    
    **取值范围**：不涉及
  topology.nodes.eips.[N].ip_address
    string    **参数解释**：EIP地址。
    
    **取值范围**：不涉及
  topology.nodes.eips.[N].ip_version
    integer    **参数解释**：EIP 地址类型。
    
    **取值范围**：不涉及
    - 4：ipv4。
    - 6：ipv6
  topology.nodes.listeners.[N].id
    string    **参数解释**：监听器id。
    
    **取值范围**：不涉及
  topology.nodes.listeners.[N].name
    string    **参数解释**：监听器名称。
    
    **取值范围**：不涉及
  topology.nodes.listeners.[N].protocol
    string    **参数解释**：监听器协议。
    
    **取值范围**：不涉及
  topology.nodes.listeners.[N].protocol_port
    integer    **参数解释**：监听器监听端口。
    
    **取值范围**：不涉及
  topology.nodes.listeners.[N].port_ranges.[N].start_port
    integer    **参数解释**：起始端口。
    
    **约束限制**：不涉及
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  topology.nodes.listeners.[N].port_ranges.[N].end_port
    integer    **参数解释**：结束端口。
    
    **约束限制**：大于等于起始端口。
    
    **取值范围**：1-65535
    
    **默认取值**：不涉及
  topology.nodes.pools.[N].id
    string    **取值范围**：后端服务器组id。
    
    **取值范围**：不涉及
  topology.nodes.pools.[N].name
    string    **取值范围**：后端服务器组名称。
    
    **取值范围**：不涉及
  topology.nodes.pools.[N].protocol
    string    **取值范围**：后端服务器组协议。
    
    **取值范围**：不涉及
  topology.nodes.pools.[N].type
    string    **取值范围**：后端服务器组类型。
    
    **取值范围**：不涉及
  topology.nodes.pools.[N].lb_algorithm
    string    **取值范围**：后端服务器组负载均衡算法。
    
    **取值范围**：不涉及
  topology.edges.[N].source
    string    **参数解释**：边起点id。
    
    **取值范围**：不涉及
  topology.edges.[N].target
    string    **参数解释**：边终点id。
    
    **取值范围**：不涉及
  topology.edges.[N].source_type
    string    **参数解释**：边起点类型。
    
    **取值范围**：不涉及
  topology.edges.[N].target_type
    string    **参数解释**：边终点类型。
    
    **取值范围**：不涉及
  topology.edges.[N].label
    string    **参数解释**：边label信息。
    
    **取值范围**：不涉及
  topology.edges.[N].label_id
    string    **参数解释**：label id。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].id
    string    **参数解释**：转发策略id。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].name
    string    **参数解释**：转发策略名称。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].priority
    integer    **参数解释**：转发策略优先级。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].action
    string    **参数解释**：转发策略action。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].admin_state_up
    boolean    **参数解释**：转发策略是否启用。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].rules.[N].admin_state_up
    boolean    **参数解释**：转发规则的管理状态。
    
    **取值范围**：固定为true。
    
    不支持该字段，请勿使用。
  topology.labels.l7policies.[N].rules.[N].compare_type
    string    **参数解释**：转发规则的匹配方式。
    
    **取值范围**：type为HOST_NAME时可以为EQUAL_TO。type为PATH时可以为REGEX，STARTS_WITH，EQUAL_TO。
  topology.labels.l7policies.[N].rules.[N].key
    string    **参数解释**：匹配内容的键值。
    
    **取值范围**：不涉及
    
    [不支持该字段，请勿使用。](tag:hcso_dt)
  topology.labels.l7policies.[N].rules.[N].project_id
    string    **参数解释**：转发规则所在的项目ID。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].rules.[N].type
    string    **参数解释**：转发规则类别。
    
    **取值范围**：
    - HOST_NAME：匹配域名。
    - PATH：匹配请求路径。
    - METHOD：匹配请求方法。
    - HEADER：匹配请求头。
    - QUERY_STRING：匹配请求查询参数。
    - SOURCE_IP：匹配请求源IP地址。
    - COOKIE: 匹配cookie信息。
  topology.labels.l7policies.[N].rules.[N].value
    string    **参数解释**：匹配内容的值。
    
    **取值范围**：
    - 当type为HOST_NAME时，字符串只能包含英文字母、数字、-.*，必须以字母、数字或*开头。若域名中包含*，则*只能出现在开头且必须以*.开始。当*开头时表示通配0~任一个字符。
    - 当type为PATH时，当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以/开头。
    - 当type为METHOD、SOURCE_IP、HEADER、QUERY_STRING时，该字段无意义，使用conditions来指定key，value。
  topology.labels.l7policies.[N].rules.[N].provisioning_status
    string    **参数解释**：provisioning状态。该字段无效，默认为ACTIVE。
    
    **取值范围**：
    - ACTIVE：已生效。
    - PENDING_CREATE：创建中。
    - ERROR：当前配置有误。
  topology.labels.l7policies.[N].rules.[N].invert
    boolean    **参数解释**：是否反向匹配。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].rules.[N].id
    string    **参数解释**：规则ID。
    
    **取值范围**：不涉及
  topology.labels.l7policies.[N].rules.[N].conditions.[N].key
    string    **参数解释**：匹配项的名称。
    
    **约束限制**：同一个rule内的conditions列表中所有key必须相同。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME、PATH、METHOD、SOURCE_IP时，该字段固定为空字符串。
    - 当转发规则类别type为HEADER时，key表示请求头参数的名称，value表示请求头参数的值。key的长度限制1-40字符，只允许包含字母、数字和-_。
    - 当转发规则类别type为QUERY_STRING时，key表示查询参数的名称，value表示查询参数的值。key的长度限制为1-128字符，不支持空格，中括号，大括号，尖括号，反斜杠，双引号，'#'，'&'，'|'，‘%’，‘~’，字母区分大小写。
    
    **默认取值**：不涉及
  topology.labels.l7policies.[N].rules.[N].conditions.[N].value
    string    **参数解释**：匹配项的值。
    
    **约束限制**：同一个rule内的conditions列表中所有value不允许重复。
    
    **取值范围**：
    - 当转发规则类别type为HOST_NAME时，key固定为空字符串，value表示域名的值。value长度1-128字符，字符串只能包含英文字母、数字、-.\*，必须以字母、数字或\*开头，\*只能出现在开头且必须以\*.开始。
    - 当转发规则类别type为PATH时，key固定为空字符串，value表示请求路径的值。value长度1-128字符。当转发规则的compare_type为STARTS_WITH、EQUAL_TO时，字符串只能包含英文字母、数字、_~';@^-%#&$.*+?,=!:|\\/()\[\]{}，且必须以"/"开头。
    - 当转发规则类别type为HEADER时，key表示请求头参数的名称，value表示请求头参数的值。value长度限制1-128字符，不支持空格，双引号，支持以下通配符：*（匹配0个或更多字符）和？（正好匹配1个字符）。
    - 当转发规则类别type为QUERY_STRING时，key表示查询参数的名称，value表示查询参数的值。value长度限制为1-128字符，不支持空格，中括号，大括号，尖括号，反斜杠，双引号，'#'，'&'，'|'，‘%’，‘~’，字母区分大小写，支持通配符：*（匹配0个或更多字符）和？（正好匹配1个字符）
    - 当转发规则类别type为METHOD时，key固定为空字符串，value表示请求方式。value取值范围为：GET, PUT,POST,DELETE, PATCH, HEAD, OPTIONS。
    
    - 当转发规则类别type为SOURCE_IP时，key固定为空字符串，value表示请求源地址。value为CIDR格式，支持ipv4，ipv6。例如192.168.0.2/32，2049::49/64。
    
    **默认取值**：不涉及
  topology.labels.l7policies.[N].rules.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  topology.labels.l7policies.[N].rules.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
    
    [注意：独享型实例的历史数据以及共享型实例下的资源，不返回该字段。
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "b4609d13f7cfc5ad54c1fc101d7208d2",
  "topology": {
    "edges": [
      {
        "label": null,
        "label_id": null,
        "source": "24000000-0000-0000-0000-100000000001",
        "source_type": "eips",
        "target": "10000000-0000-0000-0000-000000000001",
        "target_type": "loadbalancers"
      },
      {
        "label": null,
        "label_id": null,
        "source": "24000000-0000-0000-0000-100000000001",
        "source_type": "eips",
        "target": "10000000-0000-0000-0000-000000000001",
        "target_type": "loadbalancers"
      },
      {
        "label": null,
        "label_id": null,
        "source": "24000000-0000-0000-0000-100000000001",
        "source_type": "loadbalancers",
        "target": "20000000-0000-0000-0000-000000000001",
        "target_type": "listeners"
      },
      {
        "label": "default_pool",
        "label_id": null,
        "source": "20000000-0000-0000-0000-000000000001",
        "source_type": "listeners",
        "target": "40000000-0000-0000-0000-000000000001",
        "target_type": "pools"
      }
    ],
    "labels": {
      "l7policies": [
        {
          "action": "REDIRECT_TO_POOL",
          "admin_state_up": true,
          "id": "50000000-0000-0000-0000-000000000001",
          "name": "test-l7policy",
          "priority": 1,
          "rules": [
            {
              "compare_type": "EQUAL_TO",
              "conditions": [
                {
                  "key": "",
                  "value": "*.com"
                }
              ],
              "id": "60000000-0000-0000-0000-000000000001",
              "type": "HOST_NAME",
              "value": "www.test.com"
            }
          ]
        }
      ]
    },
    "nodes": {
      "eips": [
        {
          "id": "24000000-0000-0000-0000-100000000001",
          "ip_address": "2420:2023:410:230:2188:8eb:f42b:d3b5",
          "ip_version": 6
        },
        {
          "id": "26000000-0000-0000-0000-000000000001",
          "ip_address": "10.185.106.199",
          "ip_version": 4
        }
      ],
      "listeners": [
        {
          "id": "20000000-0000-0000-0000-000000000001",
          "name": "test-listener",
          "port_ranges": null,
          "protocol": "TCP",
          "protocol_port": 8080
        }
      ],
      "loadbalancers": [
        {
          "availability_zone_list": [
            "AZ1",
            "AZ2"
          ],
          "guaranteed": true,
          "id": "10000000-0000-0000-0000-000000000001",
          "ipv6_vip_address": "2420:2023:410:230:2188:8eb:f42b:d3b5",
          "l4_flavor_id": "c5dc2b58-d5b7-40d3-8646-485aff8b70bd",
          "l7_flavor_id": "1b333094-bd31-4cb8-97e2-ea762fde3576",
          "name": "elb-topology",
          "vip_address": "172.16.8.148"
        }
      ],
      "pools": [
        {
          "id": "40000000-0000-0000-0000-000000000001",
          "lb_algorithm": "ROUND_ROBIN",
          "name": "test-pool",
          "protocol": "TCP",
          "type": "instance"
        }
      ]
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
