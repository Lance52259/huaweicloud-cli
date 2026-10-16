# ShowPluginTemplate

查询插件模板接口用于获取指定插件模板的详细信息。该接口适用于以下场景：当需要了解特定插件模板的配置、功能或使用方式时，用户可通过此接口查询插件模板的详细信息。使用该接口的前提条件是插件模板已存在且用户具有访问权限。查询操作完成后，用户将获得指定插件模板的详细信息，包括模板的配置参数、功能描述等，便于后续的插件开发或配置管理。若插件模板不存在或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/plugintemplates/{{plugintemplate_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plugintemplate_name
    required    string    path    **参数解释**：插件模板的名称。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - gpu-driver：GPU驱动插件模板信息
    - npu-driver：NPU驱动插件模板信息
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowPluginTemplate --cli-profile=profileName --project_id=value --plugintemplate_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：API版本。
    **取值范围**：可选值如下：
    - v1。
  kind
    string    **参数解释**：资源类型。
    **取值范围**：可选值如下：
    - PluginTemplate：插件模板
  metadata.name
    string    **参数解释**：插件模板的名称。
    **取值范围**：不涉及。
  metadata.annotations.{*}
    string    **参数解释**：插件模板注解，由key/value组成。
  spec.type
    string    **参数解释**：插件模板类型。
    **取值范围**：可选值如下：
    - npu-river：NPU驱动
    - gpu-driver：GPU驱动
  spec.description
    string    **参数解释**：插件模板描述。
    **取值范围**：不涉及。
  spec.versions.{*}.version
    string    **参数解释**：插件模板的版本号。
    **取值范围**：不涉及。
  spec.versions.{*}.creationTimestamp
    string    **参数解释**：创建时间。
    **取值范围**：不涉及。
  spec.versions.{*}.inputs
    object    **参数解释**：插件安装参数。
  spec.versions.{*}.translate
    object    **参数解释**：供界面使用的翻译信息。
  spec.versions.{*}.description
    string    **参数解释**：版本描述信息。
    **取值范围**：不涉及。
  spec.versions.{*}.detail
    string    **参数解释**：版本描述信息。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "kind": "PluginTemplate",
  "metadata": {
    "name": "npu-driver"
  },
  "spec": {
    "description": "npu driver",
    "type": "npuDriver",
    "versions": {}
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50005101",
  "error_msg": "Plugintemplate {name} not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
