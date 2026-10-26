# ListFreeResourceUsages

Customers can query the resource package usage on the self-built platform by resource.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/payments/free-resources/usages/details/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language:zh_CN: Chinese.en_US: English.Default value: zh_CN
  --free_resource_ids.[N]
    required    array<string>    body    List of resource item IDs. Each ID contains a maximum of 64 bytes. Resource ID. A resource package contains multiple resources, and a resource has a usage type. The resource ID is obtained from the response of the API in Querying Resource Packages.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListFreeResourceUsages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListFreeResourceUsages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "free_resource_ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListFreeResourceUsages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  free_resources.[N].free_resource_id
    string    Resource ID. A resource package contains multiple resources, and a resource has a usage type.
  free_resources.[N].free_resource_type_name
    string    Resource type name.
  free_resources.[N].quota_reuse_cycle
    integer    Reset period. This parameter is valid only when quota_reuse_mode is set to 1 (Resettable). 1: Hour 2: Day 3: Week 4: Month 5: Year
  free_resources.[N].quota_reuse_cycle_type
    integer    Reset period type. This field is valid only when quota_reuse_mode is set to 1 (Resettable).1: Reset by calendar period.Indicates that the resource package is reset by calendar month or calendar year. For example, if you set quota_reuse_cycle to 4 (month) and quota_reuse_cycle_type to 1, the resource package is reset on the first day of each month.2: Reset by order period.Indicates that the resource package is reset by order period. For example, if you set quota_reuse_cycle to 4 (month), quota_reuse_cycle_type to 2, and you purchase this resource package on the 15th day of the month, then the resource package will be reset on the 15th day of each month.
  free_resources.[N].usage_type_name
    string    Usage type name.
  free_resources.[N].start_time
    string    Start time. The value is in UTC format.If quota_reuse_mode is set to 1, the value is the start time of the reset period for the current time.If quota_reuse_mode is set to 2, the value is the time when the purchased instance takes effect.
  free_resources.[N].end_time
    string    End time. The value is in UTC format.If quota_reuse_mode is set to 1, the value is the end time of the reset period for the current time.If quota_reuse_mode is set to 2, the value is the time when the purchased instance becomes invalid.
  free_resources.[N].amount
    number    Remaining resource quota of a package whose quota_reuse_mode is Resettable, that is, the remaining resource quota in the current reset period.
  free_resources.[N].original_amount
    number    Original resource quota of a package whose quota_reuse_mode is Resettable, that is, the total resource quota in each reset period.
  free_resources.[N].measure_id
    integer    Measurement unit of the quota of a free resource package. Call the API in [Querying Measurement Units](https://support.huaweicloud.com/intl/en-us/api-bpconsole/qct_00006.html) to obtain the value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "free_resources": [
    {
      "amount": 100,
      "end_time": "2021-05-31T15:59:59Z",
      "free_resource_id": "d4463497-991b-439d-9ab6-23f9ed197fe9",
      "free_resource_type_name": "test1",
      "measure_id": 37,
      "original_amount": 100,
      "quota_reuse_cycle": 4,
      "quota_reuse_cycle_type": 1,
      "start_time": "2021-04-30T03:30:56Z",
      "usage_type_name": "Duration"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
