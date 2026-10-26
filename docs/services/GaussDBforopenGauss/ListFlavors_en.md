# ListFlavors

This API is used to query database specifications.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --ha_mode
    optional    string    query    Instance type. Value:
    
    **centralization_standard**: centralized
    
    **enterprise**: distributed
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
  --spec_code
    optional    string    query    Specification Code
  --version
    optional    string    query    DB version number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ha_mode": "value",
    "limit": 1,
    "offset": 1,
    "spec_code": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].vcpus
    string    Number of vCPUs.
  flavors.[N].ram
    string    Memory size in GB.
  flavors.[N].spec_code
    string    Resource specification code. For example: **gaussdb.opengauss.ee.dn.m6.4xlarge.8.in**.
  flavors.[N].availability_zone.[N]
    array<string>    Available AZs.
  flavors.[N].az_status.{*}
    string    **key** indicates the AZ ID. **value** indicates the specification status in the AZ and its value can be any of the following:
    **normal**: on sale.
    **unsupported**: not supported.
    **sellout**: sold out.
  flavors.[N].version
    string    DB engine versions supported by the specifications.
  flavors.[N].name
    string    DB engine.
  flavors.[N].group_type
    string    Performance specifications. Value:
    **normal**: general-enhanced
    **normal2**: general-enhanced II
    **armFlavors**: Kunpeng general-enhanced
    **dedicicatenormal**: exclusive x86
    **armlocalssd**: standard Kunpeng
    **normallocalssd**: standard x86
    **general**: general-purpose
    **dedicated**: dedicated, which is only available for cloud SSDs.
    **rapid**: dedicated, which is only available for extreme SSDs.
  total
    integer    Total number of queried records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "availability_zone": [
        "az1",
        "az2"
      ],
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "group_type": "normal",
      "name": "GaussDB(for openGauss)",
      "ram": 2,
      "spec_code": "gaussdb.opengauss.ee.dn.m6.4xlarge.8.in",
      "vcpus": "1",
      "version": "1.0"
    }
  ],
  "total": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
