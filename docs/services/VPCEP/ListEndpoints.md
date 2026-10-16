# ListEndpoints

查询当前用户下的终端节点的列表。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vpc-endpoints`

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
    optional    string    query    终端节点的ID，唯一标识。
  --limit
    optional    integer    query    查询返回终端节点的数量限制，即每页返回的资源个数。
    取值范围：0~1000，取值一般为10，20或者50，默认为10。
  --offset
    optional    integer    query    偏移量。
    偏移量为一个大于0小于终端节点服务总个数的整数，
    表示从偏移量后面的终端节点服务开始查询。
  --sort_dir
    optional    string    query    查询结果中终端节点列表的排序方式，取值为：
     - desc：降序排序
     - asc：升序排序
    默认值为desc。
  --sort_key
    optional    string    query    查询结果中终端节点列表的排序字段，取值为：
     - create_at：终端节点的创建时间
     - update_at：终端节点的更新时间
    默认值为create_at。
  --vpc_id
    optional    string    query    终端节点所在的VPC的ID。
```

## 请求示例

1. 执行 `hcloud VPCEP ListEndpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP ListEndpoints --skeleton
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
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud VPCEP ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoints.[N].id
    string    终端节点的ID，唯一标识。
  endpoints.[N].service_type
    string    终端节点连接的终端节点服务类型。
     - gateway：由运维人员配置。用户无需创建，可直接使用。
     - interface：包括运维人员配置的云服务和用户自己创建的私有服务。
    其中，运维人员配置的云服务无需创建，用户可直接使用。
    您可以通过查询公共终端节点服务列表，
    查看由运维人员配置的所有用户可见且可连接的终端节点服务，
    并通过创建终端节点服务创建Interface类型的终端节点服务。
  endpoints.[N].status
    string    终端节点的连接状态。
     - pendingAcceptance：待接受
     - creating：创建中
     - accepted：已接受
     - rejected：已拒绝
     - failed：失败
     - deleting：删除中
  endpoints.[N].active_status.[N]
    array<string>    账号状态。
     - frozen：冻结
     - active：解冻
  endpoints.[N].endpoint_service_name
    string    终端节点服务的名称。
  endpoints.[N].marker_id
    integer    终端节点的报文标识。
  endpoints.[N].endpoint_service_id
    string    终端节点服务的ID。
  endpoints.[N].enable_dns
    boolean    是否创建域名。
     - true：创建域名
     - false：不创建域名
    说明
    当创建gateway类型终端节点服务的终端节点时，
    “enable_dns”设置为true或者false，均不创建域名。
  endpoints.[N].dns_names.[N]
    array<string>    域名。
  endpoints.[N].ip
    string    访问所连接的终端节点服务的IP。
    仅当同时满足如下条件时，返回该参数：
    当查询连接interface类型终端节点服务的终端节点时。
    终端节点服务启用“连接审批”功能，且已经“接受”连接审批。
    “status”可以是“accepted”或者“rejected（仅支持“接受”连接审批后再“拒绝”的情况）”。
  endpoints.[N].vpc_id
    string    终端节点所在的VPC的ID。
  endpoints.[N].subnet_id
    string    vpc_id对应VPC下已创建的网络（network）的ID，UUID格式。
  endpoints.[N].created_at
    string    终端节点的创建时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  endpoints.[N].updated_at
    string    终端节点的更新时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  endpoints.[N].project_id
    string    项目ID，获取方法请参见获取项目ID。
  endpoints.[N].tags.[N].key
    string    键。
    key不能为空，长度1~128个字符（中文也可以输入128个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @。
    _sys_开头属于系统标签，租户不能输入。
    key两头不能有空格字符。
  endpoints.[N].tags.[N].value
    string    值。
    长度0~255个字符（中文也可以输入255个字符）。 
    可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : / = + - @。
    资源标签值可以为空字符串。
  endpoints.[N].error.[N].error_code
    string    错误编码。
  endpoints.[N].error.[N].error_message
    string    错误信息。
  endpoints.[N].whitelist.[N]
    array<string>    ipv4或cidr。
  endpoints.[N].enable_whitelist
    boolean    是否开启网络ACL隔离。
     - true：开启网络ACL隔离
     - false：不开启网络ACL隔离
    若未指定，则返回false。
    创建连接Interface类型终端节点服务的终端节点时，显示此参数。
  endpoints.[N].routetables.[N]
    array<string>    路由表ID。
  endpoints.[N].description
    string    描述字段，支持中英文字母、数字等字符，不支持“<”或“>”字符。
  endpoints.[N].policy_statement.[N].Effect
    string    - Allow，允许控制访问权限
    - Deny，拒绝控制访问权限
  endpoints.[N].policy_statement.[N].Action.[N]
    array<string>    obs访问权限
  endpoints.[N].policy_statement.[N].Resource.[N]
    array<string>    obs对象
  endpoints.[N].policy_statement.[N].Condition
    object    statement生效的条件
  endpoints.[N].policy_statement.[N].Sid
    string    策略Id
  endpoints.[N].policy_document
    object    终端节点策略信息，仅当终端节点服务的enable_policy值为true时支持该参数，默认值为完全访问权限。（OBS、SFS的终端节点服务暂不支持该参数）
  endpoints.[N].endpoint_pool_id
    string    待废弃，实例相关联的集群ID
  endpoints.[N].public_border_group
    string    终端节点关联的Public Border Group信息，只有当终端节点和边缘Pool相关联时才会返回该字段
  total_count
    integer    满足查询条件的终端节点总条数，不受分页（即limit、offset参数）影响。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
    {
      "active_status": "active",
      "created_at": "2018-10-18T06:49:46Z",
      "dns_names": [
        "test123"
      ],
      "enable_dns": "true",
      "enable_whitelist": true,
      "endpoint_pool_id": "ee38223b-aacb-46f0-ba7e-94fa62e35dde",
      "endpoint_service_id": "5133655d-0e28-4090-b669-13f87b355c78",
      "endpoint_service_name": "test123",
      "id": "03184a04-95d5-4555-86c4-e767a371ff99",
      "ip": "192.168.0.232",
      "marker_id": 16777337,
      "project_id": "295dacf46a4842fcbf7844dc2dc2489d",
      "public_border_group": "br-abc-aaa1",
      "service_type": "interface",
      "status": "accepted",
      "subnet_id": "68bfbcc1-dff2-47e4-a9d4-332b9bc1b8de",
      "updated_at": "2018-10-18T06:49:50Z",
      "vpc_id": "84758cf5-9c62-43ae-a778-3dbd8370c0a4",
      "whitelist": [
        "127.0.0.1"
      ]
    },
    {
      "active_status": "active",
      "created_at": "2018-10-18T06:36:20Z",
      "dns_names": [
        "test123"
      ],
      "enable_dns": "true",
      "enable_whitelist": true,
      "endpoint_pool_id": "ee38223b-aacb-46f0-ba7e-94fa62e35dde",
      "endpoint_service_id": "5133655d-0e28-4090-b669-13f87b355c78",
      "endpoint_service_name": "test123",
      "id": "43b0e3b0-eec9-49da-866b-6687b75f9fe5",
      "ip": "192.168.0.115",
      "marker_id": 16777322,
      "project_id": "295dacf46a4842fcbf7844dc2dc2489d",
      "service_type": "interface",
      "status": "accepted",
      "subnet_id": "65528a22-59a1-4972-ba64-88984b3207cd",
      "updated_at": "2018-10-18T06:36:24Z",
      "vpc_id": "e251b400-2963-4131-b38a-da81e32026ee",
      "whitelist": [
        "127.0.0.1"
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
