# CreateSubnetPool

创建subnetpool。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v2.0/subnetpools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --subnetpool.name
    required    string    body    subnetpool的名称
  --subnetpool.prefixes.[N]
    required    array<string>    body    分配给子网池的子网前缀的集合。API将相连的前缀合在一起视作一个前缀。每一个子网前缀必须是独一的。
  --subnetpool.address_scope_id
    optional    string    body    分配给subnetpool的地址范围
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
  --subnetpool.revision_number
    optional    integer    body    资源的修改号
  --subnetpool.shared
    optional    boolean    body    表明网络是否可以分享给所有的项目，只支持管理员使用
  --subnetpool.tenant_id
    optional    string    body    项目ID，只有管理员用户才允许指定非本租户的tenant_id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC CreateSubnetPool/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateSubnetPool/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "subnetpool": {
      "address_scope_id": "string",
      "default_prefixlen": 0,
      "default_quota": 0,
      "description": "description-01",
      "is_default": true,
      "max_prefixlen": 0,
      "min_prefixlen": 0,
      "name": "name-01",
      "prefixes": [
        {}
      ],
      "revision_number": 1,
      "shared": false,
      "tenant_id": "b433fedb577940bfa59abff86482ed1a"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC CreateSubnetPool/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "subnetpool": {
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
    "name": "my-subnet-pool",
    "prefixes": [
      "10.10.0.0/21",
      "192.168.0.0/16"
    ],
    "project_id": "9fadcee8aa7c40cdb2114fff7d569c08",
    "revision_number": 1,
    "shared": false,
    "tenant_id": "9fadcee8aa7c40cdb2114fff7d569c08",
    "updated_at": "2018-09-20T02:15:34"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
