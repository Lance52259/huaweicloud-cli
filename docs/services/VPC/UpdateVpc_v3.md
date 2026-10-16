# UpdateVpc

更新vpc

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/vpc/vpcs/{{vpc_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_id
    required    string    path    VPC资源ID
  --dry_run
    optional    boolean    body    功能说明：是否只预检此次请求
    取值范围：
    -true：发送检查请求，不会更新VPC。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    -false（默认值）：发送正常请求，并直接更新VPC。
  --vpc.description
    optional    string    body    功能说明：虚拟私有云描述
    取值范围：0-255个字符，不能包含“<”和“>”。
    约束：与name至少选填一个
  --vpc.name
    optional    string    body    功能说明：虚拟私有云名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
    约束：与description至少选填一个
```

## 请求示例

1. 执行 `hcloud VPC UpdateVpc/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC UpdateVpc/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "vpc": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "project_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud VPC UpdateVpc/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  vpc.id
    string    功能描述：VPC对应的唯一标识
    取值范围：带“-”的UUID格式
  vpc.name
    string    功能说明：VPC对应的名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  vpc.description
    string    功能说明：VPC的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  vpc.cidr
    string    功能说明：VPC下可用子网的范围
    取值范围：
    - 10.0.0.0/8~10.255.255.240/28
    - 172.16.0.0/12 ~ 172.31.255.240/28
    - 192.168.0.0/16 ~ 192.168.255.240/28
    不指定cidr时，默认值为“”
    约束：必须是ipv4 cidr格式，例如:192.168.0.0/16
  vpc.extend_cidrs.[N]
    array<string>    功能描述：VPC的扩展网段
    取值范围：
    约束：目前只支持ipv4
  vpc.status
    string    功能说明：VPC对应的状态
    取值范围：PENDING：创建中；ACTIVE：创建成功
  vpc.project_id
    string    功能说明：VPC所属的项目ID
  vpc.enterprise_project_id
    string    功能说明：VPC所属的企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  vpc.created_at
    string    功能说明：VPC创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  vpc.updated_at
    string    功能说明：VPC更新时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  vpc.cloud_resources.[N].resource_type
    string    功能描述：资源类型
  vpc.cloud_resources.[N].resource_count
    integer    功能说明：资源数量
  vpc.tags.[N].key
    string    1.功能说明：标签键
    2.取值范围：最大长度36个unicode字符。 key不能为空。不能包含非打印字符ASCII(0-31)，*,<,>,\,=
  vpc.tags.[N].value
    string    1. 功能描述：标签值
    2. 取值范围：每个值最大长度43个unicode字符，可以为空字符串。 不能包含非打印字符ASCII(0-31)，*,<,>,\,=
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
  "request_id": "84eb4f775d66dd916db121768ec55626",
  "vpc": {
    "cidr": "192.168.0.0/16",
    "cloud_resources": [
      {
        "resrource_count": 1,
        "resrource_type": "routetable"
      }
    ],
    "created_at": "2018-03-23T09:26:08",
    "description": "test1",
    "enterprise_project_id": "0",
    "extend_cidrs": [
      "21.8.0.0/16"
    ],
    "id": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3",
    "name": "vpc1",
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "updated_at": "2018-08-24T08:49:53"
  }
}
```
### 成功响应示例（HTTP 202）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
