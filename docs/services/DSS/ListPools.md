# ListPools

获取租户申请的专属分布式存储池详情列表，支持过滤查询和分页查询。

- 云服务：DSS（DSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/pools/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    返回结果个数限制。
    
    最小值1，最大值1000，默认为1000。返回的结果中记录数不超过limit值。
  --name
    optional    string    query    专属分布式存储池的名称。
  --offset
    optional    integer    query    分页查询起始地址，必须是正整数或0（页查询偏移量，表示查询该偏移量后面所有的存储池）。
  --status
    optional    string    query    存储池的状态，例如available, deploying和extending。
  --usage
    optional    boolean    query    当usage=true时，返回值带有专属分布式存储池容量信息，默认为false。
```

## 请求示例

1. 执行 `hcloud DSS ListPools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DSS ListPools --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "usage": true
  }
}
```

```bash
hcloud DSS ListPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    专属分布式存储池个数。
  pools.[N].name
    string    专属分布式存储池名称。
  pools.[N].id
    string    专属分布式存储池ID。
  pools.[N].project_id
    string    所属的项目ID。
  pools.[N].capacity
    integer    申请的专属分布式存储池容量，单位GB。
  pools.[N].type
    string    专属分布式存储池的存储类型。
    
    SAS：高IO专属分布式存储池。
    SSD：超高IO专属分布式存储池。
  pools.[N].status
    string    专属分布式存储池的状态，详细信息请参考"[专属分布式存储池状态](https://support.huaweicloud.com/api-dss/dss_02_0023.html)"。
  pools.[N].availability_zone
    string    专属分布式存储池所在AZ。
  pools.[N].created_at
    string    创建时间。
  pools.[N].total_capacity_gb
    integer    总容量。
  pools.[N].used_capacity_gb
    integer    已使用容量。
  pools.[N].provisioned_capacity_gb
    integer    已分配容量。
  pools.[N].max_over_subscription_ratio
    number    超分比。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "pools": [
    {
      "availability_zone": "AZ1",
      "capacity": 1000,
      "created_at": "2014-12-18T15:57:56.299000",
      "id": "c950ee97-587c-4f24-8a74-3367e3da570f",
      "max_over_subscription_ratio": 1,
      "name": "dedicatedStorage01",
      "project_id": "63d910f2705a487ebe4e1c274748d9e1",
      "provisioned_capacity_gb": 700,
      "status": "available",
      "total_capacity_gb": 850,
      "type": "SSD",
      "used_capacity_gb": 300
    },
    {
      "availability_zone": "AZ1",
      "capacity": 1000,
      "created_at": "2014-12-18T15:57:56.299000",
      "id": "6edbc2f4-1507-44f8-ac0d-eed1d2608d38",
      "max_over_subscription_ratio": 1,
      "name": "dedicatedStorage02",
      "project_id": "63d910f2705a487ebe4e1c274748d9e1",
      "provisioned_capacity_gb": 700,
      "status": "available",
      "total_capacity_gb": 850,
      "type": "SSD",
      "used_capacity_gb": 300
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
