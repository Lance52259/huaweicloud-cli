# ListRulesets

This API is used to query the rule set list based on conditions such as the project ID and language.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rulesets`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    optional    string    query    Rule Set Type
    
    '0 indicates that only the system rule set is queried. 1 indicates that only the user-defined rule set is queried. 2 indicates that only the user-defined rule sets are queried. '0,1,2' or'Query all'
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Pagination index, offset
```

## Examples

```bash
hcloud CodeArtsCheck ListRulesets --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  info.[N].template_id
    string    Rule Set ID
  info.[N].language
    string    Rule Set Language
  info.[N].template_name
    string    Rule Set
  info.[N].creator_id
    string    Creator ID.
  info.[N].creator_name
    string    Creator name
  info.[N].template_create_time
    string    Creator Time
  info.[N].is_used
    string    Indicates the usage status. 1: in use; 0: idle.
  info.[N].rule_ids
    string    ID of a rule in a rule set.
  info.[N].is_default
    string    Indicates whether the default rule set of the language is used. 0: no; 1: yes
  info.[N].is_devcloud_project_default
    string    Indicates whether the rule set is the default rule set of the language in the project. 0: no; 1: yes.
  info.[N].is_default_template
    string    Indicates whether the rule set is a system rule set. 0: no; 1: yes.
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "info": [
    {
      "creator_id": "ae161856f2604229ae12056478a7919f",
      "creator_name": "Mr. Yang",
      "is_default": "0",
      "is_default_template": "1",
      "is_devcloud_project_default": "0",
      "is_used": "0",
      "language": "Java",
      "rule_ids": "",
      "template_create_time": "2021-10-21T02:14:55Z",
      "template_id": "9698e0cb9d2441c3bd8cec5f8641696e",
      "template_name": "test1111"
    },
    {
      "creator_id": "ae161856f2604229ae12056478a7919f",
      "creator_name": "Mr. Yang",
      "is_default": "0",
      "is_default_template": "1",
      "is_devcloud_project_default": "1",
      "is_used": "1",
      "language": "cpp",
      "rule_ids": "11152,11153,11154,11155",
      "template_create_time": "2021-10-21T02:14:55Z",
      "template_id": "9698e0cb9d2441c3bd8cec5f8641696e",
      "template_name": "test222"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
