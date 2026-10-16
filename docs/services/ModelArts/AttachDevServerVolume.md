# AttachDevServerVolume

Lite Server服务器挂载磁盘接口用于将额外的磁盘挂载到Lite Server服务器上。该接口适用于以下场景：当用户需要扩展Lite Server服务器的存储空间以满足更大的数据存储需求时，可以通过此接口将指定的磁盘挂载到服务器上。使用该接口的前提条件是Lite Server服务器已创建且处于运行状态、或者停止状态，用户具有挂载磁盘的权限，且指定的磁盘已存在且未被其他服务器使用。挂载操作完成后，磁盘将成功挂载到Lite Server服务器上，用户可以访问和使用新增的存储空间。若Lite Server服务器不存在、指定的磁盘不存在或已被使用，或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/{{id}}/attachvolume`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server实例ID。
    **约束限制**：不涉及。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **默认取值**：不涉及。
  --volume_id
    required    string    body    **参数解释**：待挂载磁盘的磁盘ID。
    **约束限制**：不涉及。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts AttachDevServerVolume --cli-profile=profileName --project_id=value --id=value --volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    **参数解释**：操作ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  operation_status
    string    **参数解释**：操作状态。
    **取值范围**：
    - pending 等待处理
    - running 运行中
    - success 成功
    - failed 失败
  operation_type
    string    **参数解释**：操作类型。
    **取值范围**：node_attach_volume
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_id": "b894b879-a3c0-49ee-b5cb-92202b2794e2",
  "operation_status": "pending",
  "operation_type": "node_attach_volume"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
