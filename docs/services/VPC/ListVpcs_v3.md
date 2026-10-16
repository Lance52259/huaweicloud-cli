# ListVpcs

查询vpc列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/vpcs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cidr
    optional    array<string>    query    VPC的CIDR。可以使用该字段过滤VPC
  --description
    optional    array<string>    query    VPC的描述信息。可以使用该字段过滤VPC
  --enterprise_project_id
    optional    string    query    功能说明：企业项目ID。可以使用该字段过滤某个企业项目下的VPC。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。若需要查询当前用户所有企业项目绑定的VPC，请传参all_granted_eps。
  --id
    optional    array<string>    query    VPC资源ID。可以使用该字段过滤VPC
  --limit
    optional    integer    query    功能说明：每页返回的个数
    取值范围：0-2000
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    array<string>    query    VPC的name信息，可以使用该字段过滤VPC
```

## 请求示例

1. 执行 `hcloud VPC ListVpcs/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListVpcs/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cidr": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

```bash
hcloud VPC ListVpcs/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  vpcs.[N].id
    string    功能描述：VPC对应的唯一标识
    取值范围：带“-”的UUID格式
  vpcs.[N].name
    string    功能说明：VPC对应的名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  vpcs.[N].description
    string    功能说明：VPC的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  vpcs.[N].cidr
    string    功能说明：VPC下可用子网的范围
    取值范围：
    - 10.0.0.0/8~10.255.255.240/28
    - 172.16.0.0/12 ~ 172.31.255.240/28
    - 192.168.0.0/16 ~ 192.168.255.240/28
    不指定cidr时，默认值为“”
    约束：必须是ipv4 cidr格式，例如:192.168.0.0/16
  vpcs.[N].extend_cidrs.[N]
    array<string>    功能描述：VPC的扩展网段
    取值范围：
    约束：目前只支持ipv4
  vpcs.[N].status
    string    功能说明：VPC对应的状态
    取值范围：PENDING：创建中；ACTIVE：创建成功
  vpcs.[N].project_id
    string    功能说明：VPC所属的项目ID
  vpcs.[N].enterprise_project_id
    string    功能说明：VPC所属的企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  vpcs.[N].created_at
    string    功能说明：VPC创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  vpcs.[N].updated_at
    string    功能说明：VPC更新时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  vpcs.[N].cloud_resources.[N].resource_type
    string    功能描述：资源类型
  vpcs.[N].cloud_resources.[N].resource_count
    integer    功能说明：资源数量
  vpcs.[N].tags.[N].key
    string    1.功能说明：标签键
    2.取值范围：最大长度36个unicode字符。 key不能为空。不能包含非打印字符ASCII(0-31)，*,<,>,\,=
  vpcs.[N].tags.[N].value
    string    1. 功能描述：标签值
    2. 取值范围：每个值最大长度43个unicode字符，可以为空字符串。 不能包含非打印字符ASCII(0-31)，*,<,>,\,=
  vpcs.[N].block_service_endpoint_states
    string    功能说明：默认情况下，VPC中的资源可以通过内网访问服务终结点。开启该项后，VPC将无法通过内网访问服务终结点，请谨慎操作。
    无法访问以下云服务：容器镜像服务SWR、云日志服务LTS、企业主机安全HSS、应用运维管理AOM、应用性能管理APM、对象存储服务OBS、API网关APIG。
    取值范围：
    off：代表禁用。
    on：代表开启。
  vpcs.[N].enable_network_address_usage_metrics
    boolean    功能说明：是否开启VPC内所有子网的IPv4地址使用量指标监控。
    取值范围：
    true：开启
    false：不开启
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 3,
    "previous_marker": "01da5a65-0bb9-4638-8ab7-74c64e24a9a7"
  },
  "request_id": "9c1838ba498249547be43dd618b58d27",
  "vpcs": [
    {
      "cidr": "192.168.0.0/16",
      "cloud_resources": [
        {
          "resource_count": 1,
          "resource_type": "routetable"
        },
        {
          "resource_count": 0,
          "resource_type": "virsubnet"
        }
      ],
      "created_at": "2020-06-16T02:32:18Z",
      "description": "",
      "enterprise_project_id": "0",
      "extend_cidrs": [],
      "id": "01da5a65-0bb9-4638-8ab7-74c64e24a9a7",
      "name": "API-PERF-TEST-14bd44c121",
      "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2020-06-16T02:32:18Z"
    },
    {
      "cidr": "192.168.0.0/16",
      "cloud_resources": [
        {
          "resource_count": 1,
          "resource_type": "routetable"
        },
        {
          "resource_count": 1,
          "resource_type": "virsubnet"
        }
      ],
      "created_at": "2020-06-15T06:29:40Z",
      "description": "",
      "enterprise_project_id": "0",
      "extend_cidrs": [],
      "id": "43fd79b0-f7d7-4e9b-828b-2d4d7bfae428",
      "name": "API-PERF-TEST_m2n33",
      "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2020-06-15T06:29:41Z"
    },
    {
      "cidr": "192.168.0.0/16",
      "cloud_resources": [
        {
          "resource_count": 1,
          "resource_type": "routetable"
        },
        {
          "resource_count": 0,
          "resource_type": "virsubnet"
        }
      ],
      "created_at": "2020-06-16T02:32:33Z",
      "description": "",
      "enterprise_project_id": "0",
      "extend_cidrs": [],
      "id": "5ed053ba-b46c-4dce-a1ae-e9d8a7015f21",
      "name": "API-PERF-TEST-c34b1c4b12",
      "project_id": "087679f0aa80d32a2f4ec0172f5e902b",
      "status": "ACTIVE",
      "tags": [],
      "updated_at": "2020-06-16T02:32:33Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
