# UpdateCompliancePackage

This API is used to update a compliance pack.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/compliance-packages/{{compliance_packages_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    Language. Reference value: **zh-cn** or **en-us**.
    **Constraints**
    N/A
    **Range**
    **zh-cn**: Chinese environment
    **en-us**: English environment
    **Default Value**
    N/A
  --compliance_packages_id
    required    string    path    Compliance pack UUID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    required    string    body    Compliance pack name.
  --state
    required    integer    body    Compliance pack status.
    **0**: disabled.
    **1**: enabled
  --uuid
    required    string    body    Compliance pack UUID.
  --areas
    optional    string    body    Applicable domain of the compliance pack.
  --check_items_num
    optional    integer    body    Number of check items in the compliance pack.
  --classify
    optional    string    body    Compliance pack category.
  --description
    optional    string    body    Description of the compliance pack.
  --has_auto_check_items
    optional    boolean    body    Whether the compliance pack contains automatic check items.
  --owner
    optional    string    body    Compliance pack owner.
  --region
    optional    string    body    Region where the compliance pack applies.
  --spec_catalog_vo_list.[N].check_items.[N].name
    optional    string    body    Check item name.
  --spec_catalog_vo_list.[N].check_items.[N].uuid
    optional    string    body    Check item UUID.
  --spec_catalog_vo_list.[N].is_leaf
    optional    boolean    body    Whether the directory is a leaf node.
    **0**: No
    **1**: Yes
  --spec_catalog_vo_list.[N].level_number
    optional    integer    body    Directory hierarchy.
  --spec_catalog_vo_list.[N].parent
    optional    string    body    UUID of the parent directory of the directory. If the directory is at the first layer, the value is the UUID of the compliance pack.
  --spec_catalog_vo_list.[N].root
    optional    string    body    UUID of the compliance pack where the directory is located.
  --spec_catalog_vo_list.[N].serial_number
    optional    integer    body    Directory location sequence.
  --spec_catalog_vo_list.[N].uuid
    optional    string    body    Unique ID (UUID) of a directory.
  --type
    optional    integer    body    Compliance pack type.
    **0**: built-in
    **1**: custom
  --version
    optional    string    body    Compliance pack version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateCompliancePackage/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateCompliancePackage/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "areas": "test",
    "check_items_num": 0,
    "classify": "test",
    "description": "Test a compliance pack.",
    "has_auto_check_items": true,
    "name": "testForApie",
    "owner": "Test.",
    "region": "test",
    "spec_catalog_vo_list": [
      {
        "check_items": [
          {
            "name": "Test a check item.",
            "uuid": "3f9d8c0e-2a1b-4d3c-9a7b-1f2e3d4c5b6a"
          }
        ],
        "is_leaf": true,
        "level_number": 0,
        "parent": "909494e3-558e-46b6-a9eb-07a8e18ca621",
        "root": "909494e3-558e-46b6-a9eb-07a8e18ca621",
        "serial_number": 2,
        "uuid": "909494e3-558e-46b6-a9eb-07a8e18ca621"
      }
    ],
    "state": 0,
    "type": 0,
    "uuid": "102c8876-f111-4ee9-b499-80450711df6f",
    "version": "1.0"
  },
  "path": {
    "compliance_packages_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateCompliancePackage/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SecMaster.00000000",
  "message": "Success."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SecMaster.00040006",
  "error_msg": "Invalid request parameters"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SecMaster.90010015",
  "error_msg": "Unauthorized request"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SecMaster.00040011",
  "error_msg": "Internal system error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
