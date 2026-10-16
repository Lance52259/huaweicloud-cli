# BatchCreateTrafficMirrorFilterRules

批量创建流量镜像筛选规则

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/traffic-mirror-filters/{{traffic_mirror_filter_id}}/traffic-mirror-filter-rules/batch-create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --traffic_mirror_filter_id
    required    string    path    流量镜像筛选条件ID
  --traffic_mirror_filter_rules.[N].action
    required    string    body    功能说明：镜像策略
    取值范围：accept（采集）、reject（不采集）
  --traffic_mirror_filter_rules.[N].direction
    required    string    body    功能说明：流量方向
    取值范围：
        ingress：入方向
        egress：出方向
  --traffic_mirror_filter_rules.[N].ethertype
    required    string    body    功能说明：镜像流量的地址协议版本
    取值范围：IPv4，IPv6
  --traffic_mirror_filter_rules.[N].priority
    required    integer    body    功能说明：镜像规则优先级
    取值范围：1~65535，数字越小，优先级越高
  --traffic_mirror_filter_rules.[N].protocol
    required    string    body    功能说明：镜像流量的协议类型
    取值范围：TCP、UDP、ICMP、ICMPV6、ALL
  --traffic_mirror_filter_rules.[N].description
    optional    string    body    功能说明：端口镜像筛选规则的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --traffic_mirror_filter_rules.[N].destination_cidr_block
    optional    string    body    功能说明：镜像流量的目的网段
  --traffic_mirror_filter_rules.[N].destination_port_range
    optional    string    body    功能说明：流量目的端口范围
    取值范围：1~65535
    格式：80-200
  --traffic_mirror_filter_rules.[N].source_cidr_block
    optional    string    body    功能说明：镜像流量的源网段
  --traffic_mirror_filter_rules.[N].source_port_range
    optional    string    body    功能说明：流量源端口范围
    取值范围：1~65535
    格式：80-200
```

## 请求示例

1. 执行 `hcloud VPC BatchCreateTrafficMirrorFilterRules/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC BatchCreateTrafficMirrorFilterRules/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "traffic_mirror_filter_rules": [
      {
        "action": "value",
        "description": "value",
        "destination_cidr_block": "value",
        "destination_port_range": "value",
        "direction": "value",
        "ethertype": "value",
        "priority": 1,
        "protocol": "value",
        "source_cidr_block": "value",
        "source_port_range": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "traffic_mirror_filter_id": "value"
  }
}
```

```bash
hcloud VPC BatchCreateTrafficMirrorFilterRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  traffic_mirror_filter_rules.[N].id
    string    功能说明：流量镜像筛选规则ID
  traffic_mirror_filter_rules.[N].project_id
    string    功能说明：项目ID
  traffic_mirror_filter_rules.[N].description
    string    功能说明：流量镜像筛选规则的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_filter_rules.[N].traffic_mirror_filter_id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_filter_rules.[N].direction
    string    功能说明：流量方向
    取值范围：
        ingress：入方向
        egress：出方向
  traffic_mirror_filter_rules.[N].source_cidr_block
    string    功能说明：镜像流量的源网段
  traffic_mirror_filter_rules.[N].destination_cidr_block
    string    功能说明：镜像流量的目的网段
  traffic_mirror_filter_rules.[N].source_port_range
    string    功能说明：流量源端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filter_rules.[N].destination_port_range
    string    功能说明：流量目的端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filter_rules.[N].ethertype
    string    功能说明：镜像流量的地址协议版本
    取值范围：IPv4，IPv6
  traffic_mirror_filter_rules.[N].protocol
    string    功能说明：镜像流量的协议类型
    取值范围：TCP、UDP、ICMP、ICMPV6、ALL
  traffic_mirror_filter_rules.[N].action
    string    功能说明：镜像策略
    取值范围：accept（采集）、reject（不采集）
  traffic_mirror_filter_rules.[N].priority
    integer    功能说明：镜像规则优先级
    取值范围：1~65535，数字越小，优先级越高
  traffic_mirror_filter_rules.[N].created_at
    string    创建时间戳
  traffic_mirror_filter_rules.[N].updated_at
    string    更新时间戳
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "8dec5453-1690-4378-a976-40ba5e6d62ff",
  "traffic_mirror_filter_rules": [
    {
      "action": "accept",
      "created_at": "2023-03-22T07:07:55Z",
      "description": "",
      "direction": "ingress",
      "ethertype": "IPv4",
      "id": "1be5f64b-49a1-427d-a49e-9619cfb0492c",
      "priority": 29,
      "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
      "protocol": "ICMP",
      "source_cidr_block": "192.168.0.0/24",
      "traffic_mirror_filter_id": "417d7317-6c17-4428-a0f3-997d3e2293a0",
      "updated_at": "2023-03-22T07:07:55Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
