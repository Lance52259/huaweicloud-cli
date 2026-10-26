# ListFlavorsDetails

This API is used to query instance specifications.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.2/{{project_id}}/flavors`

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
  --ha_mode
    optional    string    query    **Definition**:
    Instance type. You can query the specifications supported by a specified instance type.
    **Constraints**:
    N/A
    **Range**:
    Primary/standby: centralization_standard  Distributed (independent deployment): enterprise  Distributed (combined deployment): combined
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    The value cannot be negative.
    **Range**:
    [1,100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 1 and limit is set to 10, only the 2nd to 11th records are displayed.
    **Constraints**:
    The value must be a non-negative integer.
    **Range**:
    [0, 2147483647]
    **Default Value**:
    0: The query starts from the first data record.
  --spec_code
    optional    string    query    **Definition**:
    Specification code. To obtain the value, see [DB Instance Specifications](#EN-US_TOPIC_0000001977386662).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --version
    optional    string    query    **Definition**:
    DB version number. You can query the specifications supported by a specified DB version, for example, V2.0-1.4. For details about the DB engine versions, see [DB Engine Versions](https://support.huaweicloud.com/intl/en-us/productdesc-gaussdb/gaussdb_01_012.html#ZH-CN_TOPIC_0000002571956456__section242721214333).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListFlavorsDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListFlavorsDetails --skeleton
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
hcloud GaussDBforopenGauss ListFlavorsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
  flavors.[N].spec_code
    string    **Definition**:
    Resource specification code. For details, see [DB Instance Specifications](#EN-US_TOPIC_0000001977386662).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  flavors.[N].az_status.{*}
    string    **key** indicates the AZ ID. **value** indicates the specification status in the AZ and its value can be any of the following:
    **normal**: on sale.
    **unsupported**: not supported.
    **sellout**: sold out.
  flavors.[N].availability_zone.[N]
    array<string>    **Definition**:
    AZ ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  flavors.[N].version
    string    **Definition**:
    Service engine version, for example, 8.210.0.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  flavors.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  flavors.[N].group_type
    string    **Definition**:
    Performance specifications.
    **Constraints**:
    N/A
    **Range**:
    normal: dedicated (1:8)  normal2: dedicated (1:4)  armFlavors: Kunpeng dedicated (1:8)  general: general-purpose (1:4)  armFlavors2: Kunpeng dedicated (1:4)  exclusive: dedicated (1:4). It is only suitable for centralized instances of the basic edition.  armExclusive: Kunpeng dedicated (1:4). It is only suitable for centralized instances of the basic edition.  economical: favored (1:4)  economical2: favored (1:8)
    **Default Value**:
    N/A
  total
    integer    **Definition**:
    Total number of DB engine versions.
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
      "availability_zone": [
        "az1",
        "az2"
      ],
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "group_type": "normal",
      "name": "GaussDB",
      "ram": 2,
      "spec_code": "gaussdb.opengauss.ee.dn.m6.4xlarge.8.in",
      "vcpus": "1",
      "version": "V2.0-1.0"
    }
  ],
  "total": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
