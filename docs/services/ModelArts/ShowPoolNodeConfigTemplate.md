# ShowPoolNodeConfigTemplate

查询资源池节点自定义配置模板接口用于获取节点配置模板的结构定义与参数规范。该接口适用于以下场景：当需要了解节点自定义配置的模板结构（如参数字段、校验规则、示例值）、验证配置模板是否符合规范或进行配置模板选型时，用户可通过此接口获取模板的元数据（如参数说明、类型限制、依赖关系等）。使用该接口的前提条件是目标配置模板必须已注册至系统且处于可访问状态，调用者需具备模板查看权限，且系统配置管理服务正常运行。查询操作完成后，系统将返回模板的完整定义信息（如参数列表、版本号、更新时间等），且不会对模板内容或节点配置产生影响。若模板未注册、用户权限不足或系统服务异常，接口将返回对应的错误信息（如"404 Not Found"、"403 Forbidden"或"503 Service Unavailable"）。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/pools/{{pool_name}}/node-config-template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：池名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowPoolNodeConfigTemplate --cli-profile=profileName --project_id=value --pool_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：API版本。
    **取值范围**：固定为v2。
  kind
    string    **参数解释**：配置类型。
    **取值范围**：固定为NodeConfigTemplate。
  metadata.name
    string    **参数解释**：节点名称。
    **取值范围**：固定为node-config-template。
  spec.templates.[N].configs
    object    **参数解释**：支持的配置项列表和默认值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiversion": "v2",
  "kind": "NodeConfigTemplate",
  "metadata": {
    "name": "node-config-template"
  },
  "spec": {
    "templates": [
      {
        "configs": {
          "cpu_manager": {
            "mode": "none"
          },
          "drop_cache": {
            "mode": "disable"
          },
          "transparent_hugepage": {
            "mode": "never"
          }
        }
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
