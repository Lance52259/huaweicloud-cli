# ListAvailableFlavors

This API is used to query specifications that a DB instance can be changed to.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/available-flavors`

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
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    The value cannot be a negative number.
    **Range**:
    [1, 100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. For example, if this parameter is set to 1 and limit is set to 10, only the 2nd to 11th records are displayed.
    **Constraints**:
    The value cannot be negative.
    **Range**:
    N/A
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListAvailableFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListAvailableFlavors --skeleton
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
hcloud GaussDBforopenGauss ListAvailableFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].spec_code
    string    **Definition**:
    Resource specification code. For details, see [DB Instance Specifications](#EN-US_TOPIC_0000001977386662).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  flavors.[N].vcpus
    string    **Definition**:
    Number of vCPUs.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  flavors.[N].ram
    string    **Definition**:
    Memory size in GB.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  flavors.[N].az_status.{*}
    string    **Definition**:
    key indicates the AZ ID, and value indicates the specification status in the AZ.    normal: on sale.  unsupported: not supported.  sellout: sold out.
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
  "flavors": [
    {
      "az_status": [
        {
          "az2xahz": "normal"
        }
      ],
      "ram": "64",
      "spec_code": "gaussdb.opengauss.ee.m6.2xlarge.x868.ha",
      "vcpus": "8"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
