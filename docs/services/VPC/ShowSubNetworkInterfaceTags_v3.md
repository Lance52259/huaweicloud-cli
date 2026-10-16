# ShowSubNetworkInterfaceTags

查询指定辅助弹性网卡实例的标签信息。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/sub-network-interfaces/{{sub_network_interface_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sub_network_interface_id
    required    string    path    **参数解释**：
    辅助弹性网卡唯一标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud VPC ShowSubNetworkInterfaceTags/v3 --cli-profile=profileName --project_id=value --sub_network_interface_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  tags.[N].value
    string    功能说明：标签值
  request_id
    string    请求ID
  sys_tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  sys_tags.[N].value
    string    功能说明：标签值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "b32536c0-4c11-4d52-2205-0661e4517ac8",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
