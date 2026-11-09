# SetWtpProtectionStatusInfo

This API is used to turn on or off web tamper protection.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/webtamper/static/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS SetWtpProtectionStatusInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SetWtpProtectionStatusInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": "packet_cycle",
    "host_id_list": [
      {}
    ],
    "resource_id": "a8b8c960-0057-4c32-9ece-567a3641ff25",
    "status": false
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS SetWtpProtectionStatusInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
