# CreateDocument

Creating a Custom Job

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/documents`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --content
    required    string    body    Job content, DSL statement. The maximum length is 64 KB.
  --enterprise_project_id
    required    string    body    Enterprise project ID
  --name
    required    string    body    Job Name
  --risk_level
    required    string    body    Risk Level.
    - LOW:low.
    - MEDIUM:medium.
    - HIGH:high.
  --description
    optional    string    body    Description
  --tags.[N].key
    optional    string    body    Key of a tag
  --tags.[N].value
    optional    string    body    Tag value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateDocument --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateDocument --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "name": "string",
    "risk_level": "LOW",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    **Definition**:
    Job ID returned by the system when a job is created.
    **Value range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "DM20250701180239xxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
