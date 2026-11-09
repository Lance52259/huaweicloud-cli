# CreateTemplates

Creating a Build Template

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v3/templates/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    body    Template Naming
  --template.steps.[N].module_id
    required    string    body    Indicates the ID of the building module.
  --description
    optional    string    body    Template Description
  --parameters.[N].name
    optional    string    body    Parameter definition name. The default value is hudson.model.StringParameterDefinition.
  --parameters.[N].params.[N].limits.[N].disable
    optional    string    body    Indicates whether the configuration takes effect. The default value is 0, indicating that the configuration takes effect.
  --parameters.[N].params.[N].limits.[N].display_name
    optional    string    body    Name of a parameter.
  --parameters.[N].params.[N].limits.[N].name
    optional    string    body    Parameter
  --parameters.[N].params.[N].name
    optional    string    body    Parameter Field Name
  --parameters.[N].params.[N].value
    optional    string    body    Parameter Field Value
  --template.steps.[N].enable
    optional    boolean    body    Whether to enable this feature.
  --template.steps.[N].name
    optional    string    body    Building Module Name
  --template.steps.[N].properties.{*}
    optional    object    body    Specific Construction Procedure
  --template.steps.[N].version
    optional    string    body    Build version
  --tool_type
    optional    string    body    Type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild CreateTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild CreateTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "This is a description",
    "name": "example_name",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "limits": [
              {
                "disable": "string",
                "display_name": "string",
                "name": "string"
              }
            ],
            "name": "name",
            "value": "codeBranch"
          }
        ]
      }
    ],
    "template": {
      "steps": [
        {
          "enable": true,
          "module_id": "devcloud2018.codeci_action_20043.action",
          "name": "Maven",
          "properties": {
            "{*}": "value"
          },
          "version": 20231001.6
        }
      ]
    },
    "tool_type": "example_tool_type"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild CreateTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.favourite
    boolean    Indicates whether to add a template to favorites.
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
    "create_time": "2023-11-25T08:39:42.098+00:00",
    "description": "123",
    "domain_id": "60021bab32fd450aa2cb89226f425e06",
    "domain_name": "devcloud_codeci_z00485259_02",
    "favourite": false,
    "i18n": {},
    "id": "6561b2ced7a6751941fdc8cd",
    "intl_description": {},
    "name": "test_temp_ladadad12122313",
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
            "value": "codeBranch"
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
    "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
    "user_name": "devcloud_codeci_z00485259_02",
    "uuid": "2d9031c079624376824fe1e2731615dc",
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
