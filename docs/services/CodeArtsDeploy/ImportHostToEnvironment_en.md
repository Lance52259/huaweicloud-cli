# ImportHostToEnvironment

Importing Hosts to an Environment.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/applications/{{application_id}}/environments/{{environment_id}}/hosts/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
  --group_id
    required    string    body    Host cluster ID
  --host_ids.[N]
    required    array<string>    body    Host ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ImportHostToEnvironment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ImportHostToEnvironment --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_id": "4b0cb2f098174d38b0c15645c13eae6f",
    "host_ids": [
      {}
    ]
  },
  "path": {
    "application_id": "value",
    "environment_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ImportHostToEnvironment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.[N]
    array<string>    Host ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    "c5fa45c92c0849229d003d98f52617eb"
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
