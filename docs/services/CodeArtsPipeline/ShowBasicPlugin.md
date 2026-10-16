# ShowBasicPlugin

查询基础插件详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v3/{{domain_id}}/extension/detail`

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
    required    string    query    版本
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowBasicPlugin --cli-profile=profileName --domain_id=value --plugin_name=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "Test",
  "description": "",
  "execution": {
    "sha256": "4fa52dab3fb72847e4da5f00295a96fce8892f301d384efe9b776aa1731ba8f0",
    "target": "Shell",
    "type": "scripts/test.sh"
  },
  "friendly_name": "基础插件-CTS2",
  "inputs": [
    {
      "default_value": "",
      "description": "Sample String",
      "extend_prop": {
        "api_options": null,
        "api_type": null,
        "disabled_conditions": null,
        "options": null,
        "visible_conditions": null
      },
      "label": "单行输入框",
      "name": "SHELL_PLUGIN",
      "required": true,
      "type": "input",
      "validation": {
        "max_length": null,
        "min_length": null,
        "regex": null,
        "regex_message": null,
        "required_message": null
      }
    }
  ],
  "name": "basic-CTS",
  "outputs": [
    {
      "description": "记录问题个数",
      "name": "problem",
      "type": "output"
    }
  ],
  "type": "Task",
  "version": "2.3.5",
  "version_description": "执行Shell命令"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
