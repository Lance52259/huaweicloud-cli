# ListUserJdbcDrivers

This API is used to query the driver file list.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/drivers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --driver_type
    required    string    query    Specifies the type of the driver file to be queried. Values:
    - **db2**: DB2 for LUW
    - **informix**: Informix
  --limit
    optional    integer    query    Number of items displayed on each page. Default value: **10**
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListUserJdbcDrivers/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListUserJdbcDrivers/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "driver_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListUserJdbcDrivers/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of driver files.
  items.[N].driver_name
    string    File name.
  items.[N].last_modified
    string    Last modification time.
  items.[N].size
    integer    File size, in bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 10,
  "items": [
    {
      "driver_name": "db2jcc_xxxxx.jar",
      "last_modified": "2020-09-01T18:50:20Z",
      "size": 102400000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
