# ShowResourceQuotas

This API is used to query quota information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/billing/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charging_mode
    optional    string    query    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **packet_cycle**: yearly/monthly
    - **on_demand**: pay-per-use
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
  --version
    optional    string    query    **Definition**
    Enabled HSS edition.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **hss.version.null**: none
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ShowResourceQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].version
    string    **Definition**
    Enabled HSS edition.
    **Range**
    The options are as follows:
      - **hss.version.null**: none
      - **hss.version.basic**: basic edition
      - **hss.version.advanced**: professional edition
      - **hss.version.enterprise**: enterprise edition
      - **hss.version.premium**: premium edition
      - **hss.version.wtp**: WTP edition
      - **hss.version.container.enterprise**: container edition
  data_list.[N].total_num
    integer    **Definition**
    Total quotas.
    **Range**
    0-2000000
  data_list.[N].used_num
    integer    **Definition**
    Used quotas.
    **Range**
    0-2000000
  data_list.[N].available_num
    integer    **Definition**
    Total available quotas.
    **Range**
    0-2000000
  data_list.[N].available_resources_list.[N].resource_id
    string    **Definition**
    Resource ID.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].available_resources_list.[N].current_time
    string    **Definition**
    Current time.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].available_resources_list.[N].shared_quota
    string    **Definition**
    Whether quotas are shared.
    **Range**
      - **shared**
    - **unshared**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "available_num": 1,
      "available_resources_list": [
        {
          "current_time": "2022-09-17T17:00:24Z",
          "resource_id": "9ecb83a7-8b03-4e37-a26d-c3e90ca97eea",
          "shared_quota": "shared"
        }
      ],
      "total_num": 2,
      "used_num": 1,
      "version": "hss.version.basic"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
