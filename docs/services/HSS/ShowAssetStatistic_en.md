# ShowAssetStatistic

This API is used to collect statistics on assets, such as accounts, ports, and processes.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --host_id
    optional    string    query    **Definition**
    Unique ID of a server.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ShowAssetStatistic --cli-profile=profileName --project_id=value --category=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  account_num
    integer    **Definition**
    Total number of server accounts on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  port_num
    integer    **Definition**
    Total number of open ports on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  process_num
    integer    **Definition**
    Total number of processes on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  app_num
    integer    **Definition**
    Total number of software installed on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  auto_launch_num
    integer    **Definition**
    Total number of auto-started processes on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  web_framework_num
    integer    **Definition**
    Total number of web frameworks deployed on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  web_site_num
    integer    **Definition**
    Total number of websites deployed on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  jar_package_num
    integer    **Definition**
    Total number of JAR packages on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  kernel_module_num
    integer    **Definition**
    Total number of kernel modules loaded to the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  web_service_num
    integer    **Definition**
    Total number of web services deployed on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  web_app_num
    integer    **Definition**
    Total number of web applications deployed on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
  database_num
    integer    **Definition**
    Total number of databases deployed on the assets (servers or containers) that meet the query criteria.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_num": 5,
  "app_num": 5,
  "auto_launch_num": 5,
  "database_num": 1,
  "jar_package_num": 5,
  "kernel_module_num": 5,
  "port_num": 5,
  "process_num": 5,
  "web_app_num": 8,
  "web_framework_num": 5,
  "web_service_num": 2,
  "web_site_num": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
