# ShowProjectE2eSetting

This API is used to obtain the E2E settings of a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/e2e-setting`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CodeArtsRepo ShowProjectE2eSetting/v4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  e2e_policies.auto_extract
    boolean    **Definition**:
    Whether to enable automatic extraction of IDs.
    **Value range**:
    true: yes; false: no
  e2e_policies.prefix_symbol
    string    **Definition**:
    Set of ID prefixes for automatic extraction separated by commas (,)
    **Value range**:
    A prefix can contain a maximum of 200 characters. A maximum of 10 prefixes can be configured.
  e2e_policies.separator
    string    **Definition**:
    Separator for automatic extraction
  e2e_policies.suffix_symbol
    string    **Definition**:
    ID suffix of automatic extraction
  req.active
    boolean    **Definition**:
    Whether to enable integration with CodeArts Req.
    **Value range**:
    true: yes; false: no
  req.branches
    string    **Definition**:
    Enable branch list that can be excluded and associated with specified categories. The branch refers to the target branch of the merge request. Multiple branches can be separated by commas (,) or regular expressions. Only regular expressions can be configured at the project and repository group levels.
  req.branches_type
    string    **Definition**:
    Branch type, which can be text or regular expression.
    **Value range**:
    plain: text; regex: regular expression
  req.project_type
    string    **Definition**:
    Type of the associated CodeArts Req project
    **Value range**:
    scrum: Scrum project; ipd: IPD project; xboard: Kanban project
  req.categories
    string    **Definition**:
    List of association types, separated by commas (,)
  req.category_codes
    string    **Definition**:
    List of associable type codes, which are separated by commas (,)
  req.exclude_statuses
    string    **Definition**:
    List of excluded states, separated by commas (,)
  req.exclude_status_codes
    string    **Definition**:
    List of excluded state codes, separated by commas (,)
  link.active
    boolean    **Definition**:
    Whether to enable the integration with Link.
    **Value range**:
    true: yes; false: no
  link.url
    string    **Definition**:
    Interconnection address of the Link service
  link.app_auth_type
    string    **Definition**:
    AK/SK for interconnecting with Link. ak_sk: AK and SK are used for authentication.
  link.app_ak
    string    **Definition**:
    AK for interconnecting with Link
  link.app_sk
    string    **Definition**:
    SK for interconnecting with Link. If the SK has been configured, the mask in the format of ************ is returned.
  link.categories
    string    **Definition**:
    List of association types, separated by commas (,).
  link.exclude_statuses
    string    **Definition**:
    List of excluded states, separated by commas (,).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "e2e_policies": {
    "auto_extract": true,
    "prefix_symbol": "TicketNo",
    "separator": ";",
    "suffix_symbol": "\\\\n"
  },
  "link": {
    "active": true,
    "app_ak": "testak",
    "app_auth_type": "ak_sk",
    "app_sk": "************",
    "categories": "IR",
    "exclude_statuses": "First release",
    "url": "https://demo.com"
  },
  "req": {
    "active": true,
    "branches": "dev",
    "branches_type": "plain",
    "categories": "Epic,Story",
    "category_codes": "5,7",
    "exclude_status_codes": "1,3",
    "exclude_statuses": "New, resolved",
    "project_type": "scrum"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
