# UpdateMapper

Modifying a Mapping

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/mappers/{{mapper_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --dataclass_id
    required    string    body    Mapping ID.
  --id
    required    string    body    Mapping ID.
  --classifier.classifier_item_list.[N].classifier_id
    optional    string    body    Mapping ID.
  --classifier.classifier_item_list.[N].classifier_order
    optional    integer    body    Classification priority.
  --classifier.classifier_item_list.[N].classifier_type_id
    optional    string    body    Mapping ID.
  --classifier.classifier_item_list.[N].create_time
    optional    string    body    Creation time.
  --classifier.classifier_item_list.[N].expression
    optional    string    body    Expression.
  --classifier.classifier_item_list.[N].id
    optional    string    body    Mapping ID.
  --classifier.classifier_item_list.[N].mapping_id
    optional    string    body    Mapping ID.
  --classifier.classifier_item_list.[N].update_time
    optional    string    body    Update time.
  --classifier.create_time
    optional    string    body    Creation time.
  --classifier.creator_id
    optional    string    body    Creator ID.
  --classifier.creator_name
    optional    string    body    Creator name.
  --classifier.dataclass_id
    optional    string    body    Mapping ID.
  --classifier.dataclass_name
    optional    string    body    Data class name.
  --classifier.direct_classifier
    optional    string    body    Direct classification.
  --classifier.direct_classifier_type_id
    optional    string    body    Mapping ID.
  --classifier.id
    optional    string    body    Mapping ID.
  --classifier.mapping_id
    optional    string    body    Mapping ID.
  --classifier.mapping_info.built_in
    optional    string    body    Whether the data is built-in.
  --classifier.mapping_info.classifier_id
    optional    string    body    Associated classification ID.
  --classifier.mapping_info.complete_degree
    optional    string    body    Progress.
  --classifier.mapping_info.create_time
    optional    string    body    Creation time.
  --classifier.mapping_info.creator_id
    optional    string    body    Creator ID.
  --classifier.mapping_info.creator_name
    optional    string    body    Creator name.
  --classifier.mapping_info.data_source
    optional    string    body    Data source.
  --classifier.mapping_info.dataclass_id
    optional    string    body    Mapping ID.
  --classifier.mapping_info.dataclass_name
    optional    string    body    Data class name.
  --classifier.mapping_info.description
    optional    string    body    Description.
  --classifier.mapping_info.id
    optional    string    body    Mapping ID.
  --classifier.mapping_info.instance_num
    optional    string    body    The number of associated instances.
  --classifier.mapping_info.modifier_id
    optional    string    body    Modifier ID.
  --classifier.mapping_info.modifier_name
    optional    string    body    Modifier name.
  --classifier.mapping_info.name
    optional    string    body    Name.
  --classifier.mapping_info.project_id
    optional    string    body    Mapping ID.
  --classifier.mapping_info.status
    optional    string    body    Status.
  --classifier.mapping_info.update_time
    optional    string    body    Update time.
  --classifier.mapping_info.workspace_id
    optional    string    body    Mapping ID.
  --classifier.modifier_id
    optional    string    body    Modifier ID.
  --classifier.modifier_name
    optional    string    body    Modifier name.
  --classifier.project_id
    optional    string    body    Mapping ID.
  --classifier.update_time
    optional    string    body    Update time.
  --classifier.workspace_id
    optional    string    body    Mapping ID.
  --create_time
    optional    string    body    Creation time.
  --creator_id
    optional    string    body    Creator ID.
  --creator_name
    optional    string    body    Creator name.
  --data_source
    optional    string    body    Data source.
  --description
    optional    string    body    Description.
  --mapper.create_time
    optional    string    body    Creation time.
  --mapper.creator_id
    optional    string    body    Creator ID.
  --mapper.creator_name
    optional    string    body    Creator name.
  --mapper.dataclass_id
    optional    string    body    Mapping ID.
  --mapper.dataclass_name
    optional    string    body    Data class name.
  --mapper.id
    optional    string    body    Mapping ID.
  --mapper.mapper_field_list.[N].create_time
    optional    string    body    Creation time.
  --mapper.mapper_field_list.[N].dataclass_id
    optional    string    body    Mapping ID.
  --mapper.mapper_field_list.[N].default_value
    optional    string    body    **Default Value**
  --mapper.mapper_field_list.[N].expression
    optional    string    body    Expression.
  --mapper.mapper_field_list.[N].id
    optional    string    body    Mapping ID.
  --mapper.mapper_field_list.[N].mapper_id
    optional    string    body    Mapping ID.
  --mapper.mapper_field_list.[N].mapping_id
    optional    string    body    Mapping ID.
  --mapper.mapper_field_list.[N].project_id
    optional    string    body    Mapping ID.
  --mapper.mapper_field_list.[N].target_key
    optional    string    body    Target field.
  --mapper.mapper_field_list.[N].update_time
    optional    string    body    Update time.
  --mapper.mapper_field_list.[N].workspace_id
    optional    string    body    Mapping ID.
  --mapper.mapper_type_id
    optional    string    body    Mapping ID.
  --mapper.mapping_id
    optional    string    body    Mapping ID.
  --mapper.mapping_info.built_in
    optional    string    body    Whether the data is built-in.
  --mapper.mapping_info.classifier_id
    optional    string    body    Associated classification ID.
  --mapper.mapping_info.complete_degree
    optional    string    body    Progress.
  --mapper.mapping_info.create_time
    optional    string    body    Creation time.
  --mapper.mapping_info.creator_id
    optional    string    body    Creator ID.
  --mapper.mapping_info.creator_name
    optional    string    body    Creator name.
  --mapper.mapping_info.data_source
    optional    string    body    Data source.
  --mapper.mapping_info.dataclass_id
    optional    string    body    Mapping ID.
  --mapper.mapping_info.dataclass_name
    optional    string    body    Data class name.
  --mapper.mapping_info.description
    optional    string    body    Description.
  --mapper.mapping_info.id
    optional    string    body    Mapping ID.
  --mapper.mapping_info.instance_num
    optional    string    body    The number of associated instances.
  --mapper.mapping_info.modifier_id
    optional    string    body    Modifier ID.
  --mapper.mapping_info.modifier_name
    optional    string    body    Modifier name.
  --mapper.mapping_info.name
    optional    string    body    Name.
  --mapper.mapping_info.project_id
    optional    string    body    Mapping ID.
  --mapper.mapping_info.status
    optional    string    body    Status.
  --mapper.mapping_info.update_time
    optional    string    body    Update time.
  --mapper.mapping_info.workspace_id
    optional    string    body    Mapping ID.
  --mapper.modifier_id
    optional    string    body    Modifier ID.
  --mapper.modifier_name
    optional    string    body    Modifier name.
  --mapper.name
    optional    string    body    Name.
  --mapper.project_id
    optional    string    body    Mapping ID.
  --mapper.update_time
    optional    string    body    Update time.
  --mapper.workspace_id
    optional    string    body    Mapping ID.
  --modifier_id
    optional    string    body    Modifier ID.
  --modifier_name
    optional    string    body    Modifier name.
  --name
    optional    string    body    Name.
  --project_id
    optional    string    body    Mapping ID.
  --status
    optional    string    body    Status: **enabled** or **disabled**.
  --update_time
    optional    string    body    Update time.
  --workspace_id
    optional    string    body    Mapping ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateMapper/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateMapper/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "classifier": {
      "classifier_item_list": [
        {
          "classifier_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "classifier_order": 3,
          "classifier_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "create_time": "2022-06-16T10:37:50Z+0800",
          "expression": "{\"filter\":{\"conditions\":[{\"name\":\"c1\",\"data\":[\"title\",\"==\",\"xxxx\"],\"is_context\":false}],\"logics\":[\"title\"]}}javascript:void(0);",
          "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "update_time": "2022-06-16T10:37:50Z+0800"
        }
      ],
      "create_time": "2022-06-16T10:37:50Z+0800",
      "creator_id": "r00000001",
      "creator_name": "r00000001",
      "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "dataclass_name": "Indicator",
      "direct_classifier": "false",
      "direct_classifier_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapping_info": {
        "built_in": "true",
        "classifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "complete_degree": "YYY",
        "create_time": "2022-06-16T10:37:50Z+0800",
        "creator_id": "r00000001",
        "creator_name": "r00000001",
        "data_source": "CFW",
        "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "dataclass_name": "Indicator",
        "description": "description",
        "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "instance_num": "0",
        "modifier_id": "r00000001",
        "modifier_name": "r00000001",
        "name": "test_create",
        "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "status": "enabled",
        "update_time": "2022-06-16T10:37:50Z+0800",
        "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
      },
      "modifier_id": "r00000001",
      "modifier_name": "r00000001",
      "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "update_time": "2022-06-16T10:37:50Z+0800",
      "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
    },
    "create_time": "2022-06-16T10:37:50Z+0800",
    "creator_id": "r00000001",
    "creator_name": "r00000001",
    "data_source": "CFW",
    "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "description": "description",
    "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "mapper": {
      "create_time": "2022-06-16T10:37:50Z+0800",
      "creator_id": "r00000001",
      "creator_name": "r00000001",
      "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "dataclass_name": "Indicator",
      "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapper_field_list": [
        {
          "create_time": "2022-06-16T10:37:50Z+0800",
          "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "default_value": "alert",
          "expression": "{\"filter\":{\"conditions\":[{\"name\":\"c1\",\"data\":[\"title\",\"==\",\"xxxx\"],\"is_context\":false}],\"logics\":[\"title\"]}}javascript:void(0);",
          "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "mapper_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
          "target_key": "alert",
          "update_time": "2022-06-16T10:37:50Z+0800",
          "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
        }
      ],
      "mapper_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "mapping_info": {
        "built_in": "true",
        "classifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "complete_degree": "YYY",
        "create_time": "2022-06-16T10:37:50Z+0800",
        "creator_id": "r00000001",
        "creator_name": "r00000001",
        "data_source": "CFW",
        "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "dataclass_name": "Indicator",
        "description": "description",
        "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "instance_num": "0",
        "modifier_id": "r00000001",
        "modifier_name": "r00000001",
        "name": "test_create",
        "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "status": "enabled",
        "update_time": "2022-06-16T10:37:50Z+0800",
        "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
      },
      "modifier_id": "r00000001",
      "modifier_name": "r00000001",
      "name": "test_create",
      "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "update_time": "2022-06-16T10:37:50Z+0800",
      "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
    },
    "modifier_id": "r00000001",
    "modifier_name": "r00000001",
    "name": "test_create",
    "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "status": "enabled",
    "update_time": "2022-06-16T10:37:50Z+0800",
    "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
  },
  "path": {
    "mapper_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateMapper/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  data.data_source
    string    Data source.
  data.status
    string    Status: **enabled** or **disabled**.
  data.description
    string    Description.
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
  data.mapper.id
    string    Mapping ID.
  data.mapper.name
    string    Name.
  data.mapper.project_id
    string    Mapping ID.
  data.mapper.workspace_id
    string    Mapping ID.
  data.mapper.dataclass_id
    string    Mapping ID.
  data.mapper.dataclass_name
    string    Data class name.
  data.mapper.mapper_type_id
    string    Mapping ID.
  data.mapper.mapping_id
    string    Mapping ID.
  data.mapper.mapping_info.id
    string    Mapping ID.
  data.mapper.mapping_info.name
    string    Name.
  data.mapper.mapping_info.project_id
    string    Mapping ID.
  data.mapper.mapping_info.workspace_id
    string    Mapping ID.
  data.mapper.mapping_info.dataclass_id
    string    Mapping ID.
  data.mapper.mapping_info.dataclass_name
    string    Data class name.
  data.mapper.mapping_info.classifier_id
    string    Associated classification ID.
  data.mapper.mapping_info.status
    string    Status.
  data.mapper.mapping_info.complete_degree
    string    Progress.
  data.mapper.mapping_info.instance_num
    string    The number of associated instances.
  data.mapper.mapping_info.built_in
    string    Whether the data is built-in.
  data.mapper.mapping_info.data_source
    string    Data source.
  data.mapper.mapping_info.description
    string    Description.
  data.mapper.mapping_info.update_time
    string    Update time.
  data.mapper.mapping_info.create_time
    string    Creation time.
  data.mapper.mapping_info.creator_id
    string    Creator ID.
  data.mapper.mapping_info.creator_name
    string    Creator name.
  data.mapper.mapping_info.modifier_id
    string    Modifier ID.
  data.mapper.mapping_info.modifier_name
    string    Modifier name.
  data.mapper.create_time
    string    Creation time.
  data.mapper.creator_id
    string    Creator ID.
  data.mapper.creator_name
    string    Creator name.
  data.mapper.update_time
    string    Update time.
  data.mapper.modifier_id
    string    Modifier ID.
  data.mapper.modifier_name
    string    Modifier name.
  data.mapper.mapper_field_list.[N].id
    string    Mapping ID.
  data.mapper.mapper_field_list.[N].project_id
    string    Mapping ID.
  data.mapper.mapper_field_list.[N].workspace_id
    string    Mapping ID.
  data.mapper.mapper_field_list.[N].dataclass_id
    string    Mapping ID.
  data.mapper.mapper_field_list.[N].mapping_id
    string    Mapping ID.
  data.mapper.mapper_field_list.[N].mapper_id
    string    Mapping ID.
  data.mapper.mapper_field_list.[N].default_value
    string    **Default Value**
  data.mapper.mapper_field_list.[N].target_key
    string    Target field.
  data.mapper.mapper_field_list.[N].expression
    string    Expression.
  data.mapper.mapper_field_list.[N].create_time
    string    Creation time.
  data.mapper.mapper_field_list.[N].update_time
    string    Update time.
  data.classifier.id
    string    Mapping ID.
  data.classifier.project_id
    string    Mapping ID.
  data.classifier.workspace_id
    string    Mapping ID.
  data.classifier.dataclass_id
    string    Mapping ID.
  data.classifier.dataclass_name
    string    Data class name.
  data.classifier.mapping_id
    string    Mapping ID.
  data.classifier.direct_classifier
    string    Direct classification.
  data.classifier.direct_classifier_type_id
    string    Mapping ID.
  data.classifier.create_time
    string    Creation time.
  data.classifier.creator_id
    string    Creator ID.
  data.classifier.creator_name
    string    Creator name.
  data.classifier.update_time
    string    Update time.
  data.classifier.modifier_id
    string    Modifier ID.
  data.classifier.modifier_name
    string    Modifier name.
  data.classifier.mapping_info.id
    string    Mapping ID.
  data.classifier.mapping_info.name
    string    Name.
  data.classifier.mapping_info.project_id
    string    Mapping ID.
  data.classifier.mapping_info.workspace_id
    string    Mapping ID.
  data.classifier.mapping_info.dataclass_id
    string    Mapping ID.
  data.classifier.mapping_info.dataclass_name
    string    Data class name.
  data.classifier.mapping_info.classifier_id
    string    Associated classification ID.
  data.classifier.mapping_info.status
    string    Status.
  data.classifier.mapping_info.complete_degree
    string    Progress.
  data.classifier.mapping_info.instance_num
    string    The number of associated instances.
  data.classifier.mapping_info.built_in
    string    Whether the data is built-in.
  data.classifier.mapping_info.data_source
    string    Data source.
  data.classifier.mapping_info.description
    string    Description.
  data.classifier.mapping_info.update_time
    string    Update time.
  data.classifier.mapping_info.create_time
    string    Creation time.
  data.classifier.mapping_info.creator_id
    string    Creator ID.
  data.classifier.mapping_info.creator_name
    string    Creator name.
  data.classifier.mapping_info.modifier_id
    string    Modifier ID.
  data.classifier.mapping_info.modifier_name
    string    Modifier name.
  data.classifier.classifier_item_list.[N].id
    string    Mapping ID.
  data.classifier.classifier_item_list.[N].classifier_id
    string    Mapping ID.
  data.classifier.classifier_item_list.[N].classifier_type_id
    string    Mapping ID.
  data.classifier.classifier_item_list.[N].mapping_id
    string    Mapping ID.
  data.classifier.classifier_item_list.[N].classifier_order
    integer    Classification priority.
  data.classifier.classifier_item_list.[N].expression
    string    Expression.
  data.classifier.classifier_item_list.[N].create_time
    string    Creation time.
  data.classifier.classifier_item_list.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "data_source": "CFW",
    "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "description": "description",
    "id": "96cc63b3-3f8f-4798-be2c-9f3930c14e29",
    "mapper": {
      "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "id": "59adc124-4f31-4dd9-b8b7-740309d9cce7",
      "mapper_field_list": [
        {
          "default_value": "alert",
          "expression": "{\"filter\":{\"conditions\":[{\"name\":\"c1\",\"data\":[\"title\",\"==\",\"xxxx\"],\"is_context\":false}],\"logics\":[\"title\"]}}javascript:void(0);",
          "target_key": "alert"
        }
      ],
      "mapper_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "name": "Updatemapper",
      "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
      "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
    },
    "name": "Update",
    "project_id": "81fee81ab75a48a7b38e6586868688e7",
    "status": "enabled",
    "workspace_id": "70689d1c-e953-458e-8807-6f0b2a789ee9"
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
