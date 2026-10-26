# SyncUserJdbcDriver

This API is used to synchronize a driver file.

- Service: DRS (DRS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/jobs/{{job_id}}/update-driver`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --driver_name
    required    string    body    Name of the JDBC driver file. The value contains 5 to 64 characters and ends with .jar.
  --driver_type
    required    string    body    Specifies the type of the driver file to be synchronized. Values:
    - **db2**: DB2 for LUW
    - **informix**: Informix
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS SyncUserJdbcDriver/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS SyncUserJdbcDriver/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "driver_name": "value",
    "driver_type": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS SyncUserJdbcDriver/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Missing response body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
