# ListVulContainerApps

This API is used to query container application information affected by a vulnerability.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/container/apps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --container_id
    required    string    query    Affected container ID
  --handle_status
    required    string    query    Vulnerability handling status. The options are as follows:
      - unhandled
      - handled
  --vul_id
    required    string    query    Vulnerability ID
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
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
```

## Examples

1. Run `hcloud HSS ListVulContainerApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulContainerApps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulContainerApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number.
  data_list.[N].app_name
    string    Software Name
  data_list.[N].paths.[N].status
    string    Handling status
  data_list.[N].paths.[N].app_version
    string    Software version
  data_list.[N].paths.[N].app_path
    string    Software path
  data_list.[N].rule
    string    Rule
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "nginx",
      "paths": [
        {
          "app_path": "/opt/nginx",
          "app_version": "1.0.1",
          "status": "vul_status_unfix"
        }
      ],
      "rule": "your nginx version has this vulnerability. Current version xxx."
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
