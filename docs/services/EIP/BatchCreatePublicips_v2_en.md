# BatchCreatePublicips

Creating EIPs in Batches

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2/{{project_id}}/batchpublicips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP BatchCreatePublicips/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP BatchCreatePublicips/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth": {
      "charge_mode": "bandwidth",
      "id": "string",
      "name": "string",
      "share_type": "PER",
      "size": 5
    },
    "enterprise_project_id": "string",
    "publicip": {
      "enterprise_project_id": "string",
      "id": "string",
      "ip_version": "string",
      "profile": {
        "order_id": "string",
        "product_id": "string",
        "region_id": "string",
        "user_id": "string"
      },
      "tags": [
        {}
      ],
      "type": "5_bgp"
    },
    "publicip_number": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP BatchCreatePublicips/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
