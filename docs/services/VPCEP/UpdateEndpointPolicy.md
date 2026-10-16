# UpdateEndpointPolicy

修改终端节点策略。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/vpc-endpoints/{{vpc_endpoint_id}}/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_id
    required    string    path    终端节点的ID。
  --policy_document
    optional    object    body    终端节点策略信息，仅当终端节点服务的enable_policy值为true时支持该参数，默认值为完全访问权限。（OBS、SFS的终端节点服务暂不支持该参数）
  --policy_statement.[N].Action.[N]
    optional    array<string>    body    obs访问权限
  --policy_statement.[N].Condition
    optional    object    body    statement生效的条件
  --policy_statement.[N].Effect
    optional    string    body    - Allow，允许控制访问权限
    - Deny，拒绝控制访问权限
  --policy_statement.[N].Resource.[N]
    optional    array<string>    body    obs对象
  --policy_statement.[N].Sid
    optional    string    body    策略Id
```

## 请求示例

1. 执行 `hcloud VPCEP UpdateEndpointPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP UpdateEndpointPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy_document": "value",
    "policy_statement": [
      {
        "Action": [
          {}
        ],
        "Condition": "value",
        "Effect": "value",
        "Resource": [
          {}
        ],
        "Sid": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_id": "value"
  }
}
```

```bash
hcloud VPCEP UpdateEndpointPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    终端节点的ID，唯一标识。
  service_type
    string    终端节点连接的终端节点服务类型。
     - gateway：由运维人员配置。用户无需创建，可直接使用。
     - interface：包括运维人员配置的云服务和用户自己创建的私有服务。
    其中，运维人员配置的云服务无需创建，用户可直接使用。
    您可以通过查询公共终端节点服务列表，
    查看由运维人员配置的所有用户可见且可连接的终端节点服务，
    并通过创建终端节点服务创建Interface类型的终端节点服务。
  status
    string    终端节点的连接状态。
     - pendingAcceptance：待接受
     - creating：创建中
     - accepted：已接受
     - rejected：已拒绝
     - failed：失败
     - deleting：删除中
  active_status.[N]
    array<string>    账号状态。
     - frozen：冻结
     - active：解冻
  endpoint_service_name
    string    终端节点服务的名称。
  marker_id
    integer    终端节点的报文标识。
  endpoint_service_id
    string    终端节点服务的ID。
  ip
    string    访问所连接的终端节点服务的IP。
    仅当同时满足如下条件时，返回该参数：
    当查询连接interface类型终端节点服务的终端节点时。
    终端节点服务启用“连接审批”功能，且已经“接受”连接审批。
    “status”可以是“accepted”或者“rejected（仅支持“接受”连接审批后再“拒绝”的情况）”。
  vpc_id
    string    终端节点所在的VPC的ID。
  created_at
    string    终端节点的创建时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  updated_at
    string    终端节点的更新时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  project_id
    string    项目ID，获取方法请参见获取项目ID。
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
  error.[N].error_code
    string    错误编码。
  error.[N].error_message
    string    错误信息。
  whitelist.[N]
    array<string>    ipv4或cidr。
  enable_whitelist
    boolean    是否开启网络ACL隔离。
     - true：开启网络ACL隔离
     - false：不开启网络ACL隔离
    若未指定，则返回false。
    创建连接Interface类型终端节点服务的终端节点时，显示此参数。
  routetables.[N]
    array<string>    路由表ID。
  description
    string    描述字段，支持中英文字母、数字等字符，不支持“<”或“>”字符。
  policy_statement.[N].Effect
    string    - Allow，允许控制访问权限
    - Deny，拒绝控制访问权限
  policy_statement.[N].Action.[N]
    array<string>    obs访问权限
  policy_statement.[N].Resource.[N]
    array<string>    obs对象
  policy_statement.[N].Condition
    object    statement生效的条件
  policy_statement.[N].Sid
    string    策略Id
  policy_document
    object    终端节点策略信息，仅当终端节点服务的enable_policy值为true时支持该参数，默认值为完全访问权限。（OBS、SFS的终端节点服务暂不支持该参数）
  endpoint_pool_id
    string    待废弃，实例相关联的集群ID
  public_border_group
    string    终端节点关联的Public Border Group信息，只有当终端节点和边缘Pool相关联时才会返回该字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_status": [
    "string"
  ],
  "created_at": "string",
  "description": "string",
  "enable_whitelist": true,
  "endpoint_pool_id": "string",
  "endpoint_service_id": "string",
  "endpoint_service_name": "string",
  "error": [
    "string"
  ],
  "id": "string",
  "ip": "string",
  "marker_id": 0,
  "policy_document": {},
  "policy_statement": [
    "string"
  ],
  "project_id": "string",
  "public_border_group": "string",
  "routetables": [
    "string"
  ],
  "service_type": "string",
  "status": "string",
  "tags": [
    "string"
  ],
  "updated_at": "string",
  "vpc_id": "string",
  "whitelist": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
