# ImportOtherResource

Import IDC Offline Resources.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/other-resources/import`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --file
    required    file    formData    Upload the template Excel file for physical machines/virtual machines/middleware devices (including relevant device information).
  --region_id
    required    string    formData    region id.
  --type
    required    string    formData    import type.
```

## Examples

1. Run `hcloud COC ImportOtherResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ImportOtherResource --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "formData": {
    "file": "path/to/file",
    "region_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC ImportOtherResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    integer    the number of successful validations refers to the count of data entries in the Excel sheet that have passed the validation check.
  total
    integer    the total number of entries refers to the total number of data entries in the Excel sheet.
  error_list.[N]
    array<string>    the collection of failure information refers to the combination of error messages from validation failures in an Excel spreadsheet.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "value": {
    "data": {
      "errorList": [],
      "success": 25,
      "total": 25
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
