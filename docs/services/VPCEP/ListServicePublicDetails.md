# ListServicePublicDetails

查询公共终端节点服务的列表，公共终端节点服务是所有用户可见且可连接的终端节点服务，
由运维人员创建，用户可直接使用，但无权创建。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vpc-endpoint-services/public`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --endpoint_service_name
    optional    string    query    公共终端节点服务的名称，支持大小写以及模糊匹配。
  --id
    optional    string    query    公共终端节点服务的ID，唯一标识。
  --limit
    optional    integer    query    查询返回公共的终端节点服务数量限制，即每页返回的个数。
    取值范围：0~1000，取值一般为10，20或者50，默认为10。
  --offset
    optional    integer    query    偏移量。
    偏移量为一个大于0小于终端节点服务总个数的整数，
    表示从偏移量后面的终端节点服务开始查询。
  --sort_dir
    optional    string    query    查询结果中终端节点服务列表的排序方式，取值为：
     - desc：降序排序
     - asc：升序排序
    默认值为desc。
  --sort_key
    optional    string    query    查询结果中终端节点服务列表的排序字段，取值为：
     - create_at：终端节点服务的创建时间
     - update_at：终端节点服务的更新时间
    默认值为create_at。
```

## 请求示例

1. 执行 `hcloud VPCEP ListServicePublicDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP ListServicePublicDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "endpoint_service_name": "value",
    "id": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud VPCEP ListServicePublicDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  endpoint_services.[N].id
    string    公共终端节点服务的ID，唯一标识。
  endpoint_services.[N].owner
    string    终端节点服务的所有者。
  endpoint_services.[N].service_name
    string    公共终端节点服务的名称。
  endpoint_services.[N].service_type
    string    终端节点服务类型。
     - gateway：由运维人员配置。用户无需创建，可直接使用。
     - interface：包括运维人员配置的云服务和用户自己创建的私有服务。
    其中，运维人员配置的云服务无需创建，
    用户可直接使用。
    您可以通过创建终端节点创建访问Gateway和Interface类型终端节点服务的终端节点。
  endpoint_services.[N].created_at
    string    终端节点服务的创建时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  endpoint_services.[N].is_charge
    boolean    连接该终端节点服务的终端节点是否计费。
     - true：计费
     - false：不计费
  endpoint_services.[N].enable_policy
    boolean    是否允许自定义终端节点策略。
     - false：不支持设置终端节点策略
     - true：支持设置终端节点策略
    默认为false
  total_count
    integer    满足查询条件的公共终端节点服务总条数，不受分页（即limit、offset参数）影响。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoint_services": [
    {
      "created_at": "2018-09-10T13:13:23Z",
      "id": "b0e22f6f-26f4-461c-b140-d873464d4fa0",
      "is_charge": "true",
      "owner": "example",
      "service_name": "test123",
      "service_type": "interface"
    },
    {
      "created_at": "2019-03-28T09:30:27Z",
      "id": "26391a76-546b-42a9-b2fc-496ec68c0e4d",
      "is_charge": "true",
      "owner": "example",
      "service_name": "OBS",
      "service_type": "gateway"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
