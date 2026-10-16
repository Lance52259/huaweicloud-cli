# UpdateVolumeExpansionConfig

该接口用于修改磁盘自动扩容配置，包含磁盘自动扩容是否开启、扩容阈值、扩容步长，以及扩容上限的配置。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/auto-volume-expand`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用[查询所有实例列表](ListInstancesDetails.xml)接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --auto_volume_expand_enable
    required    boolean    body    **参数解释**：
    是否开启磁盘自动扩容。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启磁盘自动扩容。
    - false：关闭磁盘自动扩容。
    **默认取值**：
    不涉及。
  --expand_increment
    optional    integer    body    **参数解释**：
    每次磁盘自动扩容的比例。
    **约束限制**：
    不涉及。
    **取值范围**：
    10%-100%。
    **默认取值**：
    不涉及。
  --expand_threshold
    optional    integer    body    **参数解释**：
    触发磁盘自动扩容的阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    20%-80%。
    **默认取值**：
    不涉及。
  --max_volume_size
    optional    integer    body    **参数解释**：
    磁盘自动扩容的上限值。
    **约束限制**：
    - 能被100整除。
    -大于当前实例磁盘容量，且小于节点数*30000。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RabbitMQ UpdateVolumeExpansionConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RabbitMQ UpdateVolumeExpansionConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "auto_volume_expand_enable": true,
    "expand_increment": 1,
    "expand_threshold": 1,
    "max_volume_size": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RabbitMQ UpdateVolumeExpansionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    **参数解释**：
    修改结果。
    **取值范围**：
    success。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"success"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
