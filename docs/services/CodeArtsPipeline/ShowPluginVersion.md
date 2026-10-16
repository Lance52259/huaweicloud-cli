# ShowPluginVersion

查询插件版本详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v1/{{domain_id}}/agent-plugin/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --plugin_name
    required    string    query    插件名
  --version
    optional    string    query    版本
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowPluginVersion --cli-profile=profileName --domain_id=value --plugin_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "display_name": "apie_test222",
  "input_info": [],
  "op_time": "1699358542000",
  "op_user": "devcloud_devcloud_h00485561_01",
  "outputs": [],
  "plugin_attribution": "custom",
  "plugin_composition_type": "multi",
  "plugin_execution": {
    "basic_instance_id": "036d51108a0b48eeb876fb6341ee7615",
    "execution_type": "COMPOSITE",
    "logic_id": "",
    "plugin_name": "apie_test",
    "steps": [
      {
        "name": "执行Shell",
        "task": "official_shell_plugin",
        "variables": {
          "OFFICIAL_SHELL_SCRIPT_INPUT": "env"
        }
      }
    ],
    "version": "0.0.4",
    "workspace_id": "ce8df55870164338a72d7e828a966a2a"
  },
  "plugin_name": "apie_test",
  "runtime_attribution": "agent",
  "unique_id": "036d51108a0b48eeb876fb6341ee7615",
  "version": "0.0.4",
  "version_attribution": "formal",
  "version_description": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
