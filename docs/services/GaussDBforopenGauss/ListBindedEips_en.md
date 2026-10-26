# ListBindedEips

This API is used to query EIPs bound to a DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/public-ips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1–50
    **Default Value**:
    50
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListBindedEips --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListBindedEips --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListBindedEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  public_ips.[N].public_ip_id
    string    **Definition**:
    EIP ID.  Obtain the value of the response parameter id by referring to [Querying EIPs](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0003.html).
    **Constraints**:
    N/A
    **Range**:
    The value is in UUID format.
    **Default Value**:
    N/A
  public_ips.[N].public_ip_type
    string    **Definition**:
    EIP type.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  public_ips.[N].port_id
    string    **Definition**:
    Port ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  public_ips.[N].public_ip_address
    string    **Definition**:
    EIP address.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  public_ips.[N].private_ip_address
    string    **Definition**:
    Private IP address.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  public_ips.[N].bandwidth_id
    string    **Definition**:
    Bandwidth ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  public_ips.[N].bandwidth_name
    string    **Definition**:
    Bandwidth name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  public_ips.[N].bandwidth_share_type
    string    **Definition**:
    Bandwidth sharing type.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  public_ips.[N].bandwidth_size
    integer    **Definition**:
    Bandwidth size.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  public_ips.[N].applied_at
    string    **Definition**:
    Time when the EIP is bound or unbound. The format is yyyy-mm-ddThh:mm:ssZ.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "public_ips": [
    {
      "applied_at": "2022-08-09T03:06:52+0800",
      "bandwidth_id": "7ae23d75-3150-4957-94ae-9352b15f140e",
      "bandwidth_name": "Bandwidth_2021-12-08-16-39-27",
      "bandwidth_share_type": "PER",
      "bandwidth_size": 5,
      "port_id": "a8d606bf-7e20-463d-afed-b7fc2909aa7d",
      "private_ip_address": "192.168.0.133",
      "public_ip_address": "100.95.156.144",
      "public_ip_id": "78458261-5175-4254-8242-5959115d379a",
      "public_ip_type": "5_g-vm"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
