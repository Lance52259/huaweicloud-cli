# ShowDisasterRecoverySettings

查询实例容灾切换的故障节点比例。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/disaster-recovery/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    string    query    **参数解释：**
    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    查询个数上限值。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~50。
    **默认取值：**
    50。不传该参数时，默认查询前50条信息。
  --offset
    optional    integer    query    **参数解释：**
    索引位置，偏移量。
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）。
    **约束限制：**
    取值必须为数字，不能为负数。
    **取值范围：**
    非负整数。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowDisasterRecoverySettings --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  disaster_recovery_settings.[N].instance_id
    string    **参数解释：**
    实例ID，可以调用“查询实例列表”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **取值范围：**
    不涉及。
  disaster_recovery_settings.[N].switchover_ratio
    integer    **参数解释：**
    容灾切换的故障节点比例。
    **取值范围：**
    - 50
    - 60
    - 70
    - 80
    - 90
    - 100
  disaster_recovery_settings.[N].sync_delay
    integer    **参数解释：**
    容灾实例数据同步时延，单位s。备实例和主实例同步时延超过该值时，不进行容灾倒换。默认不判断时延。
    **取值范围：**
    不涉及。
  total_count
    integer    **参数解释：**
    参数修改历史记录总条数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disaster_recovery_settings": [
    {
      "instance_id": "d74162b942604190b991d1c39772a66ain06",
      "switchover_ratio": 50
    },
    {
      "instance_id": "e74162b942604190b991d1c39772a66ain06",
      "switchover_ratio": 100,
      "sync_delay": 10
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
