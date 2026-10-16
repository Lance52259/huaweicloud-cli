# CreateAddressGroup

创建地址组

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/address-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --address_group.ip_version
    required    integer    body    功能说明：地址组ip版本
    取值范围：4, 表示ipv4地址组；6，表示ipv6地址组
  --address_group.name
    required    string    body    功能说明：地址组名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --address_group.description
    optional    string    body    功能说明：地址组描述信息
    取值范围：0-255个字符，不能包含“<”和“>”。
  --address_group.enterprise_project_id
    optional    string    body    功能说明：企业项目ID。创建IP地址组时，给IP地址组绑定企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  --address_group.ip_extra_set.[N].ip
    optional    string    body    功能说明：单个IP地址、IP地址范围或ip地址网段，支持IPv4、IPv6
  --address_group.ip_extra_set.[N].remarks
    optional    string    body    功能说明：IP的备注信息
    取值范围：0-255个字符，不能包含“<”和“>”。
  --address_group.ip_set.[N]
    optional    array<string>    body    功能说明：地址组可包含地址集
    取值范围：可以是单个ip地址，ip地址范围，ip地址cidr
    约束：当前一个地址组ip_set数量限制默认值为20，即配置的ip地址、ip地址范围或ip地址cidr的总数默认限制20
  --address_group.max_capacity
    optional    integer    body    功能说明：地址组最大条目数，限制地址组可以包含的地址数量
    取值范围：0-20
    默认值：20
  --address_group.tags.[N].key
    optional    string    body    功能说明：标签键
    约束：同一资源的key值不能重复。
  --address_group.tags.[N].value
    optional    string    body    功能说明：标签值
  --dry_run
    optional    boolean    body    功能说明：是否只预检此次请求
    取值范围：
    -true：发送检查请求，不会创建地址组。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    -false（默认值）：发送正常请求，并直接创建地址组。
```

## 请求示例

1. 执行 `hcloud VPC CreateAddressGroup/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateAddressGroup/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "address_group": {
      "description": "value",
      "enterprise_project_id": "value",
      "ip_extra_set": [
        {
          "ip": "value",
          "remarks": "value"
        }
      ],
      "ip_set": [
        {}
      ],
      "ip_version": 1,
      "max_capacity": 1,
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    },
    "dry_run": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreateAddressGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID
  address_group.id
    string    功能说明：地址组唯一标识
    取值范围：合法UUID的字符串
  address_group.name
    string    功能说明：地址组名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  address_group.description
    string    功能说明：地址组描述信息
    取值范围：0-255个字符
    约束：不能包含“<”和“>”。
  address_group.max_capacity
    integer    功能说明：地址组最大条目数，限制地址组可以包含的地址数量
    取值范围：0-20
    默认值：20
  address_group.ip_set.[N]
    array<string>    功能说明：地址组可包含地址集
    取值范围：可以是单个ip地址，ip地址范围，ip地址cidr
    约束：当前一个地址组ip_set数量限制默认值为20，即配置的ip地址、ip地址范围或ip地址cidr的总数默认限制20
  address_group.ip_version
    integer    功能说明：IP地址组ip版本
    取值范围：4, 表示ipv4地址组；6, 表示ipv6地址组
  address_group.created_at
    string    功能说明：地址组创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss；系统自动生成
  address_group.updated_at
    string    功能描述：地址组最近一次更新资源的时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss；系统自动生成
  address_group.tenant_id
    string    功能说明：资源所属项目ID
  address_group.enterprise_project_id
    string    功能说明：企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  address_group.tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  address_group.tags.[N].value
    string    功能说明：标签值
  address_group.status
    string    功能说明：地址组状态
    取值范围：
          NORMAL：正常
          UPDATING：更新中
          UPDATE_FAILED：更新失败
    默认值：NORMAL
    约束：当地址组处于UPDATING（更新中）状态时，不允许再次更新
  address_group.status_message
    string    功能说明：地址组状态详情信息
  address_group.ip_extra_set.[N].ip
    string    功能说明：单个IP地址、IP地址范围或ip地址网段，支持IPv4、IPv6
  address_group.ip_extra_set.[N].remarks
    string    功能说明：IP的备注信息
    取值范围：0-255个字符，不能包含“<”和“>”。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "address_group": {
    "created_at": "2019-06-28T02:06:38.000+00:00",
    "description": "test",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "id": "dd18a501-fcd5-4adc-acfe-b0e2384baf08",
    "ip_extra_set": [
      {
        "ip": "192.168.5.0/24"
      },
      {
        "ip": "192.168.3.20-192.168.3.100"
      },
      {
        "ip": "192.168.3.40"
      },
      {
        "ip": "192.168.3.2"
      }
    ],
    "ip_set": [
      "192.168.5.0/24",
      "192.168.3.20-192.168.3.100",
      "192.168.3.40",
      "192.168.3.2"
    ],
    "ip_version": 4,
    "max_capacity": 20,
    "name": "AutoTester746010.580123789",
    "status": "NORMAL",
    "status_message": "",
    "tenant_id": "b2782e6708b8475c993e6064bc456bf8",
    "updated_at": "2019-06-28T02:06:38.000+00:00"
  },
  "request_id": "f568db7a-2675-4271-8747-3e3f1c6381ba"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
