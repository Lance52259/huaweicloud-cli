# ShowInstancePatchItems

This API is used to obtain the patch details of a node by page.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/patch/instance/compliant/{{instance_compliant_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --instance_compliant_id
    required    string    path    Compliance report ID
  --classification
    optional    string    query    Category
  --compliance_level
    optional    string    query    Compliance level
  --limit
    optional    integer    query    Number of records on each page
  --offset
    optional    integer    query    Offset
  --patch_status
    optional    string    query    Patch status
    INSTALLED: A patch has been installed.
    INSTALLED_OTHER: Other patches have been installed.
    MISSING: A patch is missing.
    REJECT: A patch is rejected.
    **FAILED**: A patch fails to be installed.
    PENDING_REBOOT: A patch has been installed and is waiting to be restarted.
  --severity_level
    optional    string    query    Severity
  --sort_dir
    optional    string    query    Sorting.
    -asc: The query results are displayed in ascending order.
    -desc: The query results are displayed in the descending order.
  --sort_key
    optional    string    query    Sorting field
    - installed_time: patch installation time
  --title
    optional    string    query    Patch name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ShowInstancePatchItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ShowInstancePatchItems --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_compliant_id": "value"
  },
  "query": {
    "classification": "value",
    "compliance_level": "value",
    "limit": 1,
    "offset": 1,
    "patch_status": "value",
    "severity_level": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "title": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ShowInstancePatchItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total quantity
  compliance_items.[N].instance_id
    string    Node ID
  compliance_items.[N].title
    string    Patch name
  compliance_items.[N].classification
    string    Category
  compliance_items.[N].severity_level
    string    Severity level
  compliance_items.[N].compliance_level
    string    Compliance level
  compliance_items.[N].patch_detail.installed_time
    integer    Installation time
  compliance_items.[N].patch_detail.patch_baseline_id
    string    Patch baseline ID
  compliance_items.[N].patch_detail.patch_baseline_name
    string    Patch baseline name
  compliance_items.[N].patch_detail.patch_status
    string    Patch status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compliance_items": [
    {
      "classification": "",
      "compliance_level": "UNSPECIFIED",
      "instance_id": "string",
      "patch_detail": {
        "installed_time": 1713864585000,
        "patch_baseline_id": "JX-f2d85e2554f7385cbbf2c23a01f41",
        "patch_baseline_name": "COC-EulerOSDefaultPatchBaseline",
        "patch_status": "PENDING_REBOOT"
      },
      "severity_level": "",
      "title": "string"
    }
  ],
  "count": 1
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
