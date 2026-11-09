# UpdateClassifier

This API is used to modify a classification.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/classifiers/{{classifier_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --data_source
    required    string    body    Data source.
  --dataclass_id
    required    string    body    Mapping ID.
  --description
    required    string    body    Description.
  --id
    required    string    body    Mapping ID.
  --name
    required    string    body    Name.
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
  --mapper.classifier.classifier_item_list.[N].classifier_id
    optional    string    body    Mapping ID.
  --mapper.classifier.classifier_item_list.[N].classifier_order
    optional    integer    body    Classification priority.
  --mapper.classifier.classifier_item_list.[N].classifier_type_id
    optional    string    body    Mapping ID.
  --mapper.classifier.classifier_item_list.[N].create_time
    optional    string    body    Creation time.
  --mapper.classifier.classifier_item_list.[N].expression
    optional    string    body    Expression.
  --mapper.classifier.classifier_item_list.[N].id
    optional    string    body    Mapping ID.
  --mapper.classifier.classifier_item_list.[N].mapping_id
    optional    string    body    Mapping ID.
  --mapper.classifier.classifier_item_list.[N].update_time
    optional    string    body    Update time.
  --mapper.classifier.create_time
    optional    string    body    Creation time.
  --mapper.classifier.creator_id
    optional    string    body    Creator ID.
  --mapper.classifier.creator_name
    optional    string    body    Creator name.
  --mapper.classifier.dataclass_id
    optional    string    body    Mapping ID.
  --mapper.classifier.dataclass_name
    optional    string    body    Data class name.
  --mapper.classifier.direct_classifier
    optional    string    body    Direct classification.
  --mapper.classifier.direct_classifier_type_id
    optional    string    body    Mapping ID.
  --mapper.classifier.id
    optional    string    body    Mapping ID.
  --mapper.classifier.mapping_id
    optional    string    body    Mapping ID.
  --mapper.classifier.mapping_info.built_in
    optional    string    body    Whether the data is built-in.
  --mapper.classifier.mapping_info.classifier_id
    optional    string    body    Associated classification ID.
  --mapper.classifier.mapping_info.complete_degree
    optional    string    body    Progress.
  --mapper.classifier.mapping_info.create_time
    optional    string    body    Creation time.
  --mapper.classifier.mapping_info.creator_id
    optional    string    body    Creator ID.
  --mapper.classifier.mapping_info.creator_name
    optional    string    body    Creator name.
  --mapper.classifier.mapping_info.data_source
    optional    string    body    Data source.
  --mapper.classifier.mapping_info.dataclass_id
    optional    string    body    Mapping ID.
  --mapper.classifier.mapping_info.dataclass_name
    optional    string    body    Data class name.
  --mapper.classifier.mapping_info.description
    optional    string    body    Description.
  --mapper.classifier.mapping_info.id
    optional    string    body    Mapping ID.
  --mapper.classifier.mapping_info.instance_num
    optional    string    body    The number of associated instances.
  --mapper.classifier.mapping_info.modifier_id
    optional    string    body    Modifier ID.
  --mapper.classifier.mapping_info.modifier_name
    optional    string    body    Modifier name.
  --mapper.classifier.mapping_info.name
    optional    string    body    Name.
  --mapper.classifier.mapping_info.project_id
    optional    string    body    Mapping ID.
  --mapper.classifier.mapping_info.status
    optional    string    body    Status.
  --mapper.classifier.mapping_info.update_time
    optional    string    body    Update time.
  --mapper.classifier.mapping_info.workspace_id
    optional    string    body    Mapping ID.
  --mapper.classifier.modifier_id
    optional    string    body    Modifier ID.
  --mapper.classifier.modifier_name
    optional    string    body    Modifier name.
  --mapper.classifier.project_id
    optional    string    body    Mapping ID.
  --mapper.classifier.update_time
    optional    string    body    Update time.
  --mapper.classifier.workspace_id
    optional    string    body    Mapping ID.
  --mapper.create_time
    optional    string    body    Creation time.
  --mapper.creator_id
    optional    string    body    Creator ID.
  --mapper.creator_name
    optional    string    body    Creator name.
  --mapper.data_source
    optional    string    body    Data source.
  --mapper.dataclass_id
    optional    string    body    Mapping ID.
  --mapper.description
    optional    string    body    Description.
  --mapper.id
    optional    string    body    Mapping ID.
  --mapper.mapper.create_time
    optional    string    body    Creation time.
  --mapper.mapper.creator_id
    optional    string    body    Creator ID.
  --mapper.mapper.creator_name
    optional    string    body    Creator name.
  --mapper.mapper.dataclass_id
    optional    string    body    Mapping ID.
  --mapper.mapper.dataclass_name
    optional    string    body    Data class name.
  --mapper.mapper.id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapper_field_list.[N].create_time
    optional    string    body    Creation time.
  --mapper.mapper.mapper_field_list.[N].dataclass_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapper_field_list.[N].default_value
    optional    string    body    **Default Value**
  --mapper.mapper.mapper_field_list.[N].expression
    optional    string    body    Expression.
  --mapper.mapper.mapper_field_list.[N].id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapper_field_list.[N].mapper_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapper_field_list.[N].mapping_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapper_field_list.[N].project_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapper_field_list.[N].target_key
    optional    string    body    Target field.
  --mapper.mapper.mapper_field_list.[N].update_time
    optional    string    body    Update time.
  --mapper.mapper.mapper_field_list.[N].workspace_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapper_type_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapping_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapping_info.built_in
    optional    string    body    Whether the data is built-in.
  --mapper.mapper.mapping_info.classifier_id
    optional    string    body    Associated classification ID.
  --mapper.mapper.mapping_info.complete_degree
    optional    string    body    Progress.
  --mapper.mapper.mapping_info.create_time
    optional    string    body    Creation time.
  --mapper.mapper.mapping_info.creator_id
    optional    string    body    Creator ID.
  --mapper.mapper.mapping_info.creator_name
    optional    string    body    Creator name.
  --mapper.mapper.mapping_info.data_source
    optional    string    body    Data source.
  --mapper.mapper.mapping_info.dataclass_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapping_info.dataclass_name
    optional    string    body    Data class name.
  --mapper.mapper.mapping_info.description
    optional    string    body    Description.
  --mapper.mapper.mapping_info.id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapping_info.instance_num
    optional    string    body    The number of associated instances.
  --mapper.mapper.mapping_info.modifier_id
    optional    string    body    Modifier ID.
  --mapper.mapper.mapping_info.modifier_name
    optional    string    body    Modifier name.
  --mapper.mapper.mapping_info.name
    optional    string    body    Name.
  --mapper.mapper.mapping_info.project_id
    optional    string    body    Mapping ID.
  --mapper.mapper.mapping_info.status
    optional    string    body    Status.
  --mapper.mapper.mapping_info.update_time
    optional    string    body    Update time.
  --mapper.mapper.mapping_info.workspace_id
    optional    string    body    Mapping ID.
  --mapper.mapper.modifier_id
    optional    string    body    Modifier ID.
  --mapper.mapper.modifier_name
    optional    string    body    Modifier name.
  --mapper.mapper.name
    optional    string    body    Name.
  --mapper.mapper.project_id
    optional    string    body    Mapping ID.
  --mapper.mapper.update_time
    optional    string    body    Update time.
  --mapper.mapper.workspace_id
    optional    string    body    Mapping ID.
  --mapper.modifier_id
    optional    string    body    Modifier ID.
  --mapper.modifier_name
    optional    string    body    Modifier name.
  --mapper.name
    optional    string    body    Name.
  --mapper.project_id
    optional    string    body    Mapping ID.
  --mapper.status
    optional    string    body    Status: **enabled** or **disabled**.
  --mapper.update_time
    optional    string    body    Update time.
  --mapper.workspace_id
    optional    string    body    Mapping ID.
  --project_id
    optional    string    body    **Definition**
    Project ID, which is used to specify the project that a resource belongs to. You can query the resources of a project by project ID. You can obtain the project ID from the API or console. [Obtaining the Project ID](secmaster_03_0014.xml)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --workspace_id
    optional    string    body    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateClassifier/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateClassifier/v1 --skeleton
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
    "data_source": "CFW",
    "dataclass_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "description": "description",
    "id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "mapper": {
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
    "name": "test_create",
    "project_id": "string",
    "workspace_id": "string"
  },
  "path": {
    "classifier_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateClassifier/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    **Definition**
    Project ID, which is used to specify the project that a resource belongs to. You can query the resources of a project by project ID. You can obtain the project ID from the API or console. [Obtaining the Project ID](secmaster_03_0014.xml)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.workspace_id
    string    **Definition**
    Workspace ID.
    **Range**
    N/A
  data.dataclass_id
    string    Mapping ID.
  data.data_source
    string    Data source.
  data.description
    string    Description.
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
  data.mapper.data_source
    string    Data source.
  data.mapper.status
    string    Status: **enabled** or **disabled**.
  data.mapper.description
    string    Description.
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
  data.mapper.mapper.id
    string    Mapping ID.
  data.mapper.mapper.name
    string    Name.
  data.mapper.mapper.project_id
    string    Mapping ID.
  data.mapper.mapper.workspace_id
    string    Mapping ID.
  data.mapper.mapper.dataclass_id
    string    Mapping ID.
  data.mapper.mapper.dataclass_name
    string    Data class name.
  data.mapper.mapper.mapper_type_id
    string    Mapping ID.
  data.mapper.mapper.mapping_id
    string    Mapping ID.
  data.mapper.mapper.mapping_info.id
    string    Mapping ID.
  data.mapper.mapper.mapping_info.name
    string    Name.
  data.mapper.mapper.mapping_info.project_id
    string    Mapping ID.
  data.mapper.mapper.mapping_info.workspace_id
    string    Mapping ID.
  data.mapper.mapper.mapping_info.dataclass_id
    string    Mapping ID.
  data.mapper.mapper.mapping_info.dataclass_name
    string    Data class name.
  data.mapper.mapper.mapping_info.classifier_id
    string    Associated classification ID.
  data.mapper.mapper.mapping_info.status
    string    Status.
  data.mapper.mapper.mapping_info.complete_degree
    string    Progress.
  data.mapper.mapper.mapping_info.instance_num
    string    The number of associated instances.
  data.mapper.mapper.mapping_info.built_in
    string    Whether the data is built-in.
  data.mapper.mapper.mapping_info.data_source
    string    Data source.
  data.mapper.mapper.mapping_info.description
    string    Description.
  data.mapper.mapper.mapping_info.update_time
    string    Update time.
  data.mapper.mapper.mapping_info.create_time
    string    Creation time.
  data.mapper.mapper.mapping_info.creator_id
    string    Creator ID.
  data.mapper.mapper.mapping_info.creator_name
    string    Creator name.
  data.mapper.mapper.mapping_info.modifier_id
    string    Modifier ID.
  data.mapper.mapper.mapping_info.modifier_name
    string    Modifier name.
  data.mapper.mapper.create_time
    string    Creation time.
  data.mapper.mapper.creator_id
    string    Creator ID.
  data.mapper.mapper.creator_name
    string    Creator name.
  data.mapper.mapper.update_time
    string    Update time.
  data.mapper.mapper.modifier_id
    string    Modifier ID.
  data.mapper.mapper.modifier_name
    string    Modifier name.
  data.mapper.mapper.mapper_field_list.[N].id
    string    Mapping ID.
  data.mapper.mapper.mapper_field_list.[N].project_id
    string    Mapping ID.
  data.mapper.mapper.mapper_field_list.[N].workspace_id
    string    Mapping ID.
  data.mapper.mapper.mapper_field_list.[N].dataclass_id
    string    Mapping ID.
  data.mapper.mapper.mapper_field_list.[N].mapping_id
    string    Mapping ID.
  data.mapper.mapper.mapper_field_list.[N].mapper_id
    string    Mapping ID.
  data.mapper.mapper.mapper_field_list.[N].default_value
    string    **Default Value**
  data.mapper.mapper.mapper_field_list.[N].target_key
    string    Target field.
  data.mapper.mapper.mapper_field_list.[N].expression
    string    Expression.
  data.mapper.mapper.mapper_field_list.[N].create_time
    string    Creation time.
  data.mapper.mapper.mapper_field_list.[N].update_time
    string    Update time.
  data.mapper.classifier.id
    string    Mapping ID.
  data.mapper.classifier.project_id
    string    Mapping ID.
  data.mapper.classifier.workspace_id
    string    Mapping ID.
  data.mapper.classifier.dataclass_id
    string    Mapping ID.
  data.mapper.classifier.dataclass_name
    string    Data class name.
  data.mapper.classifier.mapping_id
    string    Mapping ID.
  data.mapper.classifier.direct_classifier
    string    Direct classification.
  data.mapper.classifier.direct_classifier_type_id
    string    Mapping ID.
  data.mapper.classifier.create_time
    string    Creation time.
  data.mapper.classifier.creator_id
    string    Creator ID.
  data.mapper.classifier.creator_name
    string    Creator name.
  data.mapper.classifier.update_time
    string    Update time.
  data.mapper.classifier.modifier_id
    string    Modifier ID.
  data.mapper.classifier.modifier_name
    string    Modifier name.
  data.mapper.classifier.mapping_info.id
    string    Mapping ID.
  data.mapper.classifier.mapping_info.name
    string    Name.
  data.mapper.classifier.mapping_info.project_id
    string    Mapping ID.
  data.mapper.classifier.mapping_info.workspace_id
    string    Mapping ID.
  data.mapper.classifier.mapping_info.dataclass_id
    string    Mapping ID.
  data.mapper.classifier.mapping_info.dataclass_name
    string    Data class name.
  data.mapper.classifier.mapping_info.classifier_id
    string    Associated classification ID.
  data.mapper.classifier.mapping_info.status
    string    Status.
  data.mapper.classifier.mapping_info.complete_degree
    string    Progress.
  data.mapper.classifier.mapping_info.instance_num
    string    The number of associated instances.
  data.mapper.classifier.mapping_info.built_in
    string    Whether the data is built-in.
  data.mapper.classifier.mapping_info.data_source
    string    Data source.
  data.mapper.classifier.mapping_info.description
    string    Description.
  data.mapper.classifier.mapping_info.update_time
    string    Update time.
  data.mapper.classifier.mapping_info.create_time
    string    Creation time.
  data.mapper.classifier.mapping_info.creator_id
    string    Creator ID.
  data.mapper.classifier.mapping_info.creator_name
    string    Creator name.
  data.mapper.classifier.mapping_info.modifier_id
    string    Modifier ID.
  data.mapper.classifier.mapping_info.modifier_name
    string    Modifier name.
  data.mapper.classifier.classifier_item_list.[N].id
    string    Mapping ID.
  data.mapper.classifier.classifier_item_list.[N].classifier_id
    string    Mapping ID.
  data.mapper.classifier.classifier_item_list.[N].classifier_type_id
    string    Mapping ID.
  data.mapper.classifier.classifier_item_list.[N].mapping_id
    string    Mapping ID.
  data.mapper.classifier.classifier_item_list.[N].classifier_order
    integer    Classification priority.
  data.mapper.classifier.classifier_item_list.[N].expression
    string    Expression.
  data.mapper.classifier.classifier_item_list.[N].create_time
    string    Creation time.
  data.mapper.classifier.classifier_item_list.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "classifier": {
      "classifier_item_list": [
        {
          "classifier_order": "0",
          "classifier_type_id": "23f48a58c5b2fbb037c2162846076cd0",
          "expression": "{\"filter\":{\"logics\":[\"general-classify-field-0\"],\"conditions\":[{\"data\":[\"ops.csvc\",\"Equals\",\"secmaster\"],\"name\":\"general-classify-field-0\",\"is_contxt\":true}]},\"transformer\":{},\"pre_filter\":{}}"
        }
      ],
      "dataclass_id": "",
      "direct_classifier": "false",
      "direct_classifier_type_id": "",
      "id": "4e47a0f5-60c8-4999-afc4-e595bd5de041",
      "mapping_id": "",
      "project_id": "",
      "workspace_id": ""
    },
    "data_source": "CFW",
    "dataclass_id": "a5883c13-39b6-34e4-ae4f-a5256bf7e27d",
    "description": "UpdateClassifier",
    "id": "33dbe0e6-f242-47a6-8ddc-eaea8f405258",
    "name": "UpdateClassifier",
    "project_id": "15645222e8744afa985c93dab6341da6",
    "workspace_id": "5e6377d9-548d-43d7-9241-fb63a75a464e"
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
