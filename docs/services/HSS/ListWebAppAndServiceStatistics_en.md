# ListWebAppAndServiceStatistics

This API is used to query the number of servers with a web service, web application, and database.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/web-app-and-service-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --catalogue
    required    string    query    **Definition**
    Asset type.
    **Constraints**
    N/A
    **Range**
    - **web_cms**: web application
    - **web_service**: web service
    - **database**: database
    
    **Default Value**
    N/A
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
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
  --name
    optional    string    query    **Definition**
    Web application, web service, or database name
    **Constraints**
    N/A
    **Range**
    It can contain 0 to 64 characters.
    **Default Value**
    N/A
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

1. Run `hcloud HSS ListWebAppAndServiceStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebAppAndServiceStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "catalogue": "value",
    "category": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListWebAppAndServiceStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Number of web applications, web services, and database fingerprints
    **Range**
    Minimum value:0; maximum value: 300,000
  data_list.[N].name
    string    **Definition**
    Web application, web service, and database asset name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].num
    integer    **Definition**
    Web applications, web services, and database assets - Number of servers with the assets
    **Range**
    Minimum value:0; maximum value: 300,000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "name": "tomcat",
      "num": 1
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
