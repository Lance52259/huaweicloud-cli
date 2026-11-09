# ListPayPerUseCustomerResources

A customer/partner can query one or all yearly/monthly resources on the customer/partner sales.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/orders/suscriptions/resources/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --customer_id
    optional    string    body    Customer account ID. This parameter is mandatory when a partner queries the yearly/monthly resources of a customer.
  --expire_time_begin
    optional    string    body    Used to query the list of expired resources in a specified period. The value is in UTC format.
  --expire_time_end
    optional    string    body    Used to query the list of expired resources in a specified period. The value is in UTC format.
  --limit
    optional    integer    body    Number of records queried each time. The default value is 10.
  --offset
    optional    integer    body    Offset, starting from 0. The default value is 0.  NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned. For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --only_main_resource
    optional    integer    body    Whether to query only the primary resources. This parameter is invalid when resource_ids are IDs of attached resources. In this case, the system queries the attached resources. 0: Queries both the primary resources and attached resources.1: Queries only the primary resources. The default value is 0.  NOTE: A primary resource takes the primary position in the associated resources. For ECS, ECS is the primary resource, and EVS is the attached resource.For VPC, if the shared bandwidth is used, the bandwidth is the primary resource, and EIPs are the attached resource. If the exclusive bandwidth is used, EIPs are the primary resources, and the bandwidth is the attached resource.
  --order_id
    optional    string    body    Order ID. This parameter can be used for querying the resources in a specified order.  NOTE: When special characters are used for query, perform the URL code conversion. For example, % should be converted to %25.
  --resource_ids.[N]
    optional    array<string>    body    Resource IDs. Queries resources with the specified resource IDs. When only_main_resource is 0, the system queries the specified resources and their auxiliary resources. A maximum of 50 IDs can be queried at the same time. Use commas (,) to separate multiple IDs.  NOTE: A resource ID is allocated by a cloud service after the resource is provisioned, such as server_id in ECS.
  --service_type_code
    optional    string    body    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. You can call the Querying Cloud Service Types API to query the type of a cloud service.
  --status_list.[N]
    optional    array<integer>    body    Resource status. Queries resources in a specified status. If there are multiple statuses, separate them using commas (,). 2: Provisioned3: Closed4: Frozen5: Expired
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListPayPerUseCustomerResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListPayPerUseCustomerResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "customer_id": "0930b12c4******1f5720",
    "expire_time_begin": "2020-01-25T15:59:59Z",
    "expire_time_end": "2020-01-25T15:59:59Z",
    "limit": "10",
    "offset": "0",
    "only_main_resource": "1",
    "order_id": "CS1905251035OA1AF",
    "resource_ids": [
      {}
    ],
    "service_type_code": "hws.service.type.obs",
    "status_list": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListPayPerUseCustomerResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    Internal ID of the resource to be provisioned. The ID generated after the resource is provisioned is resource_id.
  data.[N].resource_id
    string    Resource ID.
  data.[N].resource_name
    string    Resource instance name.
  data.[N].region_code
    string    Cloud service region code, for example, ap-southeast-1. Obtain the value from the Region column in Regions and Endpoints.
  data.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  data.[N].resource_type_code
    string    Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types.
  data.[N].resource_type_name
    string    Resource type. For example, the resource type of ECS is Cloud Host.
  data.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  data.[N].resource_spec_code
    string    Specification of a cloud service resource. For example, a VM resource specification is s2.small.1.linux (.win or .linux should be added at the end of the specification).
  data.[N].project_id
    string    Resource project ID.
  data.[N].product_id
    string    Product ID.
  data.[N].parent_resource_id
    string    Parent resource ID
  data.[N].is_main_resource
    integer    Primary resource or not. 0: Attached resource1: Primary resource
  data.[N].status
    integer    Resource status. 2: Provisioned3: Closed (not visible to customers)4: Frozen5: Expired
  data.[N].effective_time
    string    Effective time of a resource. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z
  data.[N].expire_time
    string    Expiration time of a resource. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z
  data.[N].expire_policy
    integer    Billing policy after a resource expires. 0: Entering the grace period upon expiration1: Yearly/monthly to pay-per-use2: Automatically deleted upon expiration (directly deleted from resources that take effect)3: Automatically renewed upon expiration4: Automatically frozen upon expiration5: Automatically deleted upon expiration (deleted from resources in the retention period)  NOTE: Only 3 indicates that the resource is automatically renewed. In other cases, the expiration policy for non-automatic renewal is used.
  data.[N].product_spec_desc
    string    Product specification description.
  data.[N].spec_size
    number    Product size
  data.[N].spec_size_measure_id
    integer    Product size unit
  data.[N].update_time
    string    Time when the resource was updated.
  data.[N].enterprise_project.id
    string    Enterprise project ID.
  data.[N].enterprise_project.name
    string    Enterprise project name.
  total_count
    integer    Total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "effective_time": "2020-05-03T09:11:10Z",
      "enterprise_project": {
        "id": "0",
        "name": "default"
      },
      "expire_policy": 0,
      "expire_time": "2020-06-03T09:11:10Z",
      "id": "01154-54600027-0",
      "is_main_resource": 1,
      "parent_resource_id": "9ad02e1ad3394d1bb3da48890fbc4c06",
      "product_id": "2fd338aca5ae4a01aac81deaa900e441",
      "product_spec_desc": "EVS_SATA_LXH01|100.0 GB",
      "project_id": "1dd89a5fe99e4cca80edca61e737477a",
      "region_code": "cn-south-1",
      "resource_id": "0A063A11905F42BC8548E65D0089A905",
      "resource_name": "0A063A11905F42BC8548E65D0089A905name",
      "resource_spec_code": "SSD",
      "resource_type_code": "hws.resource.type.volume",
      "service_type_code": "hws.service.type.ebs",
      "spec_size": 100,
      "spec_size_measure_id": 17,
      "status": 2,
      "update_time": "2020-06-03T09:11:10Z"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
