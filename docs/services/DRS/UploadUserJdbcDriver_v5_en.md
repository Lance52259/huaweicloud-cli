# UploadUserJdbcDriver

This API is used to upload a driver file.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/driver`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --driver_type
    required    string    query    Specifies the type of the driver file to be update. Values:
    - **db2**: DB2 for LUW
    - **informix**: Informix
  --file
    required    file    formData    Driver file. The driver file name contains 5 to 64 characters and ends with jar. If the file names are the same, the remote driver file will be replaced.
```

## Examples

1. Run `hcloud DRS UploadUserJdbcDriver/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UploadUserJdbcDriver/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "driver_type": "value"
  }
}
```

```bash
hcloud DRS UploadUserJdbcDriver/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
