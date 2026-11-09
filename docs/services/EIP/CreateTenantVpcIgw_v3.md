# CreateTenantVpcIgw

创建虚拟igw

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/geip/vpc-igws`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fields
    optional    array<string>    query    形式为\"fields=id&fields=project_id&...\"，支持字段：id/project_id/vpc_id/created_at/updated_at/name
  --vpc_igw.vpc_id
    required    string    body    vpcid
  --vpc_igw.add_route
    optional    boolean    body    是否添加默认路由
  --vpc_igw.enable_ipv6
    optional    boolean    body    是否使能ipv6
  --vpc_igw.name
    optional    string    body    虚拟IGW的名称
  --vpc_igw.network_id
    optional    string    body    创建VPC IGW的network id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EIP CreateTenantVpcIgw/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP CreateTenantVpcIgw/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vpc_igw": {
      "add_route": true,
      "enable_ipv6": true,
      "name": "ds",
      "network_id": "33866d83-e3eb-4380-b58d-525a47031436",
      "vpc_id": "33866d83-e3eb-4380-b58d-525a47031435"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EIP CreateTenantVpcIgw/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  vpc_igw.id
    string    虚拟IGW的uuid
  vpc_igw.project_id
    string    虚拟IGW的租户id
  vpc_igw.vpc_id
    string    虚拟IGW的vpcid
  vpc_igw.name
    string    虚拟IGW的名称
  vpc_igw.created_at
    string    创建时间
  vpc_igw.updated_at
    string    更新时间
  vpc_igw.network_id
    string    创建IGW使用的VPC具体子网
  vpc_igw.enable_ipv6
    boolean    是否使能IPV6
  request_id
    string    本次请求编号
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "6d81f3f0-1c4a-4fba-aaca-1b9e762125d4",
  "vpc_igw": {
    "created_at": "2021-07-07T13:10:19",
    "enable_ipv6": false,
    "id": "33866d83-e3eb-4380-b58d-525a47031435",
    "name": "ds",
    "network_id": "c88b8567-bd23-4e75-9257-b3052bd51bc2",
    "project_id": "034627a12266434b891d718239c93380",
    "updated_at": "2021-07-07T13:10:19",
    "vpc_id": "c88b8567-bd23-4e75-9257-b3052bd51bc1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
