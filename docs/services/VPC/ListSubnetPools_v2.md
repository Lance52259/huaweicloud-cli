# ListSubnetPools

查询subnetpool列表。支持分页查询。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/subnetpools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    string    query    1、功能说明：每页返回的个数
    2、取值范围：0~intmax
    3、约束：N/A
    4、默认值：N/A
    5、权限：N/A
  --marker
    optional    string    query    1、功能说明：分页查询起始的资源ID，为空时为查询第一页
    2、取值范围：已存在的资源ID
    3、约束：N/A
    4、默认值：N/A
    5、权限：N/A
```

## 请求示例

```bash
hcloud VPC ListSubnetPools/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnetpools.[N].id
    string    subnetpool的ID
  subnetpools.[N].name
    string    subnetpool的名称
  subnetpools.[N].ip_version
    integer    IP版本，支持IPv4、IPv6
  subnetpools.[N].default_quota
    integer    对于子网来说可以从子网池中可以分配到的前缀空间上的上限。对于IPv4子网池来说，default_quota以/32的单位来衡量；对于IPv6来说，则是以/64的单位来衡量。
  subnetpools.[N].prefixes.[N]
    array<string>    分配给子网池的子网前缀的集合。API将相连的前缀合在一起视作一个前缀。每一个子网前缀必须是独一的。
  subnetpools.[N].min_prefixlen
    integer    从一个subnet pool中可以分配的最小的前缀。
  subnetpools.[N].address_scope_id
    string    分配给subnetpool的地址范围，不支持用户使用
  subnetpools.[N].shared
    boolean    表明网络是否可以分享给所有的项目
  subnetpools.[N].tenant_id
    string    项目ID
  subnetpools.[N].default_prefixlen
    integer    创建子网时省略了cidr或者prefixlen，分配的前缀的大小
  subnetpools.[N].max_prefixlen
    integer    从subnetpool中分配到的最大前缀大小
  subnetpools.[N].description
    string    Subnetpool描述
  subnetpools.[N].is_default
    boolean    subnetpool是否是默认的池
  subnetpools.[N].revision_number
    integer    资源的修改号
  subnetpools.[N].project_id
    string    资源project_id
  subnetpools.[N].created_at
    string    资源创建时间
  subnetpools.[N].updated_at
    string    资源更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnetpools": [
    {
      "address_scope_id": null,
      "created_at": "2018-09-20T02:15:34",
      "default_prefixlen": 64,
      "default_quota": null,
      "description": "",
      "id": "03f761e6-eee0-43fc-a921-8acf64c14988",
      "ip_version": 6,
      "is_default": false,
      "max_prefixlen": 64,
      "min_prefixlen": 64,
      "name": "my-subnet-pool-ipv6",
      "prefixes": [
        "2001:db8:0:2::/64",
        "2001:db8::/63"
      ],
      "project_id": "9fadcee8aa7c40cdb2114fff7d569c08",
      "revision_number": 2,
      "shared": false,
      "tenant_id": "9fadcee8aa7c40cdb2114fff7d569c08",
      "updated_at": "2018-09-20T02:15:34"
    },
    {
      "address_scope_id": null,
      "created_at": "2018-09-20T02:15:34",
      "default_prefixlen": 25,
      "default_quota": null,
      "description": "",
      "id": "f49a1319-423a-4ee6-ba54-1d95a4f6cc68",
      "ip_version": 4,
      "is_default": false,
      "max_prefixlen": 30,
      "min_prefixlen": 24,
      "name": "my-subnet-pool-ipv4",
      "prefixes": [
        "10.10.0.0/21",
        "192.168.0.0/16"
      ],
      "project_id": "9fadcee8aa7c40cdb2114fff7d569c08",
      "revision_number": 2,
      "shared": false,
      "tenant_id": "9fadcee8aa7c40cdb2114fff7d569c08",
      "updated_at": "2018-09-20T02:15:34"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
