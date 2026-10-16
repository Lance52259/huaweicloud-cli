# ShowQuotaStatisticsInfo

Asset Management - Overview - Asset Status - Protection Quota Statistics

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/overview/status/quota`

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
hcloud HSS ShowQuotaStatisticsInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].version
    string    version
  data_list.[N].idle_num
    integer    Total number of idle resources
  data_list.[N].used_num
    integer    Total in use
  data_list.[N].total_num
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "idle_num": 1040,
      "total_num": 1048,
      "used_num": 8,
      "version": "hss.version.enterprise"
    },
    {
      "idle_num": 6,
      "total_num": 14,
      "used_num": 8,
      "version": "hss.version.container.enterprise"
    },
    {
      "idle_num": 12,
      "total_num": 16,
      "used_num": 4,
      "version": "hss.version.basic"
    },
    {
      "idle_num": 3,
      "total_num": 4,
      "used_num": 1,
      "version": "hss.version.wtp"
    },
    {
      "idle_num": 614,
      "total_num": 632,
      "used_num": 18,
      "version": "hss.version.premium"
    }
  ],
  "total_num": 6
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
