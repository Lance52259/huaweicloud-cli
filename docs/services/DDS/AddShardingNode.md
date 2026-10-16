# AddShardingNode

扩容指定集群实例的节点数量。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/enlarge`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --num
    required    string    body    一个集群实例下，最多支持16个mongos节点和16个shard组。
  --spec_code
    required    string    body    资源规格编码。
  --type
    required    string    body    待扩容的对象类型。
    - 扩容mongos节点时，取值为“mongos”。
    - 扩容shard组时，取值为“shard”。
  --is_auto_pay
    optional    boolean    body    扩容包年包月实例的节点数量时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    - true，表示自动从账户中支付。
    - false，表示手动从账户中支付，默认为该方式。
  --volume.size
    optional    string    body    指定新增的所有shard组的磁盘容量。取值范围：10GB~2000GB。
```

## 请求示例

1. 执行 `hcloud DDS AddShardingNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS AddShardingNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_auto_pay": true,
    "num": "value",
    "spec_code": "value",
    "type": "value",
    "volume": {
      "size": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS AddShardingNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  order_id
    string    订单ID，仅扩容包年包月实例的节点数量时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
