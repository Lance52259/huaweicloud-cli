# CreateTemplate

Creating a Build Template (Version 1)

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v1/template/create`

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

Run `hcloud CodeArtsBuild CreateTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild CreateTemplate --skeleton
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
hcloud CodeArtsBuild CreateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Task execution result.
  result.uuid
    string    uuid
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "uuid": "77176fe3a02c4a49af822360760a607d"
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
