# CreateEndpoint

创建终端节点，以便访问终端节点服务。

该接口为异步接口，调用成功会返回200状态码，说明请求已正常下发。
通常创建终端节点需要1~2分钟，可以通过[查询终端节点详情](https://support.huaweicloud.com/api-vpcep/ListEndpointInfoDetails.html)查看创建结果

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vpc-endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --endpoint_service_id
    required    string    body    终端节点服务的ID。
    可以通过查询终端节点服务概
    要获取要连接的终端节点服务
    ID。
  --vpc_id
    required    string    body    终端节点所在的VPC的ID。
  --description
    optional    string    body    描述字段，支持中英文字母、数字等字符，不支持“<”或“>”字符。
  --edition
    optional    string    body    终端节点的商用类型。
    - profession：专业版
    - basic：基础版
    不传时默认为基础版。
  --enable_dns
    optional    boolean    body    是否创建域名。
     - true：创建域名
     - false：不创建域名
    默认值为false。
    说明
    当创建gateway类型终端节点服务的终端节点时，
    “enable_dns”设置为true或者false，均不创建域名。
  --enable_whitelist
    optional    boolean    body    是否开启网络ACL隔离。
  --ip_version
    optional    string    body    指定终端节点的IP版本，仅专业型终端节点支持此参数。
    
    - ipv4,  IPv4
    - dualstack, 双栈
  --ipv6_address
    optional    string    body    访问所连接的终端节点服务的IPv6的地址。
    
    创建终端节点时，可以指定访问所连接的终端节点服务的IP，不指定的情况下，会使用系统生成的一个地址。
    
    仅专业型终端节点支持此参数。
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
  --port_ip
    optional    string    body    访问所连接的终端节点服务的IP。
    创建终端节点时，可以指定访问所连接的终端节点服务的IP，目前只支持IPv4类型 。
    创建连接Interface类型终端节点服务的终端节点时，此参数必选。
  --routetables.[N]
    optional    array<string>    body    路由表ID。
  --subnet_id
    optional    string    body    创建连接Interface类型终端节点服务的终端节点时，此参数必选。
    需要指定vpc_id对应VPC下已创建的网络（network）的ID，UUID格式。
    说明：
    - VPC的子网网段不能与198.19.128.0/17重叠
    - VPC路由表中自定义路由的目的地址不能与198.19.128.0/17重叠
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
  --whitelist.[N]
    optional    array<string>    body    IPv4或CIDR。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPCEP CreateEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP CreateEndpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "edition": "profession",
    "enable_dns": true,
    "enable_whitelist": true,
    "endpoint_service_id": "string",
    "ip_version": "ipv4",
    "ipv6_address": "string",
    "policy_document": {},
    "policy_statement": [
      {
        "Action": [
          {}
        ],
        "Condition": {},
        "Effect": "Allow",
        "Resource": [
          {}
        ],
        "Sid": "string"
      }
    ],
    "port_ip": "string",
    "routetables": [
      {}
    ],
    "subnet_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "string",
    "whitelist": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPCEP CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
    您可以通过"查询公共终端节点服务列表"查看由运维人员配置的所有用户可见且可连接的终端节点服务，并通过创建终端节点服务创建Interface类型的终端节点服务。
  status
    string    终端节点的状态。
     - pendingAcceptance：待接受
     - creating：创建中
     - accepted：已接受
     - rejected：已拒绝
     - failed：失败
     - deleting：删除中
  ip
    string    终端节点ip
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
  enable_dns
    boolean    是否创建域名。
     - true：创建域名
     - false：不创建域名
    说明
    当创建gateway类型终端节点服务的终端节点时，
    “enable_dns”设置为true或者false，均不创建域名。
  subnet_id
    string    vpc_id对应VPC下已创建的网络（network）的ID，UUID格式。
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
  specification_name
    string    规格名称
  description
    string    描述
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
  enable_status
    string    终端节点是否可用。
     - enable：启用
     - disable：不启用
  endpoint_pool_id
    string    待废弃，实例相关联的集群ID
  public_border_group
    string    终端节点对应Pool的Public Border Group信息
  ipv6_address
    string    终端节点的IPv6地址,仅专业型终端节点支持此参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_status": [
    "active"
  ],
  "created_at": "2022-04-28T02:44:50Z",
  "enable_dns": false,
  "enable_status": "enable",
  "enable_whitelist": false,
  "endpoint_pool_id": "501f4a3b-6f96-4309-97d1-e291b8ca5b96",
  "endpoint_service_id": "8843fac2-bc01-445a-a822-c8124ff3968c",
  "endpoint_service_name": "br-abc-aaa1.vm_test.8843fac2-bc01-445a-a822-c8124ff3968c",
  "id": "492c776f-2cb9-40a2-9735-d7279ab2bbb6",
  "ip": "172.16.0.154",
  "marker_id": 302010104,
  "project_id": "0605767a3300d5762fb7c0186d9e1779",
  "public_border_group": "center",
  "service_type": "interface",
  "specification_name": "default",
  "status": "accepted",
  "subnet_id": "fb1b8b7e-f34c-4ff1-b3a7-221acef3b3aa",
  "tags": [],
  "updated_at": "2022-04-28T02:56:15Z",
  "vpc_id": "0da03835-1dcf-4361-9b87-34139d58dd59",
  "whitelist": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
