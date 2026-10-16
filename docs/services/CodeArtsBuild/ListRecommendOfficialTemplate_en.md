# ListRecommendOfficialTemplate

Obtaining Recommended Templates

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v1/template/recommend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --branch
    required    string    body    Code repository branch name.
  --git_url
    required    string    body    Code repository address.
  --tags
    optional    string    body    Code repository tag.
```

## Examples

```bash
hcloud CodeArtsBuild ListRecommendOfficialTemplate --cli-profile=profileName --branch=value --git_url=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.total_size
    integer    Number of returned templates.
  result.items.[N].favourite
    boolean    Indicates whether to add a template to favorites.
  result.items.[N].nick_name
    string    Nickname
  result.items.[N].id
    string    ID in the database.
  result.items.[N].uuid
    string    uuid
  result.items.[N].template.steps.[N].properties.{*}
    object    Specific Construction Procedure
  result.items.[N].template.steps.[N].module_id
    string    Indicates the ID of the building module.
  result.items.[N].template.steps.[N].name
    string    Building Module Name
  result.items.[N].template.steps.[N].version
    string    Build version
  result.items.[N].template.steps.[N].enable
    boolean    Whether to enable this feature.
  result.items.[N].template.actions
    object    Build the action in the steps
  result.items.[N].template.auto_update_sub_module
    boolean    Whether the sub-modules are updated automatically
  result.items.[N].template.image
    string    Configure the image address
  result.items.[N].template.image_source
    string    Configure the address of the image source
  result.items.[N].type
    string    Template category.
  result.items.[N].public
    boolean    Whether the Template Is Public
  result.items.[N].name
    string    Template Naming
  result.items.[N].create_time
    string    Created
  result.items.[N].domain_id
    string    domainId
  result.items.[N].weight
    number    Weight
  result.items.[N].user_id
    string    User ID.
  result.items.[N].user_name
    string    User Name
  result.items.[N].domain_name
    string    Domain Name
  result.items.[N].scope
    string    Template scope. The default value is custom for a user-defined template.
  result.items.[N].description
    string    Template Description
  result.items.[N].tool_type
    string    Build tool type, which can be YAML build or action build.
  result.items.[N].intl_description
    object    intl Description
  result.items.[N].parameters.[N].name
    string    Parameter definition name. The default value is hudson.model.StringParameterDefinition.
  result.items.[N].parameters.[N].params.[N].name
    string    Parameter Field Name
  result.items.[N].parameters.[N].params.[N].value
    string    Parameter Field Value
  result.items.[N].parameters.[N].params.[N].limits.[N].disable
    string    Indicates whether the configuration takes effect. The default value is 0, indicating that the configuration takes effect.
  result.items.[N].parameters.[N].params.[N].limits.[N].display_name
    string    Name of a parameter.
  result.items.[N].parameters.[N].params.[N].limits.[N].name
    string    Parameter
  result.items.[N].i18n
    object    i18n
  error
    string    An error message is returned.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "items": [],
    "total_size": 0
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
