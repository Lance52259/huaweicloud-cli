# UpdateWebTamperRaspPath

This API is used to modify the Tomcat bin directory protected by dynamic WTP.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/wtp/{{host_id}}/rasp-path`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID. Only Linux servers are supported. For this parameter to be valid, the server must have WTP enabled, or the WTP policy is not deleted after WTP is disabled.
    **Constraints**
    You need to use the ListWtpProtectHost API to query the list of servers protected by WTP. In the response body of the ListWtpProtectHost API, the **host_id** whose **os_type** is Linux is the ID of the server that meets the query conditions.
    **Range**
    Length: 1 to 256 characters
    **Default Value**
    N/A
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
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --rasp_path
    required    string    body    **Definition**
    Tomcat bin directory for dynamic WTP.
    **Constraints**
    The Tomcat bin directory of dynamic WTP can be configured only for Linux servers.
    **Range**
    Length: 1 to 256 characters. The value must start with a slash (/) and cannot end with a slash (/). Only letters, numbers, underscores (_), hyphens (-), and periods (.) are allowed.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS UpdateWebTamperRaspPath --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateWebTamperRaspPath --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "rasp_path": "value"
  },
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_name": "value"
  }
}
```

```bash
hcloud HSS UpdateWebTamperRaspPath --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
