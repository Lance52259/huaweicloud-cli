# ListCustomerOnDemandResources

A partner can query the pay-per-use resources that have been provisioned for customers associated with the partner in reseller model.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/partners/sub-customers/on-demand-resources/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language:zh_CN: Chinese.en_US: English.Default value: zh_CN
  --customer_id
    required    string    body    Customer account ID. To obtain the customer ID, call the API in Querying Customers.
  --effective_time_begin
    optional    string    body    Start time of the validity period. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z. The range of HH is 0-23, and the range of mm and ss is 0-59.
  --effective_time_end
    optional    string    body    End time of the validity period. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z. The range of HH is 0-23, and the range of mm and ss is 0-59.
  --indirect_partner_id
    optional    string    body    Reseller ID. This parameter is mandatory only when a distributor queries pay-per-use resources of customers associated with its resellers. Otherwise, the pay-per-use resources of the distributor's own customers will be queried.
  --limit
    optional    integer    body    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    body    Offset, which starts from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --region_code
    optional    string    body    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  --resource_ids.[N]
    optional    array<string>    body    Queries resource IDs in batches. This parameter is used to query the resource of a specified resource ID. A maximum of 50 IDs can be configured at a time.
  --service_type_code
    optional    string    body    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  --status
    optional    integer    body    Resource status. 1: Normal (provisioned)2: Grace period3. Freezing4: Changing5: Canceling6: Canceled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListCustomerOnDemandResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListCustomerOnDemandResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "customer_id": "c9e731c4663646988ef4cdb3122837b6",
    "effective_time_begin": "2019-05-15T18:49:32Z",
    "effective_time_end": "2020-05-15T18:49:32Z",
    "indirect_partner_id": "051a8a834180d3fb0f25c006b1998800",
    "limit": "10",
    "offset": "0",
    "region_code": "ap-southeast-1",
    "resource_ids": [
      {}
    ],
    "service_type_code": "hws.service.type.ec2",
    "status": "1"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListCustomerOnDemandResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].customer_id
    string    Customer account ID.
  resources.[N].region_code
    string    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  resources.[N].availability_zone_code
    string    AZ code.
  resources.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  resources.[N].resource_type_code
    string    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types.
  resources.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  resources.[N].resource_type_name
    string    Resource type. For example, the resource type of ECS is Cloud Host.
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_name
    string    Resource instance name.
  resources.[N].effective_time
    string    Effective time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z. The range of HH is 0-23, and the range of mm and ss is 0-59. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z. The range of HH is 0-23, and the range of mm and ss is 0-59.
  resources.[N].expire_time
    string    Expiration time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z. The range of HH is 0-23, and the range of mm and ss is 0-59. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z. The range of HH is 0-23, and the range of mm and ss is 0-59.
  resources.[N].status
    integer    Resource status. 1: Normal (provisioned)2: Grace period3. Freezing4: Changing5: Canceling6: Canceled
  resources.[N].resource_spec_code
    string    Specification of a cloud service resource. For example, a VM resource specification is s2.small.1.linux (.win or .linux should be added at the end of the specification).
  resources.[N].resource_info
    string    Capacity of pay-per-use resources. The value is in "resourceInfo": "{\"specSize\":40.0}" format.
  resources.[N].product_spec_desc
    string    Product specification description. Example: ECS: General computing-plus  c6.2xlarge.4  8 vCPUs  32 GB  LinuxDisk: EVS_SATA_LXH01  40.0 GB
  total_count
    integer    Total number of query records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "availability_zone_code": "cn-east-2-a",
      "customer_id": "0846606cf580d45f0fd6c01e10c07540",
      "effective_time": "2020-04-02T08:56:26Z",
      "expire_time": "2020-05-02T08:56:26Z",
      "product_spec_desc": "High IO|40.0GB",
      "region_code": "cn-east-2",
      "resource_id": "batch-volume-16380-00024604",
      "resource_info": "{\"specSize\":2235.0}",
      "resource_name": "batch-volume",
      "resource_spec_code": "SATA",
      "resource_type_code": "hws.resource.type.volume",
      "service_type_code": "hws.service.type.ebs",
      "status": 1
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
