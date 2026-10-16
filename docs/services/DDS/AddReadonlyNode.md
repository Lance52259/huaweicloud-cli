# AddReadonlyNode

DDS副本集实例新增只读节点。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/readonly-node`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --num
    required    integer    body    **参数解释：**
    待新增只读节点个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 5]。
    **默认取值：**
    不涉及。
  --spec_code
    required    string    body    **参数解释：** 资源规格编码。获取方法请参见查询数据库规格中参数的值。示例：dds.mongodb.c6.large.4.rr。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
  --availability_zone
    optional    string    body    **参数解释：**
    新增只读节点的可用区ID。可根据“查询实例列表和详情”接口响应参数获取。
    **约束限制：**
    该参数仅对多可用区部署的实例生效。仅支持传入一个可用区且必须属于当前实例的多个可用区内的其中一个。
    **取值范围：**
    不涉及。
    **默认取值：**
    若不传此参数，新增的只读节点将相对均匀分布在主备节点所在可用区。
  --delay
    optional    integer    body    **参数解释：**
    同步延迟时间。
    **约束限制：**
    集群不支持设置。
    **取值范围：**
    0~1200秒。
    **默认取值：**
    不涉及。
  --group_id
    optional    string    body    **参数解释：**
    目标Shard组ID。集群实例添加只读节点时传入目标Shard组ID。
    **约束限制：**
    副本集实例不支持设置。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --is_auto_pay
    optional    boolean    body    **参数解释：**
    新增包年包月实例的只读节点时可指定，表示是否自动从账户中支付，此字段不影响自动续订的支付方式。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true，表示自动从账户中支付。
    - false，表示手动从账户中支付，默认为该方式。
    **默认取值：**
    false。
```

## 请求示例

1. 执行 `hcloud DDS AddReadonlyNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS AddReadonlyNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zone": "value",
    "delay": 1,
    "group_id": "value",
    "is_auto_pay": true,
    "num": 1,
    "spec_code": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS AddReadonlyNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释：**
    任务ID，仅按需实例返回该参数。
    **取值范围：**
    不涉及。
  order_id
    string    **参数解释：**
    订单ID，仅扩容包年包月实例的节点数量时返回该参数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "4008c8914b624785a02ab7966d4d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
