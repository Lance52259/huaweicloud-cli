# CreateVpc

创建虚拟私有云。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/vpcs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc.block_service_endpoint_states
    optional    string    body    功能说明：默认情况下，VPC中的资源可以通过内网访问服务终结点。开启该项后，VPC将无法通过内网访问服务终结点，请谨慎操作。
    无法访问以下云服务：容器镜像服务SWR、云日志服务LTS、企业主机安全HSS、应用运维管理AOM、应用性能管理APM、对象存储服务OBS、API网关APIG。
    取值范围：
    off：代表禁用。
    on：代表开启。
  --vpc.cidr
    optional    string    body    功能说明：虚拟私有云下可用子网的范围
    取值范围：
    - 10.0.0.0/8 ~ 10.255.255.240/28
    - 172.16.0.0/12 ~ 172.31.255.240/28
    - 192.168.0.0/16 ~ 192.168.255.240/28
    约束：必须是ipv4 cidr格式，例如:192.168.0.0/16
  --vpc.description
    optional    string    body    功能说明：虚拟私有云的描述
    取值范围：0-255个字符，不能包含“<”和“>”。
  --vpc.enable_network_address_usage_metrics
    optional    boolean    body    功能说明：是否开启VPC内所有子网的IPv4地址使用量指标监控。
    取值范围：
    true：开启
    false：不开启
  --vpc.enterprise_project_id
    optional    string    body    功能说明：企业项目ID。创建虚拟私有云时，给虚拟私有云绑定企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    默认值："0"
  --vpc.name
    optional    string    body    功能说明：虚拟私有云名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
    约束：如果名称不为空，则同一个租户下的名称不能重复
  --vpc.tags.[N]
    optional    array<string>    body    功能说明：VPC资源标签。创建VPC时，给VPC添加资源标签。
    取值范围：最大10个标签, key：标签名称; value：标签值。
    格式：[key*value]，每一个标签的key和value之间用*连接
```

## 请求示例

1. 执行 `hcloud VPC CreateVpc/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateVpc/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vpc": {
      "block_service_endpoint_states": "value",
      "cidr": "value",
      "description": "value",
      "enable_network_address_usage_metrics": true,
      "enterprise_project_id": "value",
      "name": "value",
      "tags": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreateVpc/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpc.id
    string    功能说明：虚拟私有云ID
    取值范围：带"-"的UUID
  vpc.name
    string    功能说明：虚拟私有云名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
    约束：如果名称不为空，则同一个租户下的名称不能重复
  vpc.cidr
    string    功能说明：虚拟私有云下可用子网的范围
    取值范围：
    - 10.0.0.0/8~10.255.255.240/28
    - 172.16.0.0/12 ~ 172.31.255.240/28
    - 192.168.0.0/16 ~ 192.168.255.240/28
    不指定cidr时，默认值为空
    约束：必须是ipv4 cidr格式，例如:192.168.0.0/16
  vpc.description
    string    功能说明：虚拟私有云的描述
    取值范围：0-255个字符，不能包含“<”和“>”
  vpc.routes.[N].destination
    string    功能说明：路由目的地
    取值范围：IP地址段
    约束：仅支持配置默认路由，且其取值只能是0.0.0.0/0
  vpc.routes.[N].nexthop
    string    功能说明：路由下一跳IP地址
    取值范围：ipv4地址格式
    约束：nexthop仅支持所关联的子网范围内IP地址
  vpc.status
    string    功能说明：虚拟私有云的状态
    取值范围：
    - CREATING：创建中
    - OK：创建成功
  vpc.enterprise_project_id
    string    功能说明：企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  vpc.tenant_id
    string    项目ID
  vpc.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  vpc.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  vpc.block_service_endpoint_states
    string    功能说明：默认情况下，VPC中的资源可以通过内网访问服务终结点。开启该项后，VPC将无法通过内网访问服务终结点，请谨慎操作。
    无法访问以下云服务：容器镜像服务SWR、云日志服务LTS、企业主机安全HSS、应用运维管理AOM、应用性能管理APM、对象存储服务OBS、API网关APIG。
    取值范围：
    off：代表禁用。
    on：代表开启。
  vpc.enable_network_address_usage_metrics
    boolean    功能说明：是否开启VPC内所有子网的IPv4地址使用量指标监控。
    取值范围：
    true：开启
    false：不开启
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "vpc": {
    "cidr": "192.168.0.0/16",
    "description": "test",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "id": "99d9d709-8478-4b46-9f3f-2206b1023fd3",
    "name": "vpc",
    "routes": [],
    "status": "CREATING"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
