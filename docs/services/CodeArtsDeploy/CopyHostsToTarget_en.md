# CopyHostsToTarget

This API is used to clone hosts to the target host cluster in batches.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/resources/host-groups/{{group_id}}/hosts/replication`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Source host cluster ID
  --host_uuids.[N]
    required    array<string>    body    Host ID list
  --target_group_id
    required    string    body    Target host cluster ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy CopyHostsToTarget --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy CopyHostsToTarget --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "host_uuids": [
      {}
    ],
    "target_group_id": "ca1d16c68ecb426c83f9ba1a57ce55f6"
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy CopyHostsToTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result
    boolean    Returned result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true,
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
