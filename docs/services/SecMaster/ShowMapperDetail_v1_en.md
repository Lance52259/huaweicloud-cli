# ShowMapperDetail

This API is used to query mapping details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/mappers/{{mapper_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --mapper_id
    required    string    path    Classification ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowMapperDetail/v1 --cli-profile=profileName --project_id=value --mapper_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code.
    **Range**
    N/A
  message
    string    **Definition**
    Error description.
    **Range**
    N/A
  data.id
    string    Mapping ID.
  data.name
    string    Name.
  data.project_id
    string    Mapping ID.
  data.workspace_id
    string    Mapping ID.
  data.dataclass_id
    string    Mapping ID.
  data.dataclass_name
    string    Data class name.
  data.mapper_type_id
    string    Mapping ID.
  data.mapping_id
    string    Mapping ID.
  data.mapping_info.id
    string    Mapping ID.
  data.mapping_info.name
    string    Name.
  data.mapping_info.project_id
    string    Mapping ID.
  data.mapping_info.workspace_id
    string    Mapping ID.
  data.mapping_info.dataclass_id
    string    Mapping ID.
  data.mapping_info.dataclass_name
    string    Data class name.
  data.mapping_info.classifier_id
    string    Associated classification ID.
  data.mapping_info.status
    string    Status.
  data.mapping_info.complete_degree
    string    Progress.
  data.mapping_info.instance_num
    string    The number of associated instances.
  data.mapping_info.built_in
    string    Whether the data is built-in.
  data.mapping_info.data_source
    string    Data source.
  data.mapping_info.description
    string    Description.
  data.mapping_info.update_time
    string    Update time.
  data.mapping_info.create_time
    string    Creation time.
  data.mapping_info.creator_id
    string    Creator ID.
  data.mapping_info.creator_name
    string    Creator name.
  data.mapping_info.modifier_id
    string    Modifier ID.
  data.mapping_info.modifier_name
    string    Modifier name.
  data.create_time
    string    Creation time.
  data.creator_id
    string    Creator ID.
  data.creator_name
    string    Creator name.
  data.update_time
    string    Update time.
  data.modifier_id
    string    Modifier ID.
  data.modifier_name
    string    Modifier name.
  data.mapper_field_list.[N].id
    string    Mapping ID.
  data.mapper_field_list.[N].project_id
    string    Mapping ID.
  data.mapper_field_list.[N].workspace_id
    string    Mapping ID.
  data.mapper_field_list.[N].dataclass_id
    string    Mapping ID.
  data.mapper_field_list.[N].mapping_id
    string    Mapping ID.
  data.mapper_field_list.[N].mapper_id
    string    Mapping ID.
  data.mapper_field_list.[N].default_value
    string    **Default Value**
  data.mapper_field_list.[N].target_key
    string    Target field.
  data.mapper_field_list.[N].expression
    string    Expression.
  data.mapper_field_list.[N].create_time
    string    Creation time.
  data.mapper_field_list.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2026-01-07T18:12:34.000Z+0800",
    "creator_id": "system",
    "creator_name": "system",
    "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
    "dataclass_name": "",
    "id": "189c553c-9681-3566-b5fa-ac2df03185ea",
    "mapper_field_list": [
      {
        "create_time": "2026-01-07T18:12:34.000Z+0800",
        "default_value": "",
        "expression": "{\"transformer\":{\"value\":\"msg.projectId\",\"is_context\":true}}",
        "id": "04afa59f-4466-3ffc-ac45-15f8b6726875",
        "mapper_id": "189c553c-9681-3566-b5fa-ac2df03185ea",
        "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
        "target_key": "data_source.project_id",
        "update_time": "2026-01-07T18:12:34.000Z+0800"
      },
      {
        "create_time": "2026-01-07T18:12:34.000Z+0800",
        "default_value": "",
        "expression": "{\"transformer\":{\"value\":\"Server\",\"is_context\":false}}",
        "id": "06f369b1-78be-3db1-844e-e51c94f56eeb",
        "mapper_id": "189c553c-9681-3566-b5fa-ac2df03185ea",
        "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
        "target_key": "defense_type",
        "update_time": "2026-01-07T18:12:34.000Z+0800"
      }
    ],
    "mapper_type_id": "374f3ad071de46ced7873496cb67ad57",
    "mapping_id": "6322b307-5a82-3287-a975-03b620408987",
    "mapping_info": {
      "built_in": "true",
      "classifier_id": "e623c65d-a4ed-3491-beaa-41e81d48023c",
      "complete_degree": "111",
      "create_time": "2026-01-07T18:12:34.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "data_source": "",
      "dataclass_id": "870692ea-a6b3-3fdd-afc1-84f97aa6b078",
      "dataclass_name": "Alert",
      "description": "mapping_desc",
      "id": "6322b307-5a82-3287-a975-03b620408987",
      "instance_num": "",
      "modifier_id": "",
      "modifier_name": "",
      "name": "mapping_name",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "status": "ENABLED",
      "update_time": "2026-01-07T18:12:34.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    },
    "modifier_id": "",
    "modifier_name": "",
    "name": "File Escape Attack",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "update_time": "2026-01-07T18:12:34.000Z+0800",
    "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
  },
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
