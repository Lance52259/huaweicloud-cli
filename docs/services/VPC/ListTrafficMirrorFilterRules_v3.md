# ListTrafficMirrorFilterRules

查询流量镜像筛选规则列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/traffic-mirror-filter-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    optional    string    query    使用规则action过滤
  --description
    optional    string    query    使用规则描述过滤
  --destination_cidr_block
    optional    string    query    使用规则目的网段过滤
  --destination_port_range
    optional    string    query    使用规则目的端口范围过滤
  --direction
    optional    string    query    使用规则方向过滤
  --id
    optional    string    query    使用规则ID过滤或排序
  --limit
    optional    integer    query    功能说明：每页返回的个数
    取值范围：0-2000
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --priority
    optional    string    query    使用规则优先级过滤
  --protocol
    optional    string    query    使用规则协议过滤
  --source_cidr_block
    optional    string    query    使用规则源网段过滤
  --source_port_range
    optional    string    query    使用规则源端口范围过滤
  --traffic_mirror_filter_id
    optional    string    query    使用筛选条件ID过滤
```

## 请求示例

1. 执行 `hcloud VPC ListTrafficMirrorFilterRules/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListTrafficMirrorFilterRules/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "description": "value",
    "destination_cidr_block": "value",
    "destination_port_range": "value",
    "direction": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "priority": "value",
    "protocol": "value",
    "source_cidr_block": "value",
    "source_port_range": "value",
    "traffic_mirror_filter_id": "value"
  }
}
```

```bash
hcloud VPC ListTrafficMirrorFilterRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "previous_marker": "3daa97b5-ad58-477d-86a5-52b65257f94b"
  },
  "request_id": "38719a68-c7c1-4fe1-bf12-4bb049349174",
  "traffic_mirror_filter_rules": [
    {
      "action": "accept",
      "created_at": "2023-02-17T08:42:44Z",
      "description": "",
      "direction": "ingress",
      "ethertype": "IPv4",
      "id": "3daa97b5-ad58-477d-86a5-52b65257f94b",
      "priority": 16,
      "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
      "protocol": "ICMPV6",
      "traffic_mirror_filter_id": "b765ba87-c0b4-4f1a-9ec3-d5b1d1ddb137",
      "updated_at": "2023-02-17T08:42:44Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
