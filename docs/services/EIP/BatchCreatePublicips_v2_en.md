# BatchCreatePublicips

Creating EIPs in Batches

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2/{{project_id}}/batchpublicips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth.size
    required    integer    body    - Function Description: Bandwidth Size
    - Value Range: The default value ranges from 1 Mbit/s to 2000 Mbit/s. (The specific scope is subject to the configuration of each region. For details, see the corresponding page on the console.)
    - Constraint: If share_type is set to PER, this parameter is mandatory. If share_type is set to WHOLE and id has a value, this parameter is ignored.
      - Note: The minimum unit for adjusting the bandwidth varies according to the bandwidth range.
      - Less than or equal to 300 Mbit/s: The default minimum unit is 1 Mbit/s.
      - 300 Mbit/s to 1000 Mbit/s: The default minimum unit is 50 Mbit/s.
      - Greater than 1000 Mbit/s: The default minimum unit is 500 Mbit/s.
  --enterprise_project_id
    required    string    body    Enterprise project ID.
  --publicip.type
    required    string    body    Specifies the public IP address type.
  --publicip_number
    required    integer    body    Number of EIPs to be created in batches
  --bandwidth.charge_mode
    optional    string    body    - Function Description：Indicates whether to charge by traffic or bandwidth. The default value of IPv6 is bandwidth outside China and traffic in China. The value is traffic, which indicates traffic-based charging.
  --bandwidth.id
    optional    string    body    - Function Description: Specifies the bandwidth ID. When creating an EIP with the bandwidth of the WHO type, you can specify the shared bandwidth.
    - Value range: bandwidth ID of the WHO type
  --bandwidth.name
    optional    string    body    - Function Description: bandwidth name
    - Value range: 1 to 64 characters, including digits, letters, underscores (_), hyphens (-), and periods (.).
    - Constraint: If share_type is set to PER, this parameter is mandatory. If share_type is set to WHOLE and id is set, this parameter is ignored.
  --bandwidth.share_type
    optional    string    body    - Function Description: Specifies the bandwidth type.
    - Value range: PER, WHOLE. IPv6 does not support bandwidth of the WHOLE type.
  --publicip.enterprise_project_id
    optional    string    body    Enterprise project ID.
  --publicip.id
    optional    string    body    Creating an EIP with a Specified ID
  --publicip.ip_version
    optional    string    body    Specifies the public IP version, for example, IPv4 or IPv6. The default value is IPv4.
  --publicip.profile.order_id
    optional    string    body    Order ID
  --publicip.profile.product_id
    optional    string    body    Product ID
  --publicip.profile.region_id
    optional    string    body    Region ID
  --publicip.profile.user_id
    optional    string    body    Tenant ID
  --publicip.tags.[N]
    optional    array<string>    body    Public EIP Label
```

## Examples

1. Run `hcloud EIP BatchCreatePublicips/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP BatchCreatePublicips/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bandwidth": {
      "charge_mode": "value",
      "id": "value",
      "name": "value",
      "share_type": "value",
      "size": 1
    },
    "enterprise_project_id": "value",
    "publicip": {
      "enterprise_project_id": "value",
      "id": "value",
      "ip_version": "value",
      "profile": {
        "order_id": "value",
        "product_id": "value",
        "region_id": "value",
        "user_id": "value"
      },
      "tags": [
        {}
      ],
      "type": "value"
    },
    "publicip_number": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EIP BatchCreatePublicips/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    job_id: The NetAPI component needs to be invoked to access the job execution status. netAPI: /v1/{tenant_id}/jobs/{job_id}
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "ff8080828436722c0184cdb88e9200a5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
