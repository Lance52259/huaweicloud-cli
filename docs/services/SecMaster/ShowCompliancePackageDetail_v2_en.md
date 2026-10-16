# ShowCompliancePackageDetail

This API is used to query compliance pack details.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/compliance-packages/{{compliance_packages_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud SecMaster ShowCompliancePackageDetail/v2 --cli-profile=profileName --project_id=value --X-Language=value --compliance_packages_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  uuid
    string    Compliance pack UUID.
  name
    string    Compliance pack name.
  version
    string    Compliance pack version.
  owner
    string    Compliance pack owner.
  spec_catalog_vo_list.[N].uuid
    string    Unique ID (UUID) of a directory.
  spec_catalog_vo_list.[N].serial_number
    integer    Directory location sequence.
  spec_catalog_vo_list.[N].level_number
    integer    Directory hierarchy.
  spec_catalog_vo_list.[N].root
    string    UUID of the compliance pack where the directory is located.
  spec_catalog_vo_list.[N].parent
    string    UUID of the parent directory of the directory. If the directory is at the first layer, the value is the UUID of the compliance pack.
  spec_catalog_vo_list.[N].is_leaf
    boolean    Whether the directory is a leaf node.
    **0**: No
    **1**: Yes
  spec_catalog_vo_list.[N].check_items.[N].uuid
    string    Check item UUID.
  spec_catalog_vo_list.[N].check_items.[N].name
    string    Check item name.
  description
    string    Description of the compliance pack.
  classify
    string    Compliance pack category.
  areas
    string    Applicable domain of the compliance pack.
  region
    string    Region where the compliance pack applies.
  state
    integer    Compliance pack status.
    **0**: disabled.
    **1**: enabled
  type
    integer    Compliance pack type.
    **0**: built-in
    **1**: custom
  check_items_num
    integer    Number of check items in the compliance pack.
  has_auto_check_items
    boolean    Whether the compliance pack contains automatic check items.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
          "name": "test spec",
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
