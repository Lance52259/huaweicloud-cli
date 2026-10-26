# UpdateApplication

Update Application.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/applications/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    Application ID.
  --name
    required    string    body    The name of the modified application.
  --description
    optional    string    body    Description。
  --is_collection
    optional    boolean    body    Whether to collect.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateApplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateApplication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "value",
    "is_collection": true,
    "name": "value"
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    The ID of the modified application.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
