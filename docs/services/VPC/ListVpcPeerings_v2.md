# ListVpcPeerings

查询提交请求的租户的所有对等连接。根据过滤条件进行过滤。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/vpc/peerings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    按照peering_id过滤查询
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    string    query    功能说明：按照peering_name过查询
    
    取值范围：最大长度不超过64
  --status
    optional    string    query    根据status进行过滤
    
    - PENDING_ACCEPTANCE：等待接受
    - REJECTED：已拒绝。
    - EXPIRED：已过期。
    - DELETED：已删除。
    - ACTIVE：活动的。
  --tenant_id
    optional    string    query    按照项目ID过滤查询
  --vpc_id
    optional    string    query    根据vpc ID过滤查询
```

## 请求示例

1. 执行 `hcloud VPC ListVpcPeerings/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListVpcPeerings/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "status": "value",
    "tenant_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud VPC ListVpcPeerings/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  peerings.[N].id
    string    对等连接ID
  peerings.[N].name
    string    功能说明：对等连接名称
    取值范围：支持1~64个字符
  peerings.[N].status
    string    功能说明：对等连接状态
    取值范围：
    - PENDING_ACCEPTANCE：等待接受
    - REJECTED：已拒绝。
    - EXPIRED：已过期。
    - DELETED：已删除。
    - ACTIVE：活动的。
  peerings.[N].request_vpc_info.vpc_id
    string    对等连接其中一端vpc ID
  peerings.[N].request_vpc_info.tenant_id
    string    对等连接其中一端vpc所属的租户ID
    约束：跨租户VPC创建对等连接时必选
  peerings.[N].accept_vpc_info.vpc_id
    string    对等连接其中一端vpc ID
  peerings.[N].accept_vpc_info.tenant_id
    string    对等连接其中一端vpc所属的租户ID
    约束：跨租户VPC创建对等连接时必选
  peerings.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  peerings.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  peerings.[N].description
    string    对等连接描述
  peerings_links.[N].href
    string    API链接
  peerings_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "peerings": [
    {
      "accept_vpc_info": {
        "tenant_id": "060576782980d5762f9ec014dd2f1148",
        "vpc_id": "b61c74a1-aa59-4316-87d7-6366f7b48872"
      },
      "created_at": "2019-11-22T03:56:14",
      "description": "",
      "id": "195e6366-39b7-42ec-b7ce-4c8102bdfafd",
      "name": "peering-81cf",
      "request_vpc_info": {
        "tenant_id": "060576782980d5762f9ec014dd2f1148",
        "vpc_id": "b2e0f0be-7454-48cf-a833-f46fe224b254"
      },
      "status": "ACTIVE",
      "updated_at": "2019-11-22T03:56:14"
    },
    {
      "accept_vpc_info": {
        "tenant_id": "060576782980d5762f9ec014dd2f1148",
        "vpc_id": "b61c74a1-aa59-4316-87d7-6366f7b48872"
      },
      "created_at": "2019-11-18T07:02:08",
      "description": "",
      "id": "3049c814-1e39-4a74-a263-375c6fb1c12d",
      "name": "peering-28ae",
      "request_vpc_info": {
        "tenant_id": "060576782980d5762f9ec014dd2f1148",
        "vpc_id": "db28e2f1-85c8-4135-a568-cb47e290d70e"
      },
      "status": "ACTIVE",
      "updated_at": "2019-11-18T07:02:08"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
