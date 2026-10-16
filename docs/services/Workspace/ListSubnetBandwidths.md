# ListSubnetBandwidths

查询云办公带宽列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/bandwidths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bandwidth_id
    optional    string    query    云办公带宽id。
  --bandwidth_name
    optional    string    query    云办公带宽名称。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --limit
    optional    integer    query    用于分页查询，返回桌面数量限制。如果不指定，则返回所有符合条件的记录。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --subnet_id
    optional    string    query    子网id。
  --vpc_id
    optional    string    query    vpc id。
```

## 请求示例

1. 执行 `hcloud Workspace ListSubnetBandwidths --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListSubnetBandwidths --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bandwidth_id": "value",
    "bandwidth_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud Workspace ListSubnetBandwidths --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidths.[N].bandwidth_id
    string    云办公带宽id。
  bandwidths.[N].bandwidth_name
    string    云办公带宽名称。
  bandwidths.[N].charge_mode
    string    云办公带宽计费方式。
  bandwidths.[N].size
    integer    云办公带宽大小。
  bandwidths.[N].vpc_id
    string    VPC ID。
  bandwidths.[N].vpc_name
    string    VPC名称。
  bandwidths.[N].subnet_id
    string    子网 ID。
  bandwidths.[N].subnet_name
    string    子网名称。
  bandwidths.[N].enterprise_project_id
    string    企业项目ID。
  bandwidths.[N].created_at
    string    创建时间。
  bandwidths.[N].order_id
    string    订单id。
  bandwidths.[N].status
    string    状态。
    - CREATING：创建中。
    - ACTIVE：使用中。
    - INACTIVE：已停用。
    - UPDATING：更新中。
    - DELETING：删除中。
  bandwidths.[N].control_mode
    string    状态。
    - BLACK：黑名单管控模式。
    - WHITE：白名单管控模式。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidths": [
    {
      "bandwidth_id": "string",
      "bandwidth_name": "string",
      "charge_mode": "string",
      "control_mode": "string",
      "created_at": "string",
      "enterprise_project_id": "string",
      "order_id": "string",
      "size": 0,
      "status": "string",
      "subnet_id": "string",
      "subnet_name": "string",
      "vpc_id": "string",
      "vpc_name": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
