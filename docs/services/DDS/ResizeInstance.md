# ResizeInstance

变更实例的规格。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/resize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --resize.target_spec_code
    required    string    body    **参数解释：**
    变更至新规格的资源规格编码。获取方法请参见查询数据库规格-QueryingDatabaseSpecifications中响应参数“flavors.spec_code”的值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --is_auto_pay
    optional    boolean    body    **参数解释：**
    变更包年包月实例规格时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    **约束限制：**
    对于降低规格场景，该字段无效。
    **取值范围：**
    对于扩大规格场景：
    - true，表示自动从账户中支付。
    - false，表示手动从账户中支付，默认为该方式。
    **默认取值：**
    false。
  --is_force_resize
    optional    boolean    body    **参数解释：**
    标识是否进行强制规格变更操作。
    **约束限制：**
    集群的dds mongos节点和只读节点不支持强制规格变更。
    **取值范围：**
    对于规格变更：
    - true，表示执行强制规格变更。
    - 不传此参数，表示执行正常规格变更。
    **默认取值：**
    不传此参数。
  --resize.target_id
    optional    string    body    **参数解释：**
    待变更规格的节点ID或实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 对于集群实例，变更mongos节点规格时，取值为mongos节点ID；变更单个shard组规格时，取值为shard组ID；批量变更多个shard组规格时，不传该参数；变更config组规格时，取值为config组的ID。
    - 对于副本集实例，取值为相应的实例ID。变更readonly节点规格时，取值为readonly节点ID。
    - 对于单节点实例，取值为相应的实例ID。
    **默认取值：**
    不涉及。
  --resize.target_ids.[N]
    optional    array<string>    body    **参数解释：**
    待变更规格的节点组ID列表，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    - 对于集群实例，变更mongos节点规格时，不传该参数；变更单个shard组规格时，不传该参数；变更config组规格时，不传该参数；批量变更多个shard组规格时，取值为相应的多个shard组ID，最多支持16个shard组批量变更。
    - 对于副本集实例，不传该参数。
    - 对于单节点实例，不传该参数。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --resize.target_type
    optional    string    body    **参数解释：**
    对象类型。
    **约束限制：**
    - 对于集群实例，该参数为必选。变更mongos节点规格时，取值为“mongos”；变更单个shard组规格、或者批量变更多个shard组规格时，取值为“shard”，变更config组规格时，取值为"config"。
    - 对于副本集实例，不传该参数。变更readonly节点规格时,取值为“readonly”。
    - 对于单节点实例，不传该参数。
    **取值范围：**
    - mongos
    - shard
    - config
    - readonly
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DDS ResizeInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ResizeInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_auto_pay": true,
    "is_force_resize": true,
    "resize": {
      "target_id": "value",
      "target_ids": [
        {}
      ],
      "target_spec_code": "value",
      "target_type": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ResizeInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  order_id
    string    订单ID，仅变更包年包月实例的规格时返回该参数。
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
