# ShowTemplate

This API is used to query a specific template based on its UUID.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/template/{{uuid}}/custom`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --uuid
    required    string    path    uuid
```

## Examples

```bash
hcloud CodeArtsBuild ShowTemplate --cli-profile=profileName --uuid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.favourite
    boolean    Indicates whether to add a template to favorites.
  result.nick_name
    string    Nickname
  result.id
    string    ID in the database.
  result.uuid
    string    uuid
  result.template.steps.[N].properties.{*}
    object    Specific Construction Procedure
  result.template.steps.[N].module_id
    string    Indicates the ID of the building module.
  result.template.steps.[N].name
    string    Building Module Name
  result.template.steps.[N].version
    string    Build version
  result.template.steps.[N].enable
    boolean    Whether to enable this feature.
  result.template.actions
    object    Build the action in the steps
  result.template.auto_update_sub_module
    boolean    Whether the sub-modules are updated automatically
  result.template.image
    string    Configure the image address
  result.template.image_source
    string    Configure the address of the image source
  result.type
    string    Template category.
  result.public
    boolean    Whether the Template Is Public
  result.name
    string    Template Naming
  result.create_time
    string    Created
  result.domain_id
    string    domainId
  result.weight
    number    Weight
  result.user_id
    string    User ID.
  result.user_name
    string    User Name
  result.domain_name
    string    Domain Name
  result.scope
    string    Template scope. The default value is custom for a user-defined template.
  result.description
    string    Template Description
  result.tool_type
    string    Build tool type, which can be YAML build or action build.
  result.intl_description
    object    intl Description
  result.parameters.[N].name
    string    Parameter definition name. The default value is hudson.model.StringParameterDefinition.
  result.parameters.[N].params.[N].name
    string    Parameter Field Name
  result.parameters.[N].params.[N].value
    string    Parameter Field Value
  result.parameters.[N].params.[N].limits.[N].disable
    string    Indicates whether the configuration takes effect. The default value is 0, indicating that the configuration takes effect.
  result.parameters.[N].params.[N].limits.[N].display_name
    string    Name of a parameter.
  result.parameters.[N].params.[N].limits.[N].name
    string    Parameter
  result.i18n
    object    i18n
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "create_time": "2025-05-19T15:00:40.000+00:00",
    "description": "",
    "domain_id": "764f03980afc4e5c97a1a9a73c1d707a",
    "domain_name": "hwstaff_codeci_gray",
    "favourite": true,
    "i18n": {},
    "id": "1772",
    "intl_description": {},
    "name": "test-123",
    "nick_name": "gray1",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "name": "name",
            "value": "codeBranch"
          },
          {
            "name": "type",
            "value": "normalparam"
          },
          {
            "name": "defaultValue",
            "value": "master"
          },
          {
            "name": "description",
            "value": "Code branch, system predefined parameters"
          },
          {
            "name": "deletion",
            "value": "false"
          },
          {
            "name": "defaults",
            "value": "true"
          },
          {
            "name": "staticVar",
            "value": "false"
          },
          {
            "name": "sensitiveVar",
            "value": "false"
          }
        ]
      }
    ],
    "public": true,
    "scope": "custom",
    "template": {
      "auto_update_sub_module": false,
      "image": false,
      "image_source": false,
      "steps": [
        {
          "enable": true,
          "module_id": "devcloud2018.codeci_action_20018.action",
          "name": "Upload the software package to the software release repository",
          "properties": {},
          "version": null
        }
      ]
    },
    "tool_type": "",
    "type": "codeci",
    "user_id": "6d7a54d45bf44a0684a7a682f719ffd9",
    "user_name": "hwstaff_codeci_gray",
    "uuid": "f79b7d8a71b34bd8b3f2bb5fabf06f5c",
    "weight": 0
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
