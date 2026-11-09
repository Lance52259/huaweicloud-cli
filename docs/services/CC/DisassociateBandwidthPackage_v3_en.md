# DisassociateBandwidthPackage

This API is used to unbind a bandwidth package from a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/bandwidth-packages/{{id}}/disassociate`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
  --bandwidth_package.resource_id
    required    string    body    ID of the resource that the bandwidth package is bound to.
  --bandwidth_package.resource_type
    required    string    body    Type of the resource that the bandwidth package is bound to.
    
    **cloud_connection**: The bandwidth package is bound to a cloud connection.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC DisassociateBandwidthPackage/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC DisassociateBandwidthPackage/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_package": {
      "resource_id": "ff80808277f78bde0177f7da7ff40018",
      "resource_type": "cloud_connection"
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa",
    "id": "ec3d671a-8427-4472-b57a-865079af7159"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC DisassociateBandwidthPackage/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Request ID.
  bandwidth_package.id
    string    Instance ID.
  bandwidth_package.name
    string    Instance name.
  bandwidth_package.description
    string    Resource description. Angle brackets (<>) are not allowed.
  bandwidth_package.domain_id
    string    ID of the account that the instance belongs to.
  bandwidth_package.enterprise_project_id
    string    ID of the enterprise project that the resource belongs to.
  bandwidth_package.project_id
    string    Project ID.
  bandwidth_package.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  bandwidth_package.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  bandwidth_package.resource_id
    string    ID of the resource that the bandwidth package is bound to.
  bandwidth_package.resource_type
    string    Type of the resource that the bandwidth package is bound to.
    
    **cloud_connection**: The bandwidth package is bound to a cloud connection.
  bandwidth_package.local_area_id
    string    Local geographic region. Cloud Connect is available in the following geographic regions:
    - **Chinese-Mainland**: Chinese mainland
    - **Asia-Pacific**: Asia Pacific
    - **Africa**: Africa
    - **Western-Latin-America**: Western Latin America
    - **Eastern-Latin-America**: Eastern Latin America
    - **Northern-Latin-America**: Northern Latin America
  bandwidth_package.remote_area_id
    string    Remote geographic region. Cloud Connect is available in the following geographic regions:
    - **Chinese-Mainland**: Chinese mainland
    - **Asia-Pacific**: Asia Pacific
    - **Africa**: Africa
    - **Western-Latin-America**: Western Latin America
    - **Eastern-Latin-America**: Eastern Latin America
    - **Northern-Latin-America**: Northern Latin America
  bandwidth_package.spec_code
    string    Specification code of the bandwidth package.
  bandwidth_package.billing_mode
    integer    Billing mode of the bandwidth package on the Chinese mainland website or the International website.
    - **1**: yearly/monthly on the Chinese mainland website
    - **2**: yearly/monthly on the International website
    - **3**: pay-per-use on the Chinese mainland website
    - **4**: pay-per-use on the International website
    - **5**: 95th percentile bandwidth billing on the Chinese mainland website
    - **6**: 95th percentile bandwidth billing on the International website
    - **7**: daily 95th percentile bandwidth billing on the Chinese mainland website
    - **8**: daily 95th percentile bandwidth billing on the International website
  bandwidth_package.tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  bandwidth_package.tags.[N].value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  bandwidth_package.status
    string    Status of the bandwidth package.
    
    **ACTIVE**: The bandwidth package is available.
  bandwidth_package.admin_state_up
    boolean    Administrative status of the bandwidth package.
  bandwidth_package.order_id
    string    Order ID of the bandwidth package.
  bandwidth_package.product_id
    string    Product ID of the bandwidth package.
  bandwidth_package.charge_mode
    string    Bandwidth billing option. The bandwidth is billed by capacity.
  bandwidth_package.bandwidth
    integer    Capacity specified for the bandwidth package.
  bandwidth_package.interflow_mode
    string    Bandwidth package applicability.
    
    - **Area**: geographic regions
    - **Region**: cloud regions
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "bandwidth_package": {
    "admin_state_up": true,
    "bandwidth": 5,
    "billing_mode": "5",
    "charge_mode": "bandwidth",
    "created_at": "2023-09-20T08:37:15Z",
    "description": "",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXXXX",
    "interflow_mode": "Area",
    "local_area_id": "Chinese-Mainland",
    "name": "test_bwp_name",
    "order_id": "",
    "product_id": "",
    "project_id": "XXX",
    "remote_area_id": "Chinese-Mainland",
    "resource_id": "",
    "resource_type": "",
    "spec_code": "bandwidth.cmtocm",
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T08:37:15Z"
  },
  "request_id": "39421c95a1d4308d964180f5d51d2f3c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
