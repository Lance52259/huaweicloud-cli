# ShowWebFrameworkTop

Asset Management - Overview - Web Framework Top

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/overview/statistics/top/web-framework`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud HSS ShowWebFrameworkTop --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of top 5 items.
    **Range**
    0 to 5
  data_list.[N].name
    string    **Definition**
    Name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_num
    integer    **Definition**
    Number of servers.
    **Range**
    The value ranges from 0 to 2,147,483,647.
  data_list.[N].percentage
    integer    **Definition**
    Server usage percentage.
    **Range**
    0 to 100 percent
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "host_num": 21,
      "name": "fastjson-1.2.83.jar",
      "percentage": 12
    },
    {
      "host_num": 4,
      "name": "jackson-databind-2.13.5.jar",
      "percentage": 2
    },
    {
      "host_num": 4,
      "name": "jackson-databind-2.15.0.jar",
      "percentage": 2
    },
    {
      "host_num": 3,
      "name": "jackson-databind-2.15.2.jar",
      "percentage": 1
    },
    {
      "host_num": 3,
      "name": "spring-core-5.3.31.jar",
      "percentage": 1
    }
  ],
  "total_num": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
