# ShowProductdataOfferingInfos

This API is used to query product and offering information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/product/productdata/offering-infos`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --site_code
    optional    string    query    Site information.
      - HWC_CN: Chinese mainland
      - HWC_HK: international
      - HWC_EU: Europe
```

## Examples

```bash
hcloud HSS ShowProductdataOfferingInfos --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].charging_mode
    string    Billing modes
      - packet_cycle: yearly/monthly
      - on_demand: pay-per-use
  [N].is_auto_renew
    boolean    Whether to enable automatic renewal.
  [N].version_info.{*}.[N].period_vals
    string    Value string of the required duration. Multiple values are separated by commas (,). For example: 1,2,3,4,5,6,7,8,9
  [N].version_info.{*}.[N].period_unit
    string    Required duration unit
      - year:
      - month
      - day:
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "charging_mode": "packet_cycle",
    "is_auto_renew": false,
    "version_info": {
      "hss.version.enterprise": [
        {
          "period_unit": "month",
          "period_vals": "1,2,3,4,5,6,7,8,9"
        },
        {
          "period_unit": "year",
          "period_vals": "1,2,3,5"
        }
      ],
      "hss.version.premium": [
        {
          "period_unit": "month",
          "period_vals": "1,2,3,4,5,6,7,8,9"
        },
        {
          "period_unit": "year",
          "period_vals": "1,2,3,5"
        }
      ]
    }
  },
  {
    "charging_mode": "on_demand",
    "is_auto_renew": false,
    "version_info": {
      "hss.version.enterprise": [
        {
          "period_unit": "month",
          "period_vals": "1,2,3,4,5,6,7,8,9"
        },
        {
          "period_unit": "year",
          "period_vals": "1,2,3,5"
        }
      ]
    }
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
