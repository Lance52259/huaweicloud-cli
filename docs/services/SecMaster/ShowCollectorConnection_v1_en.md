# ShowCollectorConnection

This API is used to query collection connection details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/connections/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowCollectorConnection/v1 --cli-profile=profileName --project_id=value --connection_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  connection_id
    string    UUID
  description
    string    Description.
  fields.[N].field_id
    string    UUID
  fields.[N].name
    string    Tenant name.
  fields.[N].template_field_id
    string    UUID
  fields.[N].type
    string    Data type of value.
  fields.[N].value
    string    Related value.
  module_id
    string    UUID
  name
    string    Tenant name.
  template_id
    string    UUID
  title
    string    Related title.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_id": "c16fb88c-4808-4a2f-86b0-ed03679d53a4",
  "description": "as",
  "fields": [
    {
      "field_id": "84046dd9-988f-4905-b106-a577ea059802",
      "name": "region",
      "template_field_id": "7cb520a6-f79a-411d-811a-060f3c9c1b46",
      "type": "string",
      "value": "asfasfdsafd"
    },
    {
      "field_id": "98242e90-54c7-4c28-b74a-d1e277461862",
      "name": "bucket",
      "template_field_id": "87a05a0e-e2aa-47b4-9b0e-5b2e084b5ee9",
      "type": "string",
      "value": "safdsafdsafd"
    },
    {
      "field_id": "62724440-8c2a-4674-aeed-e6707ebb3613",
      "name": "endpoint",
      "template_field_id": "e614c606-54aa-4c49-a99f-996d1b73a475",
      "type": "string",
      "value": "safafsafdsafsfda"
    }
  ],
  "module_id": "dce585f0-c798-4ef2-a4e6-8c837667c8dc",
  "name": "s3",
  "template_id": "f803edfa-b3b7-4755-843c-91244c8a821b",
  "title": "asfda"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
