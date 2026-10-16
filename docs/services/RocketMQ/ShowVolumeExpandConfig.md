# ShowVolumeExpandConfig

查询磁盘自动扩容配置，包括磁盘自动扩容是否开启，以及开启后的扩容阈值、扩容步长、扩容上限信息。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/auto-volume-expand`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RocketMQ ShowVolumeExpandConfig --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auto_volume_expand_enable
    boolean    **参数解释**：
    是否开启磁盘自动扩容。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。
    - false：关闭。
    **默认取值**：
    不涉及。
  expand_threshold
    integer    **参数解释**：
    触发磁盘自动扩容的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    20%-80%。
    **默认取值**：
    不涉及。
  max_volume_size
    integer    **参数解释**：
    磁盘自动扩容的上限值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  expand_increment
    integer    **参数解释**：
    每次磁盘自动扩容的比例。
    **约束限制**：
    不涉及。
    **取值范围**：
    10%-100%。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auto_volume_expand_enable": true,
  "expand_increment": 10,
  "expand_threshold": 80,
  "max_volume_size": 1000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
