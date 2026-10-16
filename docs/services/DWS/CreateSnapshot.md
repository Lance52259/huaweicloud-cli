# CreateSnapshot

该接口用于为指定集群创建快照。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --snapshot.cluster_id
    required    string    body    **参数解释**：
    指定创建快照的集群ID。
    **取值范围**：
    不涉及。
  --snapshot.name
    required    string    body    **参数解释**：
    快照名称。要求唯一性且必须以字母开头，不区分大小写，可以包含字母、数字、中划线或者下划线，不能包含其他的特殊字符，长度为4～64个字符。
    **取值范围**：
    不涉及。
  --snapshot.description
    optional    string    body    **参数解释**：
    快照描述，若不指定，描述为空。快照描述的字符长度不能超过256个字符，且不支持特殊字符!<>'=&"。
    **取值范围**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS CreateSnapshot --cli-profile=profileName --project_id=value --snapshot.cluster_id=value --snapshot.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snapshot.id
    string    **参数解释**：
    快照ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snapshot": {
    "id": "2a4d0f86-67cd-408a-8b66-017454fb7793"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
