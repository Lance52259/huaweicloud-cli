# BatchDeleteTrashes

Delete components in the recycle bin in batches

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `DELETE /cloudartifact/v5/trashes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N].format
    optional    string    body    Repository type
  --[N].id
    optional    string    body    Repository id
  --[N].include_pattern
    optional    string    body    Path whitelist
  --[N].status
    optional    string    body    Status
  --[N].uri
    optional    string    body    URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact BatchDeleteTrashes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact BatchDeleteTrashes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "format": "string",
    "id": "string",
    "include_pattern": "string",
    "status": "string",
    "uri": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact BatchDeleteTrashes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.successNum
    integer    **Definition**
    Number of successful items.
    **Range**
    N/A.
  result.failedNum
    integer    **Definition**
    Number of failed items.
    **Range**
    N/A.
  result.failedMessages.[N]
    array<string>    **Definition**
    The failure cause.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "failedMessages": [
      "string"
    ],
    "failedNum": 0,
    "successNum": 0
  },
  "status": "success",
  "trace_id": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
