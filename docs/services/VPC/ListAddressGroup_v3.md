# ListAddressGroup

查询地址组列表，根据过滤条件进行过滤。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/address-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    array<string>    query    地址组描述信息，填写后按照地址组描述信息过滤，支持多描述同时过滤
  --enterprise_project_id
    optional    string    query    功能说明：企业项目ID。可以使用该字段过滤某个企业项目下的IP地址组。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。若需要查询当前用户所有企业项目绑定的IP地址组，请传参all_granted_eps。
  --id
    optional    array<string>    query    地址组唯一标识，填写后接口按照id进行过滤，支持多ID同时过滤
  --ip_version
    optional    integer    query    IP地址组ip版本，当前只支持ipv4，填写后按照ip版本进行过滤
  --limit
    optional    integer    query    功能说明：每页返回的个数
    取值范围：0~2000
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    array<string>    query    地址组名称，填写后按照名称进行过滤，支持多名称同时过滤
```

## 请求示例

1. 执行 `hcloud VPC ListAddressGroup/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListAddressGroup/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "ip_version": 1,
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

```bash
hcloud VPC ListAddressGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  address_groups.[N].id
    string    功能说明：地址组唯一标识
    取值范围：合法UUID的字符串
  address_groups.[N].name
    string    功能说明：地址组名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  address_groups.[N].description
    string    功能说明：地址组描述信息
    取值范围：0-255个字符
    约束：不能包含“<”和“>”。
  address_groups.[N].max_capacity
    integer    功能说明：地址组最大条目数，限制地址组可以包含的地址数量
    取值范围：0-20
    默认值：20
  address_groups.[N].ip_set.[N]
    array<string>    功能说明：地址组可包含地址集
    取值范围：可以是单个ip地址，ip地址范围，ip地址cidr
    约束：当前一个地址组ip_set数量限制默认值为20，即配置的ip地址、ip地址范围或ip地址cidr的总数默认限制20
  address_groups.[N].ip_version
    integer    功能说明：IP地址组ip版本
    取值范围：4, 表示ipv4地址组；6, 表示ipv6地址组
  address_groups.[N].created_at
    string    功能说明：地址组创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss；系统自动生成
  address_groups.[N].updated_at
    string    功能描述：地址组最近一次更新资源的时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss；系统自动生成
  address_groups.[N].tenant_id
    string    功能说明：资源所属项目ID
  address_groups.[N].enterprise_project_id
    string    功能说明：企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  address_groups.[N].tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  address_groups.[N].tags.[N].value
    string    功能说明：标签值
  address_groups.[N].status
    string    功能说明：地址组状态
    取值范围：
          NORMAL：正常
          UPDATING：更新中
          UPDATE_FAILED：更新失败
    默认值：NORMAL
    约束：当地址组处于UPDATING（更新中）状态时，不允许再次更新
  address_groups.[N].status_message
    string    功能说明：地址组状态详情信息
  address_groups.[N].ip_extra_set.[N].ip
    string    功能说明：单个IP地址、IP地址范围或ip地址网段，支持IPv4、IPv6
  address_groups.[N].ip_extra_set.[N].remarks
    string    功能说明：IP的备注信息
    取值范围：0-255个字符，不能包含“<”和“>”。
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
  "address_groups": [
    {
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
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "dd18a501-fcd5-4adc-acfe-b0e2384baf08"
  },
  "request_id": "e51fa17c-3259-4122-afb1-9c03d4ef5408"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
