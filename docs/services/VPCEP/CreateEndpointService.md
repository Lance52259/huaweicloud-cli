# CreateEndpointService

创建终端节点服务，允许其他用户创建终端节点连接您创建的终端节点服务，
使用您所提供的服务。

该接口为异步接口，调用成功会返回200状态码，说明请求已正常下发。
通常创建终端节点服务需要1~2分钟，可以通过[查询终端节点服务详情](https://support.huaweicloud.com/api-vpcep/ListServiceDetails.html)查看创建结果。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vpc-endpoint-services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --port_id
    required    string    body    标识终端节点服务后端资源的ID，
    格式为通用唯一识别码（Universally Unique Identifier，下文简称UUID）。
    取值为：
    - LB类型：负载均衡器内网IP对应的端口ID。
    详细内容请参考《弹性负载均衡API参考》中的“查询负载均衡详情”。
    - VM类型：弹性云服务器IP地址对应的网卡ID。
    详细内容请参考《弹性云服务器API参考》中的“查询云服务器网卡信息”，
    详见响应消息中的“port_id”字段。
    - VIP类型：虚拟IP所在虚拟机的网卡ID（VIP类型业务已不支持，该取值类型已废弃）
    说明：
    - 创建终端节点服务时，VPC的子网网段不能与198.19.128.0/17重叠。
    - VPC路由表中自定义路由的目的地址不能与198.19.128.0/17重叠。
  --server_type
    required    string    body    资源类型。
     - VM：云服务器，适用于作为服务器使用。
     - VIP：虚拟IP，适用于作为虚IP场景使用。（该字段已废弃，请优先使用LB类型）
     - LB：负载均衡，适用于高访问量业务和对可靠性和容灾性要求较高的业务。
  --vpc_id
    required    string    body    终端节点服务对应后端资源所在的VPC的ID。
  --approval_enabled
    optional    boolean    body    是否需要审批。
     - false：不需要审批，创建的终端节点连接直接为accepted状态。
     - true：需要审批，创建的终端节点连接为pendingAcceptance状态，
    需要终端节点服务所属用户审核后方可使用。
    默认为true，需要审批。
  --description
    optional    string    body    描述字段，支持中英文字母、数字等字符，不支持“<”或“>”字符。	
    描述字段，支持中英文字母、数字等字符，不支持“<”或“>”字符。
  --ip
    optional    string    body    接口型VLAN场景服务端IPv4地址或域名
  --ip_version
    optional    string    body    指定终端节点服务的IP版本，仅专业型终端节点服务支持此参数
    ● ipv4,  IPv4
    ● ipv6,  IPv6
  --ports.[N].client_port
    optional    integer    body    终端节点访问的端口。
    终端节点提供给用户，作为访问终端节点服务的端口，范围1-65535。
  --ports.[N].protocol
    optional    string    body    端口映射协议，支持TCP。
  --ports.[N].server_port
    optional    integer    body    终端节点服务的端口。
    终端节点服务绑定了后端资源，作为提供服务的端口，范围1-65535。
  --service_name
    optional    string    body    终端节点服务的名称，长度不大于16，允许传入大小写字母、数字、下划线、中划线。
    - 传入为空，存入值为regionName+.+serviceId
    - 传入不为空并校验通过，存入值为regionName+.+serviceName+.+serviceId
  --service_type
    optional    string    body    终端节点服务类型。
    仅支持将用户私有服务创建为interface类型的终端节点服务。
    终端节点服务类型包括“网关（gateway）型”和“接口（interface）型”：
     - gateway：由运维人员配置。用户无需创建，可直接使用。
     - interface：包括运维人员配置的云服务和用户自己创建的私有服务。
    其中，运维人员配置的云服务无需创建，
    用户可直接使用。
    您可以通过查询公共终端节点服务列表，
    查看由运维人员配置的所有用户可见且可连接的终端节点服务，
    并通过创建终端节点创建访问Gateway和Interface类型终端节点服务的终端节点。
  --snat_network_id
    optional    string    body    接口型snat的地址段，ip_version为ipv6时必选。创建服务时使用的VPC内的任意一个网络ID。当服务类型为VIP、VM、ELBV2类型时使用
  --tags.[N].key
    optional    string    body    键。
    key不能为空，长度1~128个字符（中文也可以输入128个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @。
    _sys_开头属于系统标签，租户不能输入。
    key两头不能有空格字符。
  --tags.[N].value
    optional    string    body    值。
    长度0~255个字符（中文也可以输入255个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : / = + - @。
    资源标签值可以为空字符串。
  --tcp_proxy
    optional    string    body    用于控制将哪些信息（如客户端的源IP、源端口、marker_id等）携带到服务端。
    支持携带的客户端信息包括如下两种类型：
     - TCP TOA：表示将客户端信息插入到tcp option字段中携带至服务端。
    说明：仅当后端资源为OBS时，支持TCP TOA类型信息携带方式。
     - Proxy Protocol：表示将客户端信息插入到tcp payload字段中携带至服务端。
    仅当服务端支持解析上述字段时，该参数设置才有效。
    该参数的取值包括：
     - close：表示关闭代理协议。
     - toa_open：表示开启代理协议“tcp_toa”。
     - proxy_open：表示开启代理协议“proxy_protocol”。
     - open：表示同时开启代理协议“tcp_toa”和“proxy_protocol”。
    默认值为“close”。
```

## 请求示例

1. 执行 `hcloud VPCEP CreateEndpointService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP CreateEndpointService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approval_enabled": true,
    "description": "value",
    "ip": "value",
    "ip_version": "value",
    "port_id": "value",
    "ports": [
      {
        "client_port": 1,
        "protocol": "value",
        "server_port": 1
      }
    ],
    "server_type": "value",
    "service_name": "value",
    "service_type": "value",
    "snat_network_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tcp_proxy": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPCEP CreateEndpointService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    终端节点服务的ID，唯一标识。
  port_id
    string    标识终端节点服务后端资源的ID，
    格式为通用唯一识别码（Universally Unique Identifier，下文简称UUID）。
    取值为：
     - LB类型：负载均衡器内网IP对应的端口ID。
     - VM类型：弹性云服务器IP地址对应的网卡ID。
     - VIP类型：虚拟资源所在物理服务器对应的网卡ID。（该字段已废弃，请优先使用LB类型）
  service_name
    string    终端节点服务的名称。
  server_type
    string    资源类型。
     - VM：云服务器。
     - VIP：虚拟IP。
     - LB：增强负载均衡型。
  vpc_id
    string    终端节点服务对应后端资源所在的VPC的ID。
  pool_id
    string    终端节点服务对应的集群id
  approval_enabled
    boolean    是否需要审批。
     - false：不需要审批，创建的终端节点连接直接为accepted状态。
     - true：需要审批，创建的终端节点连接为pendingAcceptance状态，
    需要终端节点服务所属用户审核后方可使用。
  status
    string    终端节点服务的状态。
     - creating：创建中
     - available：可连接
     - failed：失败
  service_type
    string    终端节点服务类型。
    终端节点服务类型包括“网关（gateway）型”和“接口（interface）型”：
     - gateway：由运维人员配置。用户无需创建，可直接使用。
     - interface：包括运维人员配置的云服务和用户自己创建的私有服务。
    其中，运维人员配置的云服务无需创建，用户可直接使用。
    您可以通过创建终端节点创建访问Gateway和Interface类型终端节点服务的终端节点。
  created_at
    string    终端节点服务的创建时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  updated_at
    string    终端节点服务的更新时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  project_id
    string    项目ID
  ip
    string    接口型VLAN场景服务端IPv4地址或域名
  ports.[N].client_port
    integer    终端节点访问的端口。
    终端节点提供给用户，作为访问终端节点服务的端口，范围1-65535。
  ports.[N].server_port
    integer    终端节点服务的端口。
    终端节点服务绑定了后端资源，作为提供服务的端口，范围1-65535。
  ports.[N].protocol
    string    端口映射协议，支持TCP。
  tcp_proxy
    string    用于控制将哪些信息（如客户端的源IP、源端口、marker_id等）携带到服务端。
    支持携带的客户端信息包括如下两种类型：
     - TCP TOA：表示将客户端信息插入到tcp option字段中携带至服务端。
    说明：仅当后端资源为OBS时，支持TCP TOA类型信息携带方式。
     - Proxy Protocol：表示将客户端信息插入到tcp payload字段中携带至服务端。
    仅当服务端支持解析上述字段时，该参数设置才有效。
    该参数的取值包括：
     - close：表示关闭代理协议。
     - toa_open：表示开启代理协议“tcp_toa”。
     - proxy_open：表示开启代理协议“proxy_protocol”。
     - open：表示同时开启代理协议“tcp_toa”和“proxy_protocol”。
    默认值为“close”。
  tags.[N].key
    string    键。
    key不能为空，长度1~128个字符（中文也可以输入128个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @。
    _sys_开头属于系统标签，租户不能输入。
    key两头不能有空格字符。
  tags.[N].value
    string    值。
    长度0~255个字符（中文也可以输入255个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : / = + - @。
    资源标签值可以为空字符串。
  description
    string    描述字段，支持中英文字母、数字等字符，不支持“<”或“>”字符。
  enable_policy
    boolean    是否允许自定义终端节点策略。
     - false：不支持设置终端节点策略
     - true：支持设置终端节点策略
    默认为false
  ip_version
    string    指定终端节点服务的IP版本，仅专业型终端节点服务支持此参数
    ● ipv4,  IPv4
    ● ipv6,  IPv6
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approval_enabled": false,
  "created_at": "2022-04-14T09:35:47Z",
  "id": "4189d3c2-8882-4871-a3c2-d380272eed83",
  "pool_id": "5289d3c2-8882-4871-a3c2-d380272eed80",
  "port_id": "4189d3c2-8882-4871-a3c2-d380272eed88",
  "ports": [
    {
      "client_port": 8080,
      "protocol": "TCP",
      "server_port": 90
    },
    {
      "client_port": 8081,
      "protocol": "TCP",
      "server_port": 80
    }
  ],
  "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
  "server_type": "VM",
  "service_name": "test123",
  "service_type": "interface",
  "status": "available",
  "vpc_id": "4189d3c2-8882-4871-a3c2-d380272eed80"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
