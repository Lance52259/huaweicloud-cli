# SetDisasterRecoverySettings

设置实例容灾切换的故障节点比例。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/disaster-recovery/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --disaster_recovery_settings.[N].instance_id
    optional    string    body    **参数解释：**
    实例ID，可以调用“查询实例列表”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --disaster_recovery_settings.[N].switchover_ratio
    optional    integer    body    **参数解释：**
    容灾切换的故障节点比例。
    **约束限制**：
    下限是50，步长是10，最大是100。
    **取值范围：**
    - 50
    - 60
    - 70
    - 80
    - 90
    - 100
    **默认取值：**
    100。
  --disaster_recovery_settings.[N].sync_delay
    optional    integer    body    **参数解释：**
    容灾实例数据同步时延，单位s。备实例和主实例同步时延超过该值时，不进行容灾倒换。默认不判断时延。
    **约束限制：**
    若需指定此参数，最小为10s。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL SetDisasterRecoverySettings --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  successed_instance_ids.[N]
    array<string>    设置容灾切换故障节点比例成功的实例列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "successed_instance_ids": [
    "d74162b942604190b991d1c39772a66ain06",
    "e74162b942604190b991d1c39772a66ain06"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
