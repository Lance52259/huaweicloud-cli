# ListOfficialTemplate

Querying Official Templates

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/template/officialtemplates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    optional    string    query    Name of the template used for fuzzy query.
  --page
    optional    string    query    Page number, indicating that the query starts from this page.
  --page_size
    optional    string    query    Number of items displayed on each page. The value of page_size is no more than 100.
```

## Examples

```bash
hcloud CodeArtsBuild ListOfficialTemplate --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.total_size
    number    Total number of items.
  result.items.[N].language
    string    Languages supported by templates.
  result.items.[N].favourite
    boolean    Whether to favorite a template.
  result.items.[N].uuid
    string    uuid
  result.items.[N].type
    string    Template type.
  result.items.[N].name
    string    Template name.
  result.items.[N].weight
    number    Weight.
  result.items.[N].scope
    string    Template type. The default value is custom for user-defined templates, and official for official templates.
  result.items.[N].description
    string    Template description.
  result.items.[N].nick_name
    string    Nickname.
  result.items.[N].public
    boolean    Whether the template is public.
  result.items.[N].tool_type
    string    Build tool type, such as Mono, npm, and Maven.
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
    "items": [
      {
        "description": "123",
        "favourite": false,
        "name": "oych_test_temp_ladadad12122313",
        "nick_name": "021",
        "parameters": [
          {
            "name": "hudson.model.StringParameterDefinition",
            "params": [
              {
                "limits": null,
                "name": "name",
                "value": "codeBranch"
              },
              {
                "limits": null,
                "name": "type",
                "value": "normalparam"
              },
              {
                "limits": null,
                "name": "defaultValue",
                "value": "master"
              },
              {
                "limits": null,
                "name": "description",
                "value": "Code branch, predefined parameters"
              },
              {
                "limits": null,
                "name": "deletion",
                "value": "false"
              },
              {
                "limits": null,
                "name": "defaults",
                "value": "true"
              },
              {
                "limits": null,
                "name": "staticVar",
                "value": "false"
              },
              {
                "limits": null,
                "name": "sensitiveVar",
                "value": "false"
              }
            ]
          }
        ],
        "public": true,
        "scope": "custom",
        "template": {
          "steps": null
        },
        "type": "codeci",
        "uuid": "2d9031c079624376824fe1e2731615dc",
        "weight": 0
      },
      {
        "description": "oych_test_sdk_template",
        "favourite": false,
        "name": "oych_test_sdk_template",
        "nick_name": "021",
        "parameters": [
          {
            "name": "hudson.model.StringParameterDefinition",
            "params": [
              {
                "limits": null,
                "name": "name",
                "value": "codeBranch"
              },
              {
                "limits": null,
                "name": "type",
                "value": "normalparam"
              },
              {
                "limits": null,
                "name": "defaultValue",
                "value": "master"
              },
              {
                "limits": null,
                "name": "description",
                "value": "Code branch, predefined parameters"
              },
              {
                "limits": null,
                "name": "deletion",
                "value": "false"
              },
              {
                "limits": null,
                "name": "defaults",
                "value": "true"
              },
              {
                "limits": null,
                "name": "staticVar",
                "value": "false"
              },
              {
                "limits": null,
                "name": "sensitiveVar",
                "value": "false"
              }
            ]
          }
        ],
        "public": true,
        "scope": "custom",
        "template": {
          "steps": null
        },
        "type": "codeci",
        "uuid": "e6e1ac0c94254534bd6c952f201d621d",
        "weight": 0
      }
    ],
    "total_size": 41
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
