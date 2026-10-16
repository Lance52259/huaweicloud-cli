# ListInstances

获取智能购买组创建的实例信息

- 云服务：CMS（CMS）
- 接口版本：v1
- 请求方式：`GET /v2/{{domain_id}}/auto-launch-groups/{{auto_launch_group_id}}/instances`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --auto_launch_group_id
    required    string    path    智能购买组ID
  --domain_id
    required    string    path    租户域ID
  --limit
    optional    integer    query    查询返回实例数量限制
    取值范围：1-1000。
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的唯一标识
```

## 请求示例

1. 执行 `hcloud CMS ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CMS ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "auto_launch_group_id": "value",
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud CMS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].name
    string    实例名称。
  instances.[N].id
    string    实例ID。
  instances.[N].availability_zone_id
    string    可用区ID
  instances.[N].flavor_id
    string    实例规格
  instances.[N].status
    string    实例状态
  instances.[N].sell_mode
    string    销售模型，枚举值
    spot：竞价实例
    onDemand：按需实例
  page_info.next_marker
    string    返回下一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "availability_zone_id": "az1",
      "flavor_id": "s3.large.2",
      "id": "5bbcc3c4-1da2-4437-a48a-66f15b1b13f9",
      "name": "server1",
      "sell_mode": "onDemand",
      "status": "ACTIVE"
    }
  ],
  "page_info": {
    "next_marker": "616fb98f-46ca-475e-917e-2563e5a8cd19"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
