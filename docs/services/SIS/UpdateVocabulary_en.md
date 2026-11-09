# UpdateVocabulary

Update vocabularies table and return vocabulary id

- Service: SIS (SIS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/asr/vocabularies/{{vocabulary_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vocabulary_id
    required    string    path    vocabulary id
  --contents.[N]
    required    array<string>    body    specific vocabularies
  --language
    required    string    body    the language of the vocabularies table, only support chinese_mandarin
  --name
    required    string    body    name of vocabularies table
  --description
    optional    string    body    description of vocabularies table
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SIS UpdateVocabulary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SIS UpdateVocabulary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "contents": [
      {}
    ],
    "description": "string",
    "language": "chinese_mandarin",
    "name": "string"
  },
  "path": {
    "project_id": "value",
    "vocabulary_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SIS UpdateVocabulary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vocabulary_id
    string    vocabulary id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vocabulary_id": "CFD08A32-6176-4ad7-92F9-11ED015C8109"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SIS.0201",
  "error_msg": "***"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
