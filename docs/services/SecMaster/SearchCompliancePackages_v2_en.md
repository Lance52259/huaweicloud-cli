# SearchCompliancePackages

This API is used to query the compliance pack list.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/compliance-packages/search`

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
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    Compliance pack description.
  --limit
    optional    integer    body    Page size.
  --name
    optional    string    body    Compliance pack name.
  --offset
    optional    integer    body    Offset.
  --state
    optional    integer    body    Compliance pack status.
    **0**: disabled
    **1**: enabled
  --type
    optional    integer    body    Compliance pack type.
    **0**: built-in
    **1**: custom
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster SearchCompliancePackages/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster SearchCompliancePackages/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "OS configuration baseline description.",
    "limit": 10,
    "name": "OS Configuration Baseline",
    "offset": 10,
    "state": "OS configuration baseline description.",
    "type": "OS configuration baseline description."
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster SearchCompliancePackages/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total compliance packs.
  builtin_compliance_num
    integer    Number of built-in compliance packs.
  customized_compliance_num
    integer    Number of custom compliance packs.
  disabled_compliance_num
    integer    Number of disabled compliance packs.
  enabled_compliance_num
    integer    Number of enabled compliance packs.
  compliance_packages.[N].uuid
    string    Compliance pack UUID.
  compliance_packages.[N].name
    string    Compliance pack name.
  compliance_packages.[N].version
    string    Compliance pack version.
  compliance_packages.[N].owner
    string    Compliance pack owner.
  compliance_packages.[N].spec_catalog_vo_list.[N].uuid
    string    Unique ID (UUID) of a directory.
  compliance_packages.[N].spec_catalog_vo_list.[N].serial_number
    integer    Directory location sequence.
  compliance_packages.[N].spec_catalog_vo_list.[N].level_number
    integer    Directory hierarchy.
  compliance_packages.[N].spec_catalog_vo_list.[N].root
    string    UUID of the compliance pack where the directory is located.
  compliance_packages.[N].spec_catalog_vo_list.[N].parent
    string    UUID of the parent directory of the directory. If the directory is at the first layer, the value is the UUID of the compliance pack.
  compliance_packages.[N].spec_catalog_vo_list.[N].is_leaf
    boolean    Whether the directory is a leaf node.
    **0**: No
    **1**: Yes
  compliance_packages.[N].spec_catalog_vo_list.[N].check_items.[N].uuid
    string    Check item UUID.
  compliance_packages.[N].spec_catalog_vo_list.[N].check_items.[N].name
    string    Check item name.
  compliance_packages.[N].description
    string    Description of the compliance pack.
  compliance_packages.[N].classify
    string    Compliance pack category.
  compliance_packages.[N].areas
    string    Applicable domain of the compliance pack.
  compliance_packages.[N].region
    string    Region where the compliance pack applies.
  compliance_packages.[N].state
    integer    Compliance pack status.
    **0**: disabled.
    **1**: enabled
  compliance_packages.[N].type
    integer    Compliance pack type.
    **0**: built-in
    **1**: custom
  compliance_packages.[N].check_items_num
    integer    Number of check items in the compliance pack.
  compliance_packages.[N].has_auto_check_items
    boolean    Whether the compliance pack contains automatic check items.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "builtin_compliance_num": 10,
  "compliance_packages": [
    {
      "areas": "test",
      "check_items_num": 0,
      "classify": "test",
      "description": "test spec",
      "has_auto_check_items": true,
      "name": "testForApie",
      "owner": "l123",
      "region": "test",
      "spec_catalog_vo_list": [
        {
          "check_items": [
            {
              "name": "test checkitem",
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
    }
  ],
  "count": 10,
  "customized_compliance_num": 10,
  "disabled_compliance_num": 10,
  "enabled_compliance_num": 10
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
