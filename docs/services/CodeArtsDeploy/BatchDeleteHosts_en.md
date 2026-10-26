# BatchDeleteHosts

This API is used to delete hosts from a host cluster in batches.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/resources/host-groups/{{group_id}}/hosts/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Host cluster ID
  --host_id_list.[N]
    optional    array<string>    body    Host ID list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy BatchDeleteHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy BatchDeleteHosts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "host_id_list": [
      {}
    ]
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy BatchDeleteHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.[N]
    array<string>    Returned result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    "450c2301c9ea4d82a6d9a06ce59ba6b4"
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
