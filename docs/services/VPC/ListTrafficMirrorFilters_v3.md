# ListTrafficMirrorFilters

查询流量镜像筛选条件列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/traffic-mirror-filters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --created_at
    optional    string    query    使用创建时间戳排序
  --description
    optional    string    query    使用description过滤查询
  --id
    optional    string    query    使用ID过滤查询或排序
  --limit
    optional    integer    query    功能说明：每页返回的个数
    取值范围：0-2000
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    string    query    使用name过滤或排序
  --updated_at
    optional    string    query    使用更新时间戳排序
```

## 请求示例

1. 执行 `hcloud VPC ListTrafficMirrorFilters/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListTrafficMirrorFilters/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "created_at": "value",
    "description": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "updated_at": "value"
  }
}
```

```bash
hcloud VPC ListTrafficMirrorFilters/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  traffic_mirror_filters.[N].id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_filters.[N].project_id
    string    功能说明：项目ID
  traffic_mirror_filters.[N].description
    string    功能说明：流量镜像筛选条件的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_filters.[N].name
    string    功能说明：流量镜像筛选条件的名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  traffic_mirror_filters.[N].ingress_rules.[N].id
    string    功能说明：流量镜像筛选规则ID
  traffic_mirror_filters.[N].ingress_rules.[N].project_id
    string    功能说明：项目ID
  traffic_mirror_filters.[N].ingress_rules.[N].description
    string    功能说明：流量镜像筛选规则的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_filters.[N].ingress_rules.[N].traffic_mirror_filter_id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_filters.[N].ingress_rules.[N].direction
    string    功能说明：流量方向
    取值范围：
        ingress：入方向
        egress：出方向
  traffic_mirror_filters.[N].ingress_rules.[N].source_cidr_block
    string    功能说明：镜像流量的源网段
  traffic_mirror_filters.[N].ingress_rules.[N].destination_cidr_block
    string    功能说明：镜像流量的目的网段
  traffic_mirror_filters.[N].ingress_rules.[N].source_port_range
    string    功能说明：流量源端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filters.[N].ingress_rules.[N].destination_port_range
    string    功能说明：流量目的端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filters.[N].ingress_rules.[N].ethertype
    string    功能说明：镜像流量的地址协议版本
    取值范围：IPv4，IPv6
  traffic_mirror_filters.[N].ingress_rules.[N].protocol
    string    功能说明：镜像流量的协议类型
    取值范围：TCP、UDP、ICMP、ICMPV6、ALL
  traffic_mirror_filters.[N].ingress_rules.[N].action
    string    功能说明：镜像策略
    取值范围：accept（采集）、reject（不采集）
  traffic_mirror_filters.[N].ingress_rules.[N].priority
    integer    功能说明：镜像规则优先级
    取值范围：1~65535，数字越小，优先级越高
  traffic_mirror_filters.[N].ingress_rules.[N].created_at
    string    创建时间戳
  traffic_mirror_filters.[N].ingress_rules.[N].updated_at
    string    更新时间戳
  traffic_mirror_filters.[N].egress_rules.[N].id
    string    功能说明：流量镜像筛选规则ID
  traffic_mirror_filters.[N].egress_rules.[N].project_id
    string    功能说明：项目ID
  traffic_mirror_filters.[N].egress_rules.[N].description
    string    功能说明：流量镜像筛选规则的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_filters.[N].egress_rules.[N].traffic_mirror_filter_id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_filters.[N].egress_rules.[N].direction
    string    功能说明：流量方向
    取值范围：
        ingress：入方向
        egress：出方向
  traffic_mirror_filters.[N].egress_rules.[N].source_cidr_block
    string    功能说明：镜像流量的源网段
  traffic_mirror_filters.[N].egress_rules.[N].destination_cidr_block
    string    功能说明：镜像流量的目的网段
  traffic_mirror_filters.[N].egress_rules.[N].source_port_range
    string    功能说明：流量源端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filters.[N].egress_rules.[N].destination_port_range
    string    功能说明：流量目的端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filters.[N].egress_rules.[N].ethertype
    string    功能说明：镜像流量的地址协议版本
    取值范围：IPv4，IPv6
  traffic_mirror_filters.[N].egress_rules.[N].protocol
    string    功能说明：镜像流量的协议类型
    取值范围：TCP、UDP、ICMP、ICMPV6、ALL
  traffic_mirror_filters.[N].egress_rules.[N].action
    string    功能说明：镜像策略
    取值范围：accept（采集）、reject（不采集）
  traffic_mirror_filters.[N].egress_rules.[N].priority
    integer    功能说明：镜像规则优先级
    取值范围：1~65535，数字越小，优先级越高
  traffic_mirror_filters.[N].egress_rules.[N].created_at
    string    创建时间戳
  traffic_mirror_filters.[N].egress_rules.[N].updated_at
    string    更新时间戳
  traffic_mirror_filters.[N].created_at
    string    创建时间戳
  traffic_mirror_filters.[N].updated_at
    string    更新时间戳
  traffic_mirror_filters.[N].type
    string    参数解释：
    流量镜像筛选条件的镜像源类型。
    取值范围：
    eni：弹性网卡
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
    "previous_marker": "180edd76-ab7e-4039-acc2-239ff89243e8"
  },
  "request_id": "05e4a009-74aa-47cb-8055-c3da26a51737",
  "traffic_mirror_filters": [
    {
      "created_at": "2022-08-29T06:22:01Z",
      "description": "new_filter",
      "egress_rules": [],
      "id": "59d2b2e7-0d35-41f7-a12e-f7699366cd21",
      "ingress_rules": [],
      "name": "test1",
      "project_id": "49a42f378df747bf8b8f6a70e25b63fb",
      "updated_at": "2022-08-29T06:22:01Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
