# ListInstanceModelGroups

Queries all model groups associated with an agent instance based on the agent instance ID. The model groups are sorted in ascending order by priority and can be displayed on multiple pages.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/ai-agents/instances/{{instance_id}}/model-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --instance_id
    required    string    path    Agent instance ID.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Offset, which starts from **0**.
```

## Examples

```bash
hcloud Workspace ListInstanceModelGroups --cli-profile=profileName --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total quantity.
  items.[N].group_id
    string    Model group ID.
  items.[N].group_name
    string    Model group name.
  items.[N].default_model_id
    string    Default model ID in the group. If this parameter is not set, the value is empty.
  items.[N].priority
    integer    Group priority. A smaller value indicates a higher priority.
  items.[N].update_time
    string    Model group update time.
  items.[N].providers.[N].id
    string    Primary key ID in the provider configuration.
  items.[N].providers.[N].provider_id
    string    Provider ID.
  items.[N].providers.[N].name
    string    Provider name.
  items.[N].providers.[N].provider_type
    string    Provider type.
  items.[N].providers.[N].update_time
    string    Provider update time.
  items.[N].providers.[N].api_base_url
    string    Provider API address.
  items.[N].providers.[N].custom_config.model_list_api
    string    Address of the model list API, which is used to query the provider's remote models.
  items.[N].providers.[N].custom_config.auth_header
    string    Name of the authentication request header.
  items.[N].providers.[N].custom_config.auth_prefix
    string    Authentication prefix (for example, **Bearer**).
  items.[N].providers.[N].custom_config.model_id_field
    string    Field name of the model ID in the provider model list.
  items.[N].providers.[N].custom_config.model_name_field
    string    Field name of the model name in the provider model list.
  items.[N].providers.[N].custom_config.headers.{*}
    string    Customized HTTP request header, which is added when the provider API is called.
  items.[N].providers.[N].models.[N].id
    string    Model ID (service primary key).
  items.[N].providers.[N].models.[N].name
    string    Model name.
  items.[N].providers.[N].models.[N].provider_model_id
    string    Model ID on the provider side.
  items.[N].providers.[N].models.[N].input.[N]
    array<string>    Input type array.
  items.[N].providers.[N].models.[N].reasoning
    boolean    Whether inference is supported.
  items.[N].providers.[N].models.[N].update_time
    string    Time when a model is updated.
  items.[N].providers.[N].models.[N].context_window
    integer    Context window.
  items.[N].providers.[N].models.[N].max_tokens
    integer    Maximum number of output tokens.
  items.[N].providers.[N].models.[N].type
    string    Management type. The value can be **BACKEND_MANAGE** (managed by the backend) or **CUSTOM**. The value for models delivered by the service is **BACKEND_MANAGE**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "default_model_id": "model-uuid-001",
      "group_id": "group-uuid-001",
      "group_name": "Text Summarization Model Group",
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
          "name": "Huawei Cloud MaaS",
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
      "group_name": "Code Generation Model Group",
      "priority": 2,
      "providers": [],
      "update_time": "2026-05-12T11:00:00Z"
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
