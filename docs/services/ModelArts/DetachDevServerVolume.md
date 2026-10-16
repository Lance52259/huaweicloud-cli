# DetachDevServerVolume

Lite Server服务器卸载磁盘接口用于从Lite Server服务器上卸载已挂载的磁盘。该接口适用于以下场景：当用户需要释放存储资源或重新分配磁盘时，可以通过此接口卸载指定的磁盘。使用该接口的前提条件是Lite Server服务器已创建且处于运行状态、或者停止状态，用户具有卸载磁盘的权限，且指定的磁盘已挂载到服务器上。卸载操作完成后，磁盘将从Lite Server服务器上成功卸载，用户可以将其挂载到其他服务器或进行其他操作。若Lite Server服务器不存在、指定的磁盘未挂载到服务器上，或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/dev-servers/{{id}}/detachvolume/{{volume_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Lite Server实例ID。
    **约束限制**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --volume_id
    required    string    path    **参数解释**：要卸载的磁盘ID。
    **约束限制**：[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts DetachDevServerVolume --cli-profile=profileName --project_id=value --id=value --volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    **参数解释**：操作ID。
    **取值范围**：长度为[8,36]个字符。
  operation_status
    string    **参数解释**：操作状态。
    **取值范围**：长度为[8,36]个字符。
  operation_type
    string    **参数解释**：操作类型。
    **取值范围**：长度为[8,36]个字符。
  operation_error.code
    string    **参数解释**：错误编码。
    **取值范围**：长度为[8,36]个字符。
  operation_error.message
    string    **参数解释**：错误信息。
    **取值范围**：长度为[2,512]个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"operation_id\": \"UUID\",\n    \"operation_status\": \"running\",\n    \"operation_type\": \"node_detach_volume\",\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
