# UploadReportLogo

This API is used to upload a security report logo.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/report/logo/upload`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --file
    required    file    formData    **Definition**
    Uploaded file.
    **Constraints**
    The file format is image/jpeg, image/png, image/jpg, or image/bmp.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS UploadReportLogo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UploadReportLogo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS UploadReportLogo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  logo_id
    string    **Definition**
    Unique ID of the logo file.
    **Range**
    Length: 0 to 256 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logo_id": "123"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
