# CreateVocabulary

Create a vocabularies table and return vocabulary id. User could create up to 10 tables

- Service: SIS (SIS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/asr/vocabularies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --contents.[N]
    required    array<string>    body    The list of the vocabularies table and the length of the single vocabulary is up to 32.z
  --language
    required    string    body    language, only support chinese_mandarin
  --name
    required    string    body    the name of vocabularies table
  --description
    optional    string    body    the description of vocabularies table
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SIS CreateVocabulary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SIS CreateVocabulary --skeleton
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
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SIS CreateVocabulary --cli-profile=profileName --cli-jsonInput=request.json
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
  "error_code": "SIS.xxxx",
  "error_msg": "***"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
