# UpdateDocument

Modifying a Custom Job.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/documents/{{document_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --document_id
    required    string    path    -
  --content
    required    string    body    Job content, DSL statement. The maximum length is 64 KB.
  --name
    required    string    body    Job Name
  --description
    optional    string    body    Description
  --risk_level
    optional    string    body    Risk Level
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateDocument --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateDocument --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "string",
    "description": "string",
    "name": "string",
    "risk_level": "LOW"
  },
  "path": {
    "document_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    **Definition**:
    Job ID returned by the system after a job is edited.
    **Value range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "DM20250701180239xxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
