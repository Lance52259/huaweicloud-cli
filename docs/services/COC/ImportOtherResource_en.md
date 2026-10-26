# ImportOtherResource

Import IDC Offline Resources.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/other-resources/import`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --file
    required    file    formData    Upload the template Excel file for physical machines/virtual machines/middleware devices (including relevant device information).
  --region_id
    required    string    formData    region id.
  --type
    required    string    formData    import type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ImportOtherResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ImportOtherResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file",
    "region_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ImportOtherResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
