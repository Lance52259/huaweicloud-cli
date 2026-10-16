# ListVulAffectImageApps

This API is used to view the software information of the images affected by a vulnerability.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/vulnerability/{{image_id}}/apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Image ID.
  --image_type
    required    string    query    Image type. Its value can be:
    - **local**: local image
    - **registry**: repository image
    - **cicd**: CI/CD image
    - **cluster**: cluster image
  --is_handled
    required    boolean    query    Handled or not.
  --vul_id
    required    string    query    Vulnerability ID.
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. Run `hcloud HSS ListVulAffectImageApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulAffectImageApps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_type": "value",
    "is_handled": true,
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulAffectImageApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].app_name
    string    Software
  data_list.[N].paths.[N].status
    string    Handle Status
  data_list.[N].paths.[N].app_version
    string    Software version
  data_list.[N].paths.[N].app_path
    string    Software Path
  data_list.[N].rule
    string    Rules
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "xxx",
      "paths": [
        {
          "app_path": "xxx",
          "app_version": "xxx",
          "status": "xxx"
        }
      ],
      "rule": "xxx"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
