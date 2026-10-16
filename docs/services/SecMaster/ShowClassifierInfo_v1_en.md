# ShowClassifierInfo

This API is used to query classification details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/classifiers/{{classifier_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --classifier_id
    required    string    path    Categorical mapping ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowClassifierInfo/v1 --cli-profile=profileName --project_id=value --classifier_id=value --workspace_id=value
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
  data.project_id
    string    Mapping ID.
  data.workspace_id
    string    Mapping ID.
  data.dataclass_id
    string    Mapping ID.
  data.dataclass_name
    string    Data class name.
  data.mapping_id
    string    Mapping ID.
  data.direct_classifier
    string    Direct classification.
  data.direct_classifier_type_id
    string    Mapping ID.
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
  data.classifier_item_list.[N].id
    string    Mapping ID.
  data.classifier_item_list.[N].classifier_id
    string    Mapping ID.
  data.classifier_item_list.[N].classifier_type_id
    string    Mapping ID.
  data.classifier_item_list.[N].mapping_id
    string    Mapping ID.
  data.classifier_item_list.[N].classifier_order
    integer    Classification priority.
  data.classifier_item_list.[N].expression
    string    Expression.
  data.classifier_item_list.[N].create_time
    string    Creation time.
  data.classifier_item_list.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "classifier_item_list": [
      {
        "classifier_order": "0",
        "classifier_type_id": "e573b1ed2979dfe2f85865e4011ba612",
        "create_time": "2026-01-16T21:28:29.000Z+0800",
        "expression": "{\"filter\":{\"logics\":[\"c1\"],\"conditions\":[{\"data\":[\"msg.type.classifier\",\"Equals\",\"Attacker\"],\"name\":\"c1\",\"is_context\":false}]}}",
        "id": "3ef8b8e8-093b-3c08-967e-7fc024944082",
        "update_time": "2026-01-16T21:28:29.000Z+0800"
      },
      {
        "classifier_order": "1",
        "classifier_type_id": "3b822cec3a092c5160717a9628c9ce30",
        "create_time": "2026-01-16T21:28:29.000Z+0800",
        "expression": "{\"filter\":{\"logics\":[\"c1\"],\"conditions\":[{\"data\":[\"msg.type.classifier\",\"Equals\",\"BlackList\"],\"name\":\"c1\",\"is_context\":false}]}}",
        "id": "ff06cee9-5d9b-36a4-800f-48673c0438d4",
        "update_time": "2026-01-16T21:28:29.000Z+0800"
      }
    ],
    "create_time": "2026-01-16T21:28:29.000Z+0800",
    "creator_id": "system",
    "creator_name": "system",
    "dataclass_id": "74ffa242-b515-36d4-8447-f06795a5c511",
    "dataclass_name": "",
    "direct_classifier": "false",
    "direct_classifier_type_id": "",
    "id": "a28f1965-6d85-31a4-8897-65483c80b986",
    "mapping_id": "1338f4e6-4e73-3231-ada8-3cebd8ff1771",
    "mapping_info": {
      "built_in": "true",
      "classifier_id": "a28f1965-6d85-31a4-8897-65483c80b986",
      "complete_degree": "111",
      "create_time": "2026-01-16T21:28:29.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "data_source": "",
      "dataclass_id": "74ffa242-b515-36d4-8447-f06795a5c511",
      "dataclass_name": "Alert",
      "description": "mapping_desc",
      "id": "1338f4e6-4e73-3231-ada8-3cebd8ff1771",
      "instance_num": "",
      "modifier_id": "",
      "modifier_name": "",
      "name": "mapping_name",
      "project_id": "81fee81ab75a48a7b38e6586868688e7",
      "status": "ENABLED",
      "update_time": "2026-01-16T21:28:29.000Z+0800",
      "workspace_id": "79ad711e-ef72-4a5b-8b41-7f519023bb4d"
    },
    "modifier_id": "",
    "modifier_name": "",
    "project_id": "81fee81ab75a48a7b38e6586868688e7",
    "update_time": "2026-01-16T21:28:29.000Z+0800",
    "workspace_id": "79ad711e-ef72-4a5b-8b41-7f519023bb4d"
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
