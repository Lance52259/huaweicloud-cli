# ListTenantVpcIgws

查询指定租户下的虚拟igw列表

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/geip/vpc-igws`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fields
    optional    array<string>    query    形式为\"fields=id&fields=project_id&...\"，支持字段：id/project_id/vpc_id/created_at/updated_at/name
  --id
    optional    string    query    虚拟IGW的uuid
  --limit
    optional    integer    query    每页返回的个数取值范围：0~[2000]，其中2000为局点差异项，具体取值由局点决定
  --marker
    optional    string    query    分页起始点
  --name
    optional    string    query    虚拟igw的名称
  --offset
    optional    integer    query    分页起始点
  --sort_dir
    optional    string    query    排序方向
     取值范围：asc、desc
  --sort_key
    optional    string    query    排序，形式为"sort_key=i2a_id&sort_dir=asc"
     支持字段：id/created_at/updated_at
  --vpc_id
    optional    string    query    虚拟igw所在的vpcid
```

## 请求示例

1. 执行 `hcloud EIP ListTenantVpcIgws/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListTenantVpcIgws/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud EIP ListTenantVpcIgws/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpc_igws.[N].id
    string    虚拟IGW的uuid
  vpc_igws.[N].project_id
    string    虚拟IGW的租户id
  vpc_igws.[N].vpc_id
    string    虚拟IGW的vpcid
  vpc_igws.[N].name
    string    虚拟IGW的名称
  vpc_igws.[N].created_at
    string    创建时间
  vpc_igws.[N].updated_at
    string    更新时间
  vpc_igws.[N].network_id
    string    创建IGW使用的VPC具体子网
  vpc_igws.[N].enable_ipv6
    boolean    是否使能IPV6
  request_id
    string    本次请求编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "6d81f3f0-1c4a-4fba-aaca-1b9e762125d4",
  "vpc_igws": [
    {
      "created_at": "2021-07-07T13:10:19",
      "enable_ipv6": false,
      "id": "33866d83-e3eb-4380-b58d-525a47031435",
      "name": "sd",
      "network_id": "c88b8567-bd23-4e75-9257-b3052bd51bc2",
      "project_id": "034627a12266434b891d718239c93380",
      "updated_at": "2021-07-07T13:10:19",
      "vpc_id": "c88b8567-bd23-4e75-9257-b3052bd51bc1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
