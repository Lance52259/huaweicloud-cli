# ListFreeResourcesUsageRecords

Customers can query the resource usage details on their self-built platform.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/bills/customer-bills/free-resources-usage-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --deduct_time_begin
    required    string    query    Start time of resources deduction, which is in YYYY-MM-DD format (GMT+08:00).
  --deduct_time_end
    required    string    query    End time of resource deduction, which is in YYYY-MM-DD format (GMT+08:00). NOTE: The gap between the start time and end time must be less than or equal to 90 days.
  --free_resource_id
    optional    string    query    Resource ID. A resource package contains multiple resources, and a resource has a usage type. The resource ID is obtained from the response of the API in 11.3.5.1-Querying Resource Packages.If this parameter is not included in the request parameters or is left empty, it cannot be used as a filter criterion.
  --limit
    optional    integer    query    Maximum number of records in each query. The default value is 10.
  --offset
    optional    integer    query    Offset, starting from 0. The default value is 0. NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned.For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --product_id
    optional    string    query    Product ID, that is, resource package ID.If this parameter is not included in the request parameters or is left empty, it cannot be used as a filter criterion.
  --resource_type_code
    optional    string    query    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in 7.1.1.5-Querying Resource Types.If this parameter is not included in the request parameters or is left empty, it cannot be used as a filter criterion.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListFreeResourcesUsageRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListFreeResourcesUsageRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "deduct_time_begin": "value",
    "deduct_time_end": "value",
    "free_resource_id": "value",
    "limit": 1,
    "offset": 1,
    "product_id": "value",
    "resource_type_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListFreeResourcesUsageRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  free_resource_records.[N].deduct_time
    string    Time when a resource is deducted.UTC time. The format is yyyy-MM-dd"T"HH:mm:ss"Z", for example, 2021-10-13T10:01:49Z.
  free_resource_records.[N].free_resource_id
    string    Resource ID. A resource package contains multiple resources, and a resource has a usage type.
  free_resource_records.[N].resource_id
    string    Resource ID.
  free_resource_records.[N].resource_type_code
    string    Resource type code. For example, the resource type code of VM is hws.resource.type.vm.
  free_resource_records.[N].resource_type_name
    string    Resource type. For example, the resource type of ECS is Cloud Host.
  free_resource_records.[N].resource_tag
    string    Resource tag.
  free_resource_records.[N].product_id
    string    Product ID, that is, resource package ID.
  free_resource_records.[N].product_name
    string    Product name, that is, resource package name.
  free_resource_records.[N].usage_type_code
    string    Usage type
  free_resource_records.[N].available_amount
    string    Available resources before deduction
  free_resource_records.[N].remaining_amount
    string    Available resources after deduction.
  free_resource_records.[N].used_amount
    string    Deducted resource amount.
  free_resource_records.[N].measure_id
    integer    Measurement unit of the quota of a free resource package. Call the API in 7.1.1.10-Querying Measurement Units to obtain the value.
  free_resource_records.[N].effective_time
    string    Start time of using a resource (UTC time).
  free_resource_records.[N].expire_time
    string    End time of resource usage (UTC time).
  total_count
    integer    Total number of records that meet the conditions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "free_resource_records": [
    {
      "available_amount": "10190",
      "deduct_time": "2021-10-19T08:04:25Z",
      "effective_time": "2021-10-13T10:01:49Z",
      "expire_time": "2021-10-13T11:00:00Z",
      "free_resource_id": "43248428-8409-47cd-b115-6a5872e2200b",
      "measure_id": 10,
      "product_id": "90301-247012-0--0",
      "product_name": "OBS storeage package 10 TB Monthly subscription Beijing7",
      "remaining_amount": "10140",
      "resource_id": "resourceInstanceId_north1_obs_10120001112",
      "resource_tag": "--",
      "resource_type_code": "",
      "usage_type_code": "",
      "used_amount": "50"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
