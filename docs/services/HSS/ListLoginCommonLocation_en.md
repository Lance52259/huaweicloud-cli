# ListLoginCommonLocation

This API is used to query common login locations.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/login-common-location`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --area_code
    optional    integer    query    Codes of countries and cities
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
hcloud HSS ListLoginCommonLocation --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of configured common login locations
  data_list.[N].area_code
    integer    Codes of countries and cities
  data_list.[N].total_num
    integer    Number of servers in a common login location.
  data_list.[N].host_id_list.[N]
    array<string>    Server list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "area_code": 43,
      "host_id_list": [
        "29b***64-edfc-4f45-9fe4-0eedd***40c9",
        "ee***817-f486-4c4f-a395-b837***c7ef4"
      ],
      "total_num": 2
    }
  ],
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
