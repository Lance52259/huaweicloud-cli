# NeutronListRouters

查询提交请求的租户有权限操作的所有路由器信息，单次查询最多返回2000条数据，超过2000后会返回分页标记。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/routers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --admin_state_up
    optional    boolean    query    按照路由器的管理状态过滤查询，取值范围：true or false
  --id
    optional    string    query    按照路由器的ID过滤查询
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --status
    optional    string    query    按照路由器的状态过滤查询，取值范围：ACTIVE， DOWN，ERROR
  --tenant_id
    optional    string    query    按照路由器所属的项目ID过滤查询
```

## 请求示例

1. 执行 `hcloud VPC NeutronListRouters/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronListRouters/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "admin_state_up": true,
    "id": "value",
    "limit": 1,
    "marker": "value",
    "status": "value",
    "tenant_id": "value"
  }
}
```

```bash
hcloud VPC NeutronListRouters/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  routers.[N].admin_state_up
    boolean    功能说明：资源的管理状态。只支持true。
    取值范围：true、false
    约束：只支持true
  routers.[N].external_gateway_info.enable_snat
    boolean    功能说明：是否启用SNAT
    取值范围：true、false；默认为false。
  routers.[N].external_gateway_info.network_id
    string    外部网络的ID。
  routers.[N].id
    string    路由器ID
  routers.[N].name
    string    功能说明：路由器的名称
    取值范围：0-64个字符，仅支持数字、字母、中文、_(下划线)、-（中划线）、.（点）。
    约束：如果name非空，则name不能重复。
  routers.[N].routes.[N].destination
    string    功能说明：路由目的地
    取值范围：IP地址段
    约束：仅支持配置默认路由，且其取值只能是0.0.0.0/0
  routers.[N].routes.[N].nexthop
    string    功能说明：路由下一跳IP地址
    取值范围：ipv4地址格式
    约束：nexthop仅支持所关联的子网范围内IP地址
  routers.[N].status
    string    功能说明：路由器的状态
    取值范围：ACTIVE， DOWN，ERROR
  routers.[N].tenant_id
    string    项目ID
  routers.[N].project_id
    string    项目ID
  routers.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  routers.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  routers_links.[N].href
    string    API链接
  routers_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "routers": [
    {
      "admin_state_up": true,
      "created_at": "2018-01-01T00:00:00",
      "external_gateway_info": {
        "enable_snat": false,
        "network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975"
      },
      "id": "04917194-0a9e-4bb6-893b-bd152c0d4072",
      "name": "vpc-zzz",
      "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "routes": [],
      "status": "ACTIVE",
      "tenant_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "updated_at": "2018-01-01T00:00:00"
    },
    {
      "admin_state_up": true,
      "created_at": "2019-02-26T05:05:56",
      "external_gateway_info": {
        "enable_snat": false,
        "network_id": "0a2228f2-7f8a-45f1-8e09-9039e1d09975"
      },
      "id": "15c28d86-d2ba-4809-9ecc-c415bb62739a",
      "name": "vpc-0226",
      "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "routes": [
        {
          "destination": "0.0.0.0/0",
          "nexthop": "192.168.0.218"
        }
      ],
      "status": "ACTIVE",
      "tenant_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "updated_at": "2019-02-26T05:05:57"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
