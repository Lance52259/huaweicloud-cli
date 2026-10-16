# UnbindVport

当您的二层连接已经绑定虚拟IP时，您可以通过调用此接口将虚拟IP与二层连接解绑。

- 云服务：ESW（ESW）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/l2cg/connections/{{connection_id}}/vports/unbind`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    - 参数解释：二层连接的唯一标识。
    - 约束限制：带“-”的UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  --vport.id
    required    string    body    - 参数解释：虚拟IP地址的唯一标识。
    - 约束限制：需保证该ID对应资源是当前租户可操作的。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 请求示例

```bash
hcloud ESW UnbindVport --cli-profile=profileName --project_id=value --connection_id=value --vport.id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
