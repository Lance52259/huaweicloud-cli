# ListGlobalEips

查询全域弹性公网IP列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eips`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --access_site
    optional    array    query    根据接入点过滤
  --associate_instance_info.instance_id
    optional    array    query    根据绑定实例的ID过滤
  --associate_instance_info.instance_site
    optional    array    query    根据绑定实例所在的站点过滤
  --associate_instance_info.instance_type
    optional    array    query    根据绑定实例的类型过滤
  --associate_instance_info.project_id
    optional    array    query    根据绑定实例所属的项目ID过滤
  --associate_instance_info.public_border_group
    optional    array    query    根据绑定实例所属的边缘信息过滤
  --associate_instance_info.region
    optional    array    query    根据绑定实例所属的局点过滤
  --associate_instance_info.service_id
    optional    array    query    根据绑定实例所属的服务ID过滤
  --associate_instance_info.service_type
    optional    array    query    根据绑定实例的服务类型过滤
  --enterprise_project_id
    optional    array    query    根据企业项目ID过滤
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --freezen
    optional    array    query    根据是否冻结过滤
  --gcb_bandwidth_is_null
    optional    array    query    根据是否绑定骨干带宽过滤
  --geip_pool_name
    optional    array    query    根据全域弹性公网IP池名称过滤
  --id
    optional    array    query    根据资源ID过滤
  --internet_bandwidth_id
    optional    array    query    根据全域公网带宽的ID过滤
  --internet_bandwidth_is_null
    optional    array    query    根据是否绑定全域公网带宽过滤
  --ip_address
    optional    array    query    根据ip地址过滤
  --ip_version
    optional    array    query    根据IP版本过滤
  --ipv6_address
    optional    array    query    根据ipv6地址过滤
  --isp
    optional    array    query    根据运营商线路过滤
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --name
    optional    array    query    根据名称过滤
  --name_like
    optional    string    query    根据名称模糊匹配
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --polluted
    optional    array    query    根据是否污染过滤
  --sort_dir
    optional    array    query    排序的方向，倒序或者正序
  --sort_key
    optional    array    query    按照sort_key指定的字段排序
  --status
    optional    array    query    根据资源状态过滤
  --tags
    optional    array    query    根据标签过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListGlobalEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListGlobalEips --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "access_site": [
      "value1"
    ],
    "associate_instance_info.instance_id": [
      "value1"
    ],
    "associate_instance_info.instance_site": [
      "value1"
    ],
    "associate_instance_info.instance_type": [
      "value1"
    ],
    "associate_instance_info.project_id": [
      "value1"
    ],
    "associate_instance_info.public_border_group": [
      "value1"
    ],
    "associate_instance_info.region": [
      "value1"
    ],
    "associate_instance_info.service_id": [
      "value1"
    ],
    "associate_instance_info.service_type": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "freezen": [
      "value1"
    ],
    "gcb_bandwidth_is_null": [
      "value1"
    ],
    "geip_pool_name": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "internet_bandwidth_id": [
      "value1"
    ],
    "internet_bandwidth_is_null": [
      "value1"
    ],
    "ip_address": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "ipv6_address": [
      "value1"
    ],
    "isp": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "name_like": "value",
    "offset": 1,
    "page_reverse": true,
    "polluted": [
      "value1"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "tags": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  global_eips.[N].id
    string    全域弹性公网IP的ID
  global_eips.[N].name
    string    - 功能说明：全域弹性公网IP名称
    - 取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  global_eips.[N].description
    string    - 功能说明：用户自定义的资源描述
    - 约束：
      - 值的长度最大512字符，由数字、字母、中文、_(下划线)、-（中划线）、.（点）组成。
  global_eips.[N].domain_id
    string    - 租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  global_eips.[N].access_site
    string    接入点信息
  global_eips.[N].geip_pool_name
    string    全域弹性公网IP池子名称
  global_eips.[N].isp
    string    全域弹性公网IP所属线路
  global_eips.[N].ip_version
    integer    - 功能说明：全域弹性公网IP的版本
    - 取值范围：4、6
  global_eips.[N].ip_address
    string    IPv4地址
  global_eips.[N].ipv6_address
    string    IPv6地址
  global_eips.[N].freezen
    boolean    是否冻结
  global_eips.[N].freezen_info
    string    冻结原因
  global_eips.[N].polluted
    boolean    是否污染
  global_eips.[N].status
    string    状态
  global_eips.[N].created_at
    string    创建时间
  global_eips.[N].updated_at
    string    更新时间
  global_eips.[N].internet_bandwidth_info
    string    全域公网带宽信息
  global_eips.[N].internet_bandwidth_info.id
    string    全域公网带宽的ID
  global_eips.[N].internet_bandwidth_info.size
    integer    全域公网带宽大小（出云方向）
  global_eips.[N].global_connection_bandwidth_info
    string    全域互联带宽信息
  global_eips.[N].global_connection_bandwidth_info.gcb_id
    string    骨干带宽的ID
  global_eips.[N].global_connection_bandwidth_info.size
    integer    骨干带宽的大小
  global_eips.[N].global_connection_bandwidth_info.gcb_type
    string    骨干带宽类型（城域、区域和大区）
  global_eips.[N].global_connection_bandwidth_info.admin_state
    string    - 功能说明：骨干带宽状态
    - 取值范围：NORMAL 正常、FREEZED 冻结
  global_eips.[N].global_connection_bandwidth_info.sla_level
    string    - 功能说明：网络服务等级
    - 取值范围：Pt - 铂金，Au - 金牌，Ag - 银牌，Cu - 铜牌
  global_eips.[N].global_connection_bandwidth_info.dscp
    integer    线路质量金银铜对应的DSCP值
  global_eips.[N].associate_instance_info
    string    绑定实例的信息
  global_eips.[N].associate_instance_info.region
    string    region
  global_eips.[N].associate_instance_info.quarkVpcEndpoint
    string    quark后端地址
  global_eips.[N].associate_instance_info.project_id
    string    项目ID，获取项目ID请参见[获取项目ID](https://support.huaweicloud.com/api-vpc/vpc_api_0011.html)
  global_eips.[N].associate_instance_info.instance_type
    string    支持绑定的实例类型
  global_eips.[N].associate_instance_info.instance_id
    string    实例ID
  global_eips.[N].associate_instance_info.service_type
    string    服务类型
  global_eips.[N].associate_instance_info.service_id
    string    服务id
  global_eips.[N].associate_instance_info.public_border_group
    string    - 功能说明：表示中心站点资源或者边缘站点资源
    - 取值范围：center、边缘站点名称
  global_eips.[N].associate_instance_info.instance_site
    string    绑定实例所在的站点
  global_eips.[N].is_pre_paid
    boolean    是否包周期
  global_eips.[N].tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  global_eips.[N].tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  global_eips.[N].sys_tags.[N].key
    string    - 功能说明：标签名称
    - 约束：
      - 创建的预定义标签如果与已有的预定义标签完全相同，则会覆盖已有的预定义标签；若只有“键”相同，“值”不同，则为新创建的预定义标签。
      - 键的长度最大36字符，由英文字母、数字、下划线、中划线、中文字符组成。
      - 单个资源最多可以添加20个标签。
  global_eips.[N].sys_tags.[N].value
    string    - 功能说明：标签值
    - 约束：
      - 值的长度最大43字符，由英文字母、数字、下划线、点、中划线、中文字符组成。
  global_eips.[N].enterprise_project_id
    string    - 企业项目ID。最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。
    - 创建全域弹性公网IP时，给全域弹性公网IP绑定企业项目ID。
    - 不指定该参数时，默认值是 0
    - 关于企业项目ID的获取及企业项目特性的详细信息，请参见[《企业管理用户指南》](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)。
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eips": [
    {
      "access_site": "cn-south-odin",
      "associate_instance_info": null,
      "created_at": "2023-12-11T09:44:44Z",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "freezen": false,
      "freezen_info": null,
      "geip_pool_name": "cn-south-odin",
      "global_connection_bandwidth_info": null,
      "id": "393f69a0-e007-45ee-89f0-872d11620f31",
      "internet_bandwidth_info": {
        "id": "63d8437d-e0b4-4704-967c-1bc74e5926ef",
        "size": 100
      },
      "ip_address": "10.83.68.92",
      "ip_version": 4,
      "ipv6_address": null,
      "is_pre_paid": false,
      "isp": "BGP",
      "name": "geip-f833",
      "polluted": false,
      "status": "idle",
      "tags": [
        {
          "key": "tag1",
          "value": "tom"
        }
      ],
      "updated_at": "2023-12-11T09:44:45Z"
    },
    {
      "access_site": "cn-south-odin",
      "associate_instance_info": {
        "instance_id": "3f1fd413-2e66-4c85-927d-bb23b128b78b",
        "instance_site": "cn-south-odin",
        "instance_type": "ECS",
        "project_id": "cb576f8cf0df40b8bb6cea0a1765c569",
        "public_border_group": "center",
        "region": "cn-southwest-242",
        "service_id": null,
        "service_type": null
      },
      "created_at": "2023-06-28T07:42:52Z",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "freezen": false,
      "freezen_info": null,
      "geip_pool_name": "cn-south-odin",
      "global_connection_bandwidth_info": {
        "admin_state": "normal",
        "dscp": 26,
        "gcb_id": "76a7b5c4-bb1f-4a25-afa4-d389176707c0",
        "gcb_type": "Region",
        "size": 300,
        "sla_level": "Au"
      },
      "id": "3f706cda-46f9-44b9-ac69-57013c912e62",
      "internet_bandwidth_info": {
        "id": "ba2edc2b-84c4-4df6-8900-6e6d0df4189e",
        "size": 10
      },
      "ip_address": "10.83.68.160",
      "ip_version": 4,
      "ipv6_address": null,
      "is_pre_paid": false,
      "isp": "BGP",
      "name": "AA-0002",
      "polluted": false,
      "status": "inuse",
      "tags": [],
      "updated_at": "2023-07-26T09:12:11Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "393f69a0-e007-45ee-89f0-872d11620f31"
  },
  "request_id": "da346cb858ae8d335a6f6b45edbc4836"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
