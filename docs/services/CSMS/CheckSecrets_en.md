# CheckSecrets

Check the Secret Strength of Incoming Secret.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/secrets/checker/check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data
    required    object    body    Request data body of secrets checking.
  --type
    required    string    body    Secrets checking type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSMS CheckSecrets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS CheckSecrets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data": "this is a demo data",
    "type": "this is a demo type"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSMS CheckSecrets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  type
    string    Secrets checking type.
  data
    object    Response data body of secrets checking.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "this is a demo data",
  "type": "this is a demo type"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
