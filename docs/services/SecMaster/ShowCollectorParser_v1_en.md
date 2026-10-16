# ShowCollectorParser

This API is used to query collection parser details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers/{{parser_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --parser_id
    required    string    path    Parser ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowCollectorParser/v1 --cli-profile=profileName --project_id=value --parser_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  channel_refer_count
    integer    Numerical value.
  description
    string    Description.
  modules.[N]
    array<string>    Description.
  parser_id
    string    UUID
  title
    string    Related title.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "channel_refer_count": 0,
  "description": "euleros parser",
  "modules": [
    {
      "children": [],
      "fields": [
        {
          "name": "match",
          "other": "null",
          "template_field_id": "fee0e54e-65ac-416e-a0eb-16d3eadff23d",
          "type": "hash",
          "value": "{\"message\":\"\u003c\\\\d+\u003e%{SYSLOGTIMESTAMP:[logtime]} %{GREEDYDATA:[hostname]} %{GREEDYDATA:[logtype]}(?:\\\\[%{POSINT:[count]}\\\\])?: %{GREEDYDATA:[description]}\"}"
        }
      ],
      "module_id": "3e79767c-124a-4707-82bd-bcef3d344fd7",
      "name": "grok",
      "template_id": "df481433-c901-4064-9870-df943de28806"
    },
    {
      "children": [],
      "fields": [
        {
          "name": "add_field",
          "other": "null",
          "template_field_id": "c83b8bdc-cab1-47c8-993e-2f9a118059ac",
          "type": "hash",
          "value": "{\"[ops][csvc]\":\"euleros\",\"[ops][source]\":\"euleros_log\",\"[ops][ver]\":\"1.0.1\"}"
        }
      ],
      "module_id": "de4d7361-6a71-442c-b84c-fbc442a2d57f",
      "name": "mutate",
      "template_id": "8ef8bd91-d23e-400a-9cd4-4bad5a725ae6"
    },
    {
      "children": [],
      "fields": [
        {
          "name": "rename",
          "other": "null",
          "template_field_id": "f9c5fb46-671a-4a10-bbda-04cf768a12bc",
          "type": "hash",
          "value": "{\"message\":\"__raw\"}"
        }
      ],
      "module_id": "095697af-5ec9-4915-b299-8f992c990c3b",
      "name": "mutate",
      "template_id": "8ef8bd91-d23e-400a-9cd4-4bad5a725ae6"
    },
    {
      "children": [],
      "fields": [
        {
          "name": "remove_field",
          "other": "null",
          "template_field_id": "47e92a59-be7b-46d9-a054-bad1f2cb6789",
          "type": "array",
          "value": "[\"message\",\"@version\",\"host\"]"
        }
      ],
      "module_id": "bae6f490-adb2-4491-b576-f15811b9a2e5",
      "name": "mutate",
      "template_id": "8ef8bd91-d23e-400a-9cd4-4bad5a725ae6"
    }
  ],
  "parser_id": "7ffae05a-60b2-4d8a-aa99-4268571b3871",
  "title": "euleros parser"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
