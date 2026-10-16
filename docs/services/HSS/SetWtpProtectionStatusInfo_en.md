# SetWtpProtectionStatusInfo

This API is used to turn on or off web tamper protection.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/webtamper/static/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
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
  --host_id_list.[N]
    required    array<string>    body    **Definition**
    IDs of servers where protection needs to be enabled or disabled.
    **Constraints** 
    When enabling protection, you need to use the ListWtpProtectHost API to query the server WTP protection status list. The **host_id** in the response body of the ListWtpProtectHost API is the server ID that meets the query conditions.
    **Range**
    1 to 20,000 items
    **Default Value** 
    N/A
  --status
    required    boolean    body    **Definition**
    Protection status.
    **Constraints**
    N/A
    **Range**
    - **True**: Enable protection. **charging_mode** must be specified.
    - **False**: Disable protection. **charging_mode** does not need to be specified.
    
    **Default Value**
    False
  --charging_mode
    optional    string    body    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **packet_cycle**: Yearly/monthly. You can specify **resource_id**.
    - **on_demand**: Pay-per-use. You do not need to specify **resource_id**.
    
    **Default Value**
    on_demand
  --resource_id
    optional    string    body    **Definition**
    Resource ID, that is, the WTP quota ID. This parameter can be specified when **charging_mode** is set to **packet_cycle**. You can also leave this parameter blank, indicating that a quota is randomly selected.
    **Constraints** 
    N/A
    **Range**
    Length: 0 to 64 characters
    **Default Value** 
    N/A
```

## Examples

1. Run `hcloud HSS SetWtpProtectionStatusInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SetWtpProtectionStatusInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "charging_mode": "value",
    "host_id_list": [
      {}
    ],
    "resource_id": "value",
    "status": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS SetWtpProtectionStatusInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
