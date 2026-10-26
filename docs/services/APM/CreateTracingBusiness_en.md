# CreateTracingBusiness

This API is used to create an application for tracing.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/tracing/business/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --descp
    required    string    body    Description.
  --display_name
    required    string    body    Name displayed in the CMDB tree.
  --name
    required    string    body    Application name.
  --cmdb_datasource_type
    optional    string    body    Agent type. Options: **OTEL** and **SKYWALKING** (default).
  --eps_id
    optional    string    body    Enterprise project ID. **0**: ID of the default project.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM CreateTracingBusiness --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM CreateTracingBusiness --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cmdb_datasource_type": "value",
    "descp": "value",
    "display_name": "value",
    "eps_id": "value",
    "name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM CreateTracingBusiness --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": 404547,
  "ok": "ok"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
