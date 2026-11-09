# UpdateResourceGroup

This API is used to modify a resource group.

- Service: CES (CES)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/resource-groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    **Definition**
    Resource group ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **rg** and is followed by 22 characters that can include letters and digits.
    **Default Value**
    N/A
  --group_name
    required    string    body    **Definition**
    Resource group name.
    **Constraints**
    N/A
    **Range**
    It allows 1 to 128 characters and can contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --comb_relation.conditions.[N].enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value can be **0** (ID of the default enterprise project) or consists of digits, letters, or hyphens (-).
    **Default Value**
    N/A
  --comb_relation.conditions.[N].instance_name.operator
    optional    string    body    **Definition**
    Instance operator, which indicates the operation relationship between the actual resource name and the resource name condition value.
    **Constraints**
    N/A
    **Range**
    - **include**: include
    - **prefix**: prefix
    - **suffix**: suffix
    - **notInclude**: not included
    - **equal**: equal
    **Default Value**
    N/A
  --comb_relation.conditions.[N].instance_name.resource_name
    optional    string    body    **Definition**
    Resource name condition value.
    **Constraints**
    N/A
    **Range**
    1 to 128 characters
    **Default Value**
    N/A
  --comb_relation.conditions.[N].instance_name.resource_name_is_ignore_case
    optional    boolean    body    **Definition**
    Resource name (case insensitive).
    **Constraints**
    N/A
    **Range**
    - **true**: The name is case insensitive.
    - **false**: The name is case sensitive.
    **Default Value**
    false
  --comb_relation.conditions.[N].tag.key
    optional    string    body    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  --comb_relation.conditions.[N].tag.operator
    optional    string    body    **Definition**
    Tag operator, which indicates the relationship between the tag key and value.
    **Constraints**
    N/A
    **Range**
    - **include**: include
    - **prefix**: prefix
    - **suffix**: suffix
    - **notInclude**: not included
    - **equal**: equal. If **operator** is **equal** and **value** is an empty string, all tag values of the key are matched.
    - **all**: all
    **Default Value**
    N/A
  --comb_relation.conditions.[N].tag.value
    optional    string    body    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    [0,255]
    **Default Value**
    N/A
  --comb_relation.logical_operator
    optional    string    body    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    - **ALL**: All conditions are matched.
    - **ANY**: Any condition is matched.
    **Default Value**
    N/A
  --enterprise_project_id_and_tags.[N].enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --enterprise_project_id_and_tags.[N].tag.key
    optional    string    body    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  --enterprise_project_id_and_tags.[N].tag.operator
    optional    string    body    **Definition**
    Tag operator, which indicates the relationship between the tag key and value.
    **Constraints**
    N/A
    **Range**
    - **include**: include
    - **prefix**: prefix
    - **suffix**: suffix
    - **notInclude**: not included
    - **equal**: equal. If **operator** is **equal** and **value** is an empty string, all tag values of the key are matched.
    - **all**: all
    **Default Value**
    N/A
  --enterprise_project_id_and_tags.[N].tag.value
    optional    string    body    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    [0,255]
    **Default Value**
    N/A
  --extend_relation_ids.[N]
    optional    array<string>    body    **Definition**
    ID of the associated enterprise project.
    **Constraints**
    N/A
    **Range**
    The value allows up to 36 characters and contain only letters, digits, and hyphens (-). It can also be set to **0** (ID of the default enterprise project).
    **Default Value**
    N/A
  --instances.[N].instance_names.[N].operator
    optional    string    body    **Definition**
    Instance operator, which indicates the operation relationship between the actual resource name and the resource name condition value.
    **Constraints**
    N/A
    **Range**
    - **include**: include
    - **prefix**: prefix
    - **suffix**: suffix
    - **notInclude**: not included
    - **equal**: equal
    - **all**: all
    **Default Value**
    N/A
  --instances.[N].instance_names.[N].resource_name
    optional    string    body    **Definition**
    Resource name condition value.
    **Constraints**
    N/A
    **Range**
    [0,128]
    **Default Value**
    N/A
  --instances.[N].instance_names.[N].resource_name_is_ignore_case
    optional    boolean    body    **Definition**
    Resource name (case insensitive).
    **Constraints**
    N/A
    **Range**
    - **true**: case insensitive
    - **false**: case sensitive
    **Default Value**
    false
  --instances.[N].logical_operator
    optional    string    body    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    **ALL**: All conditions are matched.
    **ANY**: Any condition is matched.
    **Default Value**
    N/A
  --instances.[N].product_name
    optional    string    body    **Definition**
    Cloud product name.
    **Constraints**
    N/A
    **Range**
    0 to 128 characters
    **Default Value**
    N/A
  --product_names
    optional    string    body    **Definition**
    [CTC and CMCC do not support this parameter. ](tag:ctc,cmcc)Name of a cloud product when the resource level is cloud product.
    **Constraints**
    N/A
    **Range**
    Generally, the value format is *Service namespace,First-level dimension of the service*, for example, **SYS.ECS,instance_id**. Multiple cloud products are separated by semicolons (;), for example, **SERVICE.BMS,instance_id;SYS.ECS,instance_id**. Max. 10,240 characters.
    **Default Value**
    N/A
  --tags.[N].key
    optional    string    body    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  --tags.[N].operator
    optional    string    body    **Definition**
    Tag operator, which indicates the relationship between the tag key and value.
    **Constraints**
    N/A
    **Range**
    - **include**: include
    - **prefix**: prefix
    - **suffix**: suffix
    - **notInclude**: not included
    - **equal**: equal. If **operator** is **equal** and **value** is an empty string, all tag values of the key are matched.
    - **all**: all
    **Default Value**
    N/A
  --tags.[N].value
    optional    string    body    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    [0,255]
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES UpdateResourceGroup/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES UpdateResourceGroup/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "comb_relation": {
      "conditions": [
        {
          "enterprise_project_id": "string",
          "instance_name": {
            "operator": "include",
            "resource_name": "string",
            "resource_name_is_ignore_case": true
          },
          "tag": {
            "key": "string",
            "operator": "include",
            "value": "string"
          }
        }
      ],
      "logical_operator": "ALL"
    },
    "enterprise_project_id_and_tags": [
      {
        "enterprise_project_id": "string",
        "tag": {
          "key": "string",
          "operator": "include",
          "value": "string"
        }
      }
    ],
    "extend_relation_ids": [
      {}
    ],
    "group_name": "test",
    "instances": [
      {
        "instance_names": [
          {
            "operator": "include",
            "resource_name": "string",
            "resource_name_is_ignore_case": true
          }
        ],
        "logical_operator": "ALL",
        "product_name": "string"
      }
    ],
    "product_names": "string",
    "tags": [
      {
        "key": "string",
        "operator": "include",
        "value": "string"
      }
    ]
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES UpdateResourceGroup/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
