# ListInstanceModelGroups

根据 Agent 实例 ID 查询其关联的所有模型分组，按优先级升序排列，支持分页。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/instances/{{instance_id}}/model-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    Agent 实例 ID
  --limit
    optional    integer    query    每页条数
  --offset
    optional    integer    query    偏移量，从0开始
```

## 请求示例

```bash
hcloud Workspace ListInstanceModelGroups --cli-profile=profileName --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].group_id
    string    模型分组 ID
  items.[N].group_name
    string    模型分组名称
  items.[N].default_model_id
    string    分组内默认模型 ID，未设置时为空
  items.[N].priority
    integer    分组优先级（数值越小优先级越高）
  items.[N].update_time
    string    模型分组更新时间
  items.[N].providers.[N].id
    string    供应商配置主键 ID
  items.[N].providers.[N].provider_id
    string    供应商标识
  items.[N].providers.[N].name
    string    供应商名称
  items.[N].providers.[N].provider_type
    string    供应商类型
  items.[N].providers.[N].update_time
    string    供应商更新时间
  items.[N].providers.[N].api_base_url
    string    供应商 API 地址
  items.[N].providers.[N].custom_config.model_list_api
    string    模型列表接口地址，用于查询供应商远程模型。
  items.[N].providers.[N].custom_config.auth_header
    string    认证请求头名称。
  items.[N].providers.[N].custom_config.auth_prefix
    string    认证前缀（如Bearer）。
  items.[N].providers.[N].custom_config.model_id_field
    string    供应商模型列表中模型ID字段名。
  items.[N].providers.[N].custom_config.model_name_field
    string    供应商模型列表中模型名称字段名。
  items.[N].providers.[N].custom_config.headers.{*}
    string    自定义HTTP请求头，调用供应商API时附加。
  items.[N].providers.[N].models.[N].id
    string    模型 ID（业务主键）。
  items.[N].providers.[N].models.[N].name
    string    模型名称。
  items.[N].providers.[N].models.[N].provider_model_id
    string    供应商侧模型 ID。
  items.[N].providers.[N].models.[N].input.[N]
    array<string>    输入类型数组。
  items.[N].providers.[N].models.[N].reasoning
    boolean    是否支持推理。
  items.[N].providers.[N].models.[N].update_time
    string    模型更新时间。
  items.[N].providers.[N].models.[N].context_window
    integer    上下文窗口。
  items.[N].providers.[N].models.[N].max_tokens
    integer    最大输出 token 数。
  items.[N].providers.[N].models.[N].type
    string    纳管类型（BACKEND_MANAGE后台管理/CUSTOM自定义）,业务下发的都是BACKEND_MANAGE。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "default_model_id": "model-uuid-001",
      "group_id": "group-uuid-001",
      "group_name": "文本摘要模型组",
      "priority": 1,
      "providers": [
        {
          "api_base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
          "id": "provider-config-001",
          "models": [
            {
              "context_window": 128000,
              "id": "model-uuid-001",
              "input": [
                "text",
                "image"
              ],
              "max_tokens": 4096,
              "name": "Qwen3-VL-Plus",
              "provider_model_id": "qwen3-vl-plus:free",
              "reasoning": true,
              "update_time": "2026-05-12T10:00:00Z"
            }
          ],
          "name": "华为云MAAS",
          "provider_id": "hw_maas",
          "provider_type": "hw_maas",
          "update_time": "2026-05-12T10:00:00Z"
        }
      ],
      "update_time": "2026-05-12T10:00:00Z"
    },
    {
      "default_model_id": "",
      "group_id": "group-uuid-002",
      "group_name": "代码生成模型组",
      "priority": 2,
      "providers": [],
      "update_time": "2026-05-12T11:00:00Z"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
