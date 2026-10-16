# DeleteSubNetworkInterfaceTag

删除指定辅助弹性网卡资源实例的标签信息
该接口为幂等接口：删除的key不存在报404，key不能为空或者空字符串。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/sub-network-interfaces/{{sub_network_interface_id}}/tags/{{tag_key}}`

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
  --tag_key
    required    string    path    **参数解释**：
    标签键。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud VPC DeleteSubNetworkInterfaceTag/v3 --cli-profile=profileName --project_id=value --sub_network_interface_id=value --tag_key=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
