# ListTemplatesTwo

Sets whether a repository is in public or private state.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `PUT /v2/repositories/{{repository_uuid}}/template-status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_uuid
    required    string    path    Specifies the repository ID.
  --template_type
    required    string    body    Template Type
  --code_description
    optional    string    body    Code Template Description
  --code_title
    optional    string    body    Code Template Name
  --creator_name
    optional    string    body    Name of the creator
  --entertype.[N]
    optional    array<string>    body    Template Type
  --languages.[N]
    optional    array<string>    body    Language
  --plateform.[N]
    optional    array<string>    body    Template Platform
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListTemplatesTwo/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListTemplatesTwo/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "code_description": "string",
    "code_title": "string",
    "creator_name": "string",
    "entertype": [
      {}
    ],
    "languages": [
      {}
    ],
    "plateform": [
      {}
    ],
    "template_type": "string"
  },
  "path": {
    "repository_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListTemplatesTwo/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result
    string    Result
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": null,
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
