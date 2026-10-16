# UpdateTrafficMirrorFilter

更新流量镜像筛选条件

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/vpc/traffic-mirror-filters/{{traffic_mirror_filter_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --traffic_mirror_filter_id
    required    string    path    流量镜像筛选条件ID
  --traffic_mirror_filter.description
    optional    string    body    功能说明：流量镜像筛选条件的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --traffic_mirror_filter.name
    optional    string    body    功能说明：流量镜像筛选条件的名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 请求示例

```bash
hcloud VPC UpdateTrafficMirrorFilter/v3 --cli-profile=profileName --project_id=value --traffic_mirror_filter_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  traffic_mirror_filter.id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_filter.project_id
    string    功能说明：项目ID
  traffic_mirror_filter.description
    string    功能说明：流量镜像筛选条件的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_filter.name
    string    功能说明：流量镜像筛选条件的名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  traffic_mirror_filter.ingress_rules.[N].id
    string    功能说明：流量镜像筛选规则ID
  traffic_mirror_filter.ingress_rules.[N].project_id
    string    功能说明：项目ID
  traffic_mirror_filter.ingress_rules.[N].description
    string    功能说明：流量镜像筛选规则的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_filter.ingress_rules.[N].traffic_mirror_filter_id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_filter.ingress_rules.[N].direction
    string    功能说明：流量方向
    取值范围：
        ingress：入方向
        egress：出方向
  traffic_mirror_filter.ingress_rules.[N].source_cidr_block
    string    功能说明：镜像流量的源网段
  traffic_mirror_filter.ingress_rules.[N].destination_cidr_block
    string    功能说明：镜像流量的目的网段
  traffic_mirror_filter.ingress_rules.[N].source_port_range
    string    功能说明：流量源端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filter.ingress_rules.[N].destination_port_range
    string    功能说明：流量目的端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filter.ingress_rules.[N].ethertype
    string    功能说明：镜像流量的地址协议版本
    取值范围：IPv4，IPv6
  traffic_mirror_filter.ingress_rules.[N].protocol
    string    功能说明：镜像流量的协议类型
    取值范围：TCP、UDP、ICMP、ICMPV6、ALL
  traffic_mirror_filter.ingress_rules.[N].action
    string    功能说明：镜像策略
    取值范围：accept（采集）、reject（不采集）
  traffic_mirror_filter.ingress_rules.[N].priority
    integer    功能说明：镜像规则优先级
    取值范围：1~65535，数字越小，优先级越高
  traffic_mirror_filter.ingress_rules.[N].created_at
    string    创建时间戳
  traffic_mirror_filter.ingress_rules.[N].updated_at
    string    更新时间戳
  traffic_mirror_filter.egress_rules.[N].id
    string    功能说明：流量镜像筛选规则ID
  traffic_mirror_filter.egress_rules.[N].project_id
    string    功能说明：项目ID
  traffic_mirror_filter.egress_rules.[N].description
    string    功能说明：流量镜像筛选规则的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  traffic_mirror_filter.egress_rules.[N].traffic_mirror_filter_id
    string    功能说明：流量镜像筛选条件ID
  traffic_mirror_filter.egress_rules.[N].direction
    string    功能说明：流量方向
    取值范围：
        ingress：入方向
        egress：出方向
  traffic_mirror_filter.egress_rules.[N].source_cidr_block
    string    功能说明：镜像流量的源网段
  traffic_mirror_filter.egress_rules.[N].destination_cidr_block
    string    功能说明：镜像流量的目的网段
  traffic_mirror_filter.egress_rules.[N].source_port_range
    string    功能说明：流量源端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filter.egress_rules.[N].destination_port_range
    string    功能说明：流量目的端口范围
    取值范围：1~65535
    格式：80-200
  traffic_mirror_filter.egress_rules.[N].ethertype
    string    功能说明：镜像流量的地址协议版本
    取值范围：IPv4，IPv6
  traffic_mirror_filter.egress_rules.[N].protocol
    string    功能说明：镜像流量的协议类型
    取值范围：TCP、UDP、ICMP、ICMPV6、ALL
  traffic_mirror_filter.egress_rules.[N].action
    string    功能说明：镜像策略
    取值范围：accept（采集）、reject（不采集）
  traffic_mirror_filter.egress_rules.[N].priority
    integer    功能说明：镜像规则优先级
    取值范围：1~65535，数字越小，优先级越高
  traffic_mirror_filter.egress_rules.[N].created_at
    string    创建时间戳
  traffic_mirror_filter.egress_rules.[N].updated_at
    string    更新时间戳
  traffic_mirror_filter.created_at
    string    创建时间戳
  traffic_mirror_filter.updated_at
    string    更新时间戳
  traffic_mirror_filter.type
    string    参数解释：
    流量镜像筛选条件的镜像源类型。
    取值范围：
    eni：弹性网卡
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "f05abcd9-fa75-43a5-a795-b3d8e8b7a9e9",
  "traffic_mirror_filter": {
    "created_at": "2022-08-29T06:22:01Z",
    "description": "description",
    "egress_rules": [],
    "id": "59d2b2e7-0d35-41f7-a12e-f7699366cd21",
    "ingress_rules": [],
    "name": "test1",
    "project_id": "49a42f378df747bf8b8f6a70e25b63fb",
    "updated_at": "2022-08-29T06:22:01Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
