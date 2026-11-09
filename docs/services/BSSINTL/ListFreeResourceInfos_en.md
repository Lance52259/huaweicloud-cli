# ListFreeResourceInfos

This API is used to query resource packages.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v3/payments/free-resources/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language:zh_CN: Chinese.en_US: English.Default value: zh_CN
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --limit
    optional    integer    body    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    body    Offset, starting from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --order_id
    optional    string    body    Order ID.
  --product_id
    optional    string    body    Resource package ID.
  --product_name
    optional    string    body    Resource package name.
  --region_code
    optional    string    body    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  --service_type_code_list.[N]
    optional    array<string>    body    List of cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. You can call the Querying Cloud Service Types API to query the type of a cloud service.
  --status
    optional    integer    body    Status: 0: Not effective1: In effect2: Used up3: Expired4: Unsubscribed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListFreeResourceInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListFreeResourceInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enterprise_project_id": 0,
    "limit": 10,
    "offset": 0,
    "order_id": "TCB0701025VC5DIOIA7U7A9DLO0A1",
    "product_id": "00301-46032-0--0_merge",
    "product_name": "",
    "region_code": "ap-southeast-1",
    "service_type_code_list": [
      {}
    ],
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListFreeResourceInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  free_resource_packages.[N].order_instance_id
    string    Identifier of a subscribed resource package.
  free_resource_packages.[N].order_id
    string    Order ID. If the value of source_type is 1, this parameter is left empty.
  free_resource_packages.[N].product_id
    string    Resource package ID.
  free_resource_packages.[N].product_name
    string    Resource package name.
  free_resource_packages.[N].enterprise_project_id
    string    Enterprise project ID.
  free_resource_packages.[N].enterprise_project_scope
    integer    Enterprise projects for which resource packages are used: 0: All enterprise projects1: Specific enterprise projects
  free_resource_packages.[N].effective_time
    string    Time when a resource package is purchased. The value is in UTC format.
  free_resource_packages.[N].expire_time
    string    Expiration time of a resource package. The value is in UTC format.
  free_resource_packages.[N].status
    integer    Status: 0: Not effective1: In effect2: Used up3: Expired4: Unsubscribed
  free_resource_packages.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  free_resource_packages.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  free_resource_packages.[N].region_code
    string    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  free_resource_packages.[N].source_type
    integer    Source of a resource package. The options are as follows: 0: Order1: Gifted by DevCloud
  free_resource_packages.[N].bundle_type
    string    Bundle binding type. The options are as follows: ATOMIC_PKG: Atomic packageBUNDLE_PKG: Combined package
  free_resource_packages.[N].quota_reuse_mode
    integer    Use model. The options are as follows: 1: ResettableIndicates that the purchased pay-per-use resource package can be reset at a specified period. For example, if you purchase a 1-year 40 GB pay-per-use resource package with quota_reuse_mode set to 1 and quota_reuse_cycle to 4, then the resource package will be reset each month (you will get 40 GB resource each month) within the year. 2: Not resettableIndicates that the purchased resource package will not be reset. For example, if you purchase a 1-year 40 GB pay-per-use resource package with quota_reuse_mode set to 2, the resource package will not be reset, and you will get 40 GB resource within the year.
  free_resource_packages.[N].free_resources.[N].free_resource_id
    string    Resource ID. A resource package contains multiple resources, and each resource has a usage type.
  free_resource_packages.[N].free_resources.[N].usage_type_name
    string    Usage type name.
  free_resource_packages.[N].free_resources.[N].amount
    string    Remaining resource quota of a package whose quota_reuse_mode is Resettable, that is, the remaining resource quota in the current reset period.
  free_resource_packages.[N].free_resources.[N].original_amount
    string    Original resource quota of a package whose quota_reuse_mode is Resettable, that is, the total resource quota in each reset period.
  free_resource_packages.[N].free_resources.[N].measure_id
    integer    Measurement unit of the quota of a free resource package. You call the API in Querying Measurement Units to obtain the value.
  total_count
    integer    Total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "free_resource_packages": [
    {
      "bundle_type": "ATOMIC_PKG",
      "effective_time": "2021-04-30T03:30:56Z",
      "enterprise_project_id": null,
      "enterprise_project_scope": 0,
      "expire_time": "2021-05-31T15:59:59Z",
      "free_resources": [
        {
          "amount": "100",
          "free_resource_id": "d4463497-991b-439d-9ab6-23f9ed197fe9",
          "measure_id": 34,
          "original_amount": "100",
          "usage_type_name": "Duration"
        }
      ],
      "order_id": "CS21043011259RWXXTA",
      "order_instance_id": "01154-228300268-0",
      "product_id": "90301-296014-0--0",
      "product_name": "HUAWEI CLOUD WeLink",
      "quota_reuse_mode": 2,
      "region_code": "cn-north-7",
      "service_type_code": "hws.service.type.cpts",
      "source_type": 0,
      "status": 1
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
