# ResizeEngine

This API is used to change microservice engine specifications.

- Service: CSE (CSE)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/enginemgr/engines/{{engine_id}}/resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Default enterprise project: default. Default ID: 0.
  --engine_id
    required    string    path    Engine ID.
  --flavor
    required    string    body    New flavor.
  --inputs.{*}
    optional    string    body    New configuration, which overwrites the **input** parameter of the component.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSE ResizeEngine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE ResizeEngine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "flavor": "string",
    "inputs": {
      "{*}": "value"
    }
  },
  "path": {
    "engine_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSE ResizeEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Engine ID.
  name
    string    Engine name.
  job_id
    integer    jobID。
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "string",
  "job_id": 0,
  "name": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
