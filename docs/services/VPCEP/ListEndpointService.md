# ListEndpointService

查询当前用户下的终端节点服务的列表。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vpc-endpoint-services`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --endpoint_service_name
    optional    string    query    终端节点服务的名称，支持大小写，前后模糊匹配。
  --id
    optional    string    query    终端节点服务的ID，唯一标识。
  --limit
    optional    integer    query    查询返回的终端节点服务数量限制，即每页返回的终端节点服务的个数。
    取值范围：0~1000，取值一般为10，20或者50，默认为10。
  --net_type
    optional    string    query    后端类型
  --offset
    optional    integer    query    偏移量。
    偏移量为一个大于0小于终端节点服务总个数的整数，
    表示从偏移量后面的终端节点服务开始查询。
  --public_border_group
    optional    string    query    筛选结果中匹配边缘属性的EPS
  --sort_dir
    optional    string    query    查询结果中终端节点服务列表的排序方式，取值为：
     - desc：降序排序
     - asc：升序排序
    默认值为desc。
  --sort_key
    optional    string    query    查询结果中终端节点服务列表的排序字段，取值为：
     - create_at：终端节点服务的创建时间
     - update_at：终端节点服务的更新时间
    默认值为create_at。
  --status
    optional    string    query    终端节点服务的状态。
     - creating：创建中
     - available：可连接
     - failed：失败
     - deleting：删除中
```

## 请求示例

1. 执行 `hcloud VPCEP ListEndpointService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP ListEndpointService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "endpoint_service_name": "value",
    "id": "value",
    "limit": 1,
    "net_type": "value",
    "offset": 1,
    "public_border_group": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

```bash
hcloud VPCEP ListEndpointService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoint_services.[N].id
    string    终端节点服务的ID，唯一标识。
  endpoint_services.[N].port_id
    string    标识终端节点服务后端资源的ID，
    格式为通用唯一识别码（Universally Unique Identifier，下文简称UUID）。取值为：
     - LB类型：负载均衡器内网IP对应的端口ID。
     - VM类型：弹性云服务器IP地址对应的网卡ID。
     - VIP类型：虚拟资源所在物理服务器对应的网卡ID。（该字段已废弃，请优先使用LB类型）
  endpoint_services.[N].service_name
    string    终端节点服务的名称。
  endpoint_services.[N].server_type
    string    资源类型。
     - VM：云服务器。
     - VIP：虚拟IP。
     - LB：增强负载均衡型。
  endpoint_services.[N].vpc_id
    string    终端节点服务对应后端资源所在的VPC的ID。
  endpoint_services.[N].approval_enabled
    boolean    是否需要审批。
     - false：不需要审批，创建的终端节点连接直接为accepted状态。
     - true：需要审批，创建的终端节点连接为pendingAcceptance状态，
    需要终端节点服务所属用户审核后方可使用。
  endpoint_services.[N].status
    string    终端节点服务的状态。
     - creating：创建中
     - available：可连接
     - failed：失败
     - deleting：删除中
  endpoint_services.[N].service_type
    string    终端节点服务类型。
    终端节点服务类型包括“网关（gateway）型”和“接口（interface）型”：
     - gateway：由运维人员配置。用户无需创建，可直接使用。
     - interface：包括运维人员配置的云服务和用户自己创建的私有服务。
    其中，运维人员配置的云服务无需创建，用户可直接使用。
    您可以通过创建终端节点创建访问Gateway和Interface类型终端节点服务的终端节点。
  endpoint_services.[N].created_at
    string    终端节点服务的创建时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  endpoint_services.[N].updated_at
    string    终端节点服务的更新时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  endpoint_services.[N].project_id
    string    项目ID，获取方法请参见获取项目ID。
  endpoint_services.[N].domain_id
    string    Domain ID
  endpoint_services.[N].ports.[N].client_port
    integer    终端节点访问的端口。
    终端节点提供给用户，作为访问终端节点服务的端口，范围1-65535。
  endpoint_services.[N].ports.[N].server_port
    integer    终端节点服务的端口。
    终端节点服务绑定了后端资源，作为提供服务的端口，范围1-65535。
  endpoint_services.[N].ports.[N].protocol
    string    端口映射协议，支持TCP。
  endpoint_services.[N].ip
    string    接口型VLAN场景服务端IPv4地址或域名
  endpoint_services.[N].tags.[N].key
    string    键。
    key不能为空，长度1~128个字符（中文也可以输入128个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @。
    _sys_开头属于系统标签，租户不能输入。
    key两头不能有空格字符。
  endpoint_services.[N].tags.[N].value
    string    值。
    长度0~255个字符（中文也可以输入255个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : / = + - @。
    资源标签值可以为空字符串。
  endpoint_services.[N].connection_count
    integer    终端节点服务下连接的状态为“创建中”或“已接受”的终端节点的个数。
  endpoint_services.[N].tcp_proxy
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
  endpoint_services.[N].error.[N].message
    string    任务异常错误信息描述
  endpoint_services.[N].error.[N].code
    string    任务异常错误信息编码
  endpoint_services.[N].description
    string    描述字段，支持中英文字母、数字等字符，不支持“<”或“>”字符。
  endpoint_services.[N].supported_editions.[N]
    array<string>    终端节点服务支持的类型，取值范围为profession-专业型，basic-基础型
  endpoint_services.[N].public_border_group
    string    终端节点服务对应Pool的Public Border Group信息
  endpoint_services.[N].enable_policy
    boolean    是否允许自定义终端节点策略。
     - false：不支持设置终端节点策略
     - true：支持设置终端节点策略
    默认为false
  total_count
    integer    满足查询条件的终端节点服务总条数，不受分页（即limit、offset参数）影响。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoint_services": [
    {
      "approval_enabled": false,
      "created_at": "2022-04-14T09:35:47Z",
      "id": "4189d3c2-8882-4871-a3c2-d380272eed83",
      "port_id": "4189d3c2-8882-4871-a3c2-d380272eed88",
      "ports": [
        {
          "client_port": "8080",
          "protocol": "TCP",
          "server_port": "80"
        },
        {
          "client_port": "8081",
          "protocol": "TCP",
          "server_port": "80"
        }
      ],
      "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "public_border_group": "br-abc-aaa1",
      "server_type": "VM",
      "service_name": "test123",
      "service_type": "interface",
      "status": "available",
      "supported_editions": [
        "basic",
        "profession"
      ],
      "updated_at": "2022-04-14T09:36:47Z",
      "vpc_id": "4189d3c2-8882-4871-a3c2-d380272eed80"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
