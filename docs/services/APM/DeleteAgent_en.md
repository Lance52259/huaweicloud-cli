# DeleteAgent

This API is used to delete an Agent.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/apm-service/agent-mgr/delete-agent`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    body    Application ID.
  --instance_list.[N]
    required    array<integer>    body    Instance list.
  --region
    required    string    body    Region name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM DeleteAgent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM DeleteAgent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_id": 1,
    "instance_list": [
      {}
    ],
    "region": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM DeleteAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "delete_status": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
