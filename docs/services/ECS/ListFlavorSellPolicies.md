# ListFlavorSellPolicies

查询规格销售策略。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/flavor-sell-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone_id
    optional    string    query    可用区，需要指定可用区（AZ）
  --flavor_id
    optional    string    query    云服务器的系统规格的ID
  --interruption_policy
    optional    string    query    中断策略。
    
    取值范围：
    
    - immediate：立即释放
    - delay：延迟释放
  --largest_spot_duration_count
    optional    integer    query    查询“竞价实例时长”的个数等于设置值的策略
  --largest_spot_duration_count_gt
    optional    integer    query    查询“竞价实例时长”的个数大于设置值的策略
  --limit
    optional    integer    query    单页面可显示的flavor条数最大值，默认是1000。
  --longest_spot_duration_hours
    optional    integer    query    查询竞价实例时长等于设置值的策略
  --longest_spot_duration_hours_gt
    optional    integer    query    查询竞价实例时长大于设置值的策略
  --marker
    optional    string    query    以单页最后一条flavor的ID作为分页标记。
  --sell_mode
    optional    string    query    计费模式。
    
    key的取值范围：
    
    - postPaid：按需计费实例。
    - prePaid：包年/包月计费实例。
    - spot：竞价实例。
    - ri：预留实例。
  --sell_status
    optional    string    query    云服务器的系统规格销售状态。
    
    取值范围：
    
    - available：正常售卖
    - sellout：售罄
```

## 请求示例

1. 执行 `hcloud ECS ListFlavorSellPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListFlavorSellPolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": "value",
    "flavor_id": "value",
    "interruption_policy": "value",
    "largest_spot_duration_count": 1,
    "largest_spot_duration_count_gt": 1,
    "limit": 1,
    "longest_spot_duration_hours": 1,
    "longest_spot_duration_hours_gt": 1,
    "marker": "value",
    "sell_mode": "value",
    "sell_status": "value"
  }
}
```

```bash
hcloud ECS ListFlavorSellPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    云服务器规格销售策略数量。
  sell_policies.[N].id
    integer    云服务器规格的索引。
  sell_policies.[N].flavor_id
    string    云服务器规格的ID。
  sell_policies.[N].sell_status
    string    云服务器规格的售卖状态。
    
    sellout：售罄。
    available：可用。
  sell_policies.[N].availability_zone_id
    string    云服务器规格的可用区。
  sell_policies.[N].sell_mode
    string    云服务器规格的付费模式。
    
    - postPaid：按需计费实例。
    - prePaid：包年/包月计费实例。
    - spot：竞价实例。
    - ri：预留实例。
  sell_policies.[N].spot_options.longest_spot_duration_hours
    integer    购买的竞价实例时长
  sell_policies.[N].spot_options.largest_spot_duration_count
    integer    购买的“竞价实例时长”的个数。
  sell_policies.[N].spot_options.interruption_policy
    string    竞价实例中断策略。
    
    - immediate：立即释放
    - delay：延迟释放
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "examples": {
    "application/json": {
      "count": 1,
      "sell_policies": {
        "availability_zone_id": "az1-dc1",
        "flavor_id": "s3.small.1",
        "id": 1,
        "sell_mode": "postPaid",
        "spot_options": {
          "interruption_policy": "interruption_policy",
          "largest_spot_duration_count": 2,
          "longest_spot_duration_hours": 1
        }
      }
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
