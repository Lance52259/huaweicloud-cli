# ExpandInstanceNode

扩容指定集群实例的节点数量。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/enlarge-node`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --num
    required    integer    body    新增加的节点数量。
  --is_auto_pay
    optional    string    body    创建包周期实例时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    - true，表示自动从账户中支付。
    - false，表示手动从账户中支付，默认为该方式。
  --subnet_id
    optional    string    body    扩容的节点所使用的子网的ID。
    - 该参数仅只支持GeminiDB Cassandra数据库实例扩容节点时传入。
    - 所传入的子网ID必须属于实例当前所在的VPC。
    - 不传该参数时，系统会在当前实例所使用的子网中为当前扩容的节点选择一个IP容量较为充足的子网。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ExpandInstanceNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ExpandInstanceNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_auto_pay": "value",
    "num": 1,
    "subnet_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ExpandInstanceNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID，仅按需实例时会返回该参数。
  order_id
    string    订单ID，仅创建包年包月实例时返回该参数。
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
