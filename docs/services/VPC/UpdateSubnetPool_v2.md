# UpdateSubnetPool

更新subnetpool。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/subnetpools/{{subnetpool_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --subnetpool_id
    required    string    path    1、功能说明：待更新的subnetpool的ID
    2、取值范围：标准UUID
    3、约束：N/A
    4、默认值：N/A
    5、权限：N/A
  --subnetpool.address_scope_id
    optional    string    body    分配给subnetpool的地址范围，不支持用户使用
  --subnetpool.default_prefixlen
    optional    integer    body    创建子网时省略了cidr或者prefixlen，分配的前缀的大小
  --subnetpool.default_quota
    optional    integer    body    对于子网来说可以从子网池中可以分配到的前缀空间上的上限。对于IPv4子网池来说，default_quota以/32的单位来衡量；对于IPv6来说，则是以/64的单位来衡量。
  --subnetpool.description
    optional    string    body    可读的资源描述
  --subnetpool.is_default
    optional    boolean    body    subnetpool是否是默认的池
  --subnetpool.max_prefixlen
    optional    integer    body    从subnetpool中分配到的最大前缀大小
  --subnetpool.min_prefixlen
    optional    integer    body    从一个subnet pool中可以分配的最小的前缀。
  --subnetpool.name
    optional    string    body    subnetpool的名称
  --subnetpool.prefixes.[N]
    optional    array<string>    body    分配给子网池的子网前缀的集合。API将相连的前缀合在一起视作一个前缀。每一个子网前缀必须是独一的。
  --subnetpool.revision_number
    optional    integer    body    资源的修改号
```

## 请求示例

1. 执行 `hcloud VPC UpdateSubnetPool/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC UpdateSubnetPool/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "subnetpool": {
      "address_scope_id": "value",
      "default_prefixlen": 1,
      "default_quota": 1,
      "description": "value",
      "is_default": true,
      "max_prefixlen": 1,
      "min_prefixlen": 1,
      "name": "value",
      "prefixes": [
        {}
      ],
      "revision_number": 1
    }
  },
  "path": {
    "subnetpool_id": "value"
  }
}
```

```bash
hcloud VPC UpdateSubnetPool/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnetpool.id
    string    subnetpool的ID
  subnetpool.name
    string    subnetpool的名称
  subnetpool.ip_version
    integer    IP版本，支持IPv4、IPv6
  subnetpool.default_quota
    integer    对于子网来说可以从子网池中可以分配到的前缀空间上的上限。对于IPv4子网池来说，default_quota以/32的单位来衡量；对于IPv6来说，则是以/64的单位来衡量。
  subnetpool.prefixes.[N]
    array<string>    分配给子网池的子网前缀的集合。API将相连的前缀合在一起视作一个前缀。每一个子网前缀必须是独一的。
  subnetpool.min_prefixlen
    integer    从一个subnet pool中可以分配的最小的前缀。
  subnetpool.address_scope_id
    string    分配给subnetpool的地址范围，不支持用户使用
  subnetpool.shared
    boolean    表明网络是否可以分享给所有的项目
  subnetpool.tenant_id
    string    项目ID
  subnetpool.default_prefixlen
    integer    创建子网时省略了cidr或者prefixlen，分配的前缀的大小
  subnetpool.max_prefixlen
    integer    从subnetpool中分配到的最大前缀大小
  subnetpool.description
    string    Subnetpool描述
  subnetpool.is_default
    boolean    subnetpool是否是默认的池
  subnetpool.revision_number
    integer    资源的修改号
  subnetpool.project_id
    string    资源project_id
  subnetpool.created_at
    string    资源创建时间
  subnetpool.updated_at
    string    资源更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnetpool": {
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
    "name": "my-new-subnetpool-name",
    "prefixes": [
      "2001:db8::/63",
      "2001:db8:0:2::/64"
    ],
    "project_id": "9fadcee8aa7c40cdb2114fff7d569c08",
    "revision_number": 2,
    "shared": false,
    "tenant_id": "9fadcee8aa7c40cdb2114fff7d569c08",
    "updated_at": "2018-09-20T02:15:34"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
