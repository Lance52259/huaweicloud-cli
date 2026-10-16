# ShowTrafficMirrorFilterRule

查询流量镜像筛选规则详情

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/traffic-mirror-filter-rules/{{traffic_mirror_filter_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --traffic_mirror_filter_rule_id
    required    string    path    流量镜像筛选规则ID
```

## 请求示例

```bash
hcloud VPC ShowTrafficMirrorFilterRule/v3 --cli-profile=profileName --project_id=value --traffic_mirror_filter_rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  traffic_mirror_filter_rule.id
    string    功能说明：流量镜像筛选规则ID
  traffic_mirror_filter_rule.project_id
    string    功能说明：项目ID
  traffic_mirror_filter_rule.description
    string    功能说明：流量镜像筛选规则的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_filter_rule.traffic_mirror_filter_id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_filter_rule.direction
    string    功能说明：流量方向
    取值范围：
        ingress：入方向
        egress：出方向
  traffic_mirror_filter_rule.source_cidr_block
    string    功能说明：镜像流量的源网段
  traffic_mirror_filter_rule.destination_cidr_block
    string    功能说明：镜像流量的目的网段
  traffic_mirror_filter_rule.source_port_range
    string    功能说明：流量源端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filter_rule.destination_port_range
    string    功能说明：流量目的端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filter_rule.ethertype
    string    功能说明：镜像流量的地址协议版本
    取值范围：IPv4，IPv6
  traffic_mirror_filter_rule.protocol
    string    功能说明：镜像流量的协议类型
    取值范围：TCP、UDP、ICMP、ICMPV6、ALL
  traffic_mirror_filter_rule.action
    string    功能说明：镜像策略
    取值范围：accept（采集）、reject（不采集）
  traffic_mirror_filter_rule.priority
    integer    功能说明：镜像规则优先级
    取值范围：1~65535，数字越小，优先级越高
  traffic_mirror_filter_rule.created_at
    string    创建时间戳
  traffic_mirror_filter_rule.updated_at
    string    更新时间戳
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "ca9682cf-0680-469f-bb04-5b0f17b075d0",
  "traffic_mirror_filter_rule": {
    "action": "accept",
    "created_at": "2023-02-23T16:08:45Z",
    "description": "123",
    "destination_cidr_block": "9.9.9.9/32",
    "destination_port_range": "10-65535",
    "direction": "ingress",
    "ethertype": "IPv4",
    "id": "2230d5a2-1868-4264-b917-0e06fa132898",
    "priority": 20,
    "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
    "protocol": "TCP",
    "source_cidr_block": "8.8.8.8/32",
    "traffic_mirror_filter_id": "417d7317-6c17-4428-a0f3-997d3e2293a0",
    "updated_at": "2023-02-23T16:17:12Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
