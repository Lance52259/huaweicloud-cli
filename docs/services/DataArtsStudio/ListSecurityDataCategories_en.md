# ListSecurityDataCategories

This API is used to query the data classification list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/data-category`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## Examples

```bash
hcloud DataArtsStudio ListSecurityDataCategories --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of data categories
  category_groups.[N].category_id
    string    Classification ID
  category_groups.[N].category_name
    string    Classification name
  category_groups.[N].description
    string    Classification description
  category_groups.[N].category_level
    integer    Classification level
  category_groups.[N].rule_list.[N].uuid
    string    rule id
  category_groups.[N].rule_list.[N].rule_type
    string    rule type
  category_groups.[N].rule_list.[N].secrecy_level
    string    secrecy level
  category_groups.[N].rule_list.[N].secrecy_level_num
    integer    secrecy level number
  category_groups.[N].rule_list.[N].name
    string    rule name
  category_groups.[N].rule_list.[N].guid
    string    guid
  category_groups.[N].rule_list.[N].enable
    boolean    indicating the enabled status of a rule
  category_groups.[N].rule_list.[N].method
    string    rule method, REGULAR, NONE, DEFAULT, COMBINE
  category_groups.[N].rule_list.[N].content_expression
    string    content expression
  category_groups.[N].rule_list.[N].column_expression
    string    column expression
  category_groups.[N].rule_list.[N].commit_expression
    string    commit expression
  category_groups.[N].rule_list.[N].combine_expression
    string    Condition expression
  category_groups.[N].rule_list.[N].project_id
    string    project id
  category_groups.[N].rule_list.[N].description
    string    rule description
  category_groups.[N].rule_list.[N].created_by
    string    creator
  category_groups.[N].rule_list.[N].created_at
    integer    create time
  category_groups.[N].rule_list.[N].updated_by
    string    updator
  category_groups.[N].rule_list.[N].updated_at
    integer    update timne
  category_groups.[N].rule_list.[N].builtin_rule_id
    string    builtin rule id
  category_groups.[N].rule_list.[N].category_id
    string    data category id
  category_groups.[N].rule_list.[N].instance_id
    string    instance id
  category_groups.[N].rule_list.[N].match_type
    string    match type
  category_groups.[N].root_id
    string    Root node of the classification tree
  category_groups.[N].parent_id
    string    Parent classification ID
  category_groups.[N].category_path
    string    Classification path
  category_groups.[N].create_by
    string    Creator
  category_groups.[N].create_time
    integer    Creation time
  category_groups.[N].update_by
    string    User who performs an update
  category_groups.[N].update_time
    integer    Update time
  category_groups.[N].project_id
    string    Project ID
  category_groups.[N].instance_id
    string    Instance ID
  category_groups.[N].synchronize
    boolean    Synchronization (By default, all assets are synchronized.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category_groups": [
    {
      "category_id": "555fb01bfcf04fed8623f6cfe81ef9b8",
      "category_level": 0,
      "category_name": "Test classification name",
      "category_path": "Test classification name",
      "children": [],
      "create_by": "chenxiaoyu",
      "create_time": 1717055180592,
      "description": "this is a example catagory",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "parent_id": "-1,",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "root_id": "555fb01bfcf04fed8623f6cfe81ef9b8",
      "rule_list": null,
      "synchronize": false,
      "update_by": null,
      "update_time": null
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
