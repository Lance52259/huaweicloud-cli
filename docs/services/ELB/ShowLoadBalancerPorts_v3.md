# ShowLoadBalancerPorts

查询负载均衡内部转发用的IP。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/local-ports`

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
  --ip_address
    optional    array<string>    query    **参数解释**：负载均衡器占用的私有IPv4地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    支持多值查询，查询条件格式：*ip_address=xxx&ip_address=xxx*。
  --ipv6_address
    optional    array<string>    query    **参数解释**：负载均衡器占用的IPv6地址。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    支持多值查询，查询条件格式：*ipv6_address=xxx&ipv6_address=xxx*。
  --port_id
    optional    array<string>    query    **参数解释**：负载均衡器占用的端口ID。
    
    支持多值查询，查询条件格式：*port_id=xxx&port_id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --type
    optional    array<string>    query    **参数解释**：子网端口类型。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    支持多值查询，查询条件格式：*type=xxx&type=xxx*。
  --virsubnet_id
    optional    array<string>    query    **参数解释**：子网端口所在下联面子网网络ID。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    支持多值查询，查询条件格式：*virsubnet_id=xxx&virsubnet_id=xxx*。
```

## 请求示例

1. 执行 `hcloud ELB ShowLoadBalancerPorts/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ShowLoadBalancerPorts/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  },
  "query": {
    "ip_address": [
      "value1"
    ],
    "ipv6_address": [
      "value1"
    ],
    "port_id": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ShowLoadBalancerPorts/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ports.[N].port_id
    string    **参数解释**：负载均衡器占用的端口ID。
    
    **取值范围**：不涉及
  ports.[N].ip_address
    string    **参数解释**：负载均衡器占用的私有IPv4地址。
    
    **取值范围**：不涉及
  ports.[N].ipv6_address
    string    **参数解释**：负载均衡器占用的IPv6地址。
    
    **取值范围**：不涉及
  ports.[N].type
    string    **参数解释**：子网端口类型。
    
    **取值范围**：
    - l4_hc：四层dnat转发时健康检查使用的地址。
    - l4 四层fullnat 转发时健康检查及业务转发使用的地址。
    - l7 七层健康检查及业务转发使用的地址。
  ports.[N].virsubnet_id
    string    **参数解释**：子网端口所在下联面子网网络ID。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ports": [
    {
      "ip_address": "192.168.1.2",
      "ipv6_address": "2420:2023:410:151:49c:7163:342a:3e3",
      "port_id": "b796e55e-988a-429e-a132-9245beb046e5",
      "type": "l4_hc",
      "virsubnet_id": "4507af92-719f-4878-9394-6a6a6ba1dcbb"
    }
  ],
  "request_id": "6c63d0ac-7beb-451d-a3e0-a066beaea316"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
