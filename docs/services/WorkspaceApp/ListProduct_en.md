# ListProduct

Queries Application Streaming packages by filtering based on conditions.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/product`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --architecture
    optional    string    query    Architecture type. Currently, x86 is supported.
    - **x86**
    - **arm**
  --availability_zone
    optional    string    query    AZ. If this parameter is not left empty, data is filtered by AZ and returned.
    - [For details about AZs, see ListAvailabilityZone: "GET  /v1/{project_id}/availability-zone".](tag:HW) [For details about AZs, see ListAvailabilityZone: "GET  /v1/{project_id}/availability-zone/summary".](tag:HCS)
  --charge_mode
    optional    string    query    Package ID.
    - **1**: yearly/monthly
    - **0**: pay-per-use
  --flavor_id
    optional    string    query    If this parameter is not left empty, data is filtered by specification ID and returned.
  --os_type
    optional    string    query    OS of a product package. Currently, Windows is supported.
    - **Linux**
    - **Windows**
    - **Other**.
  --package_type
    optional    string    query    Package type:
    - **general**: general package
    - **dedicated**: dedicated host package
  --product_id
    optional    string    query    If this parameter is not left empty, data is filtered by product ID and returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListProduct --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListProduct --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "architecture": "value",
    "availability_zone": "value",
    "charge_mode": "value",
    "flavor_id": "value",
    "os_type": "value",
    "package_type": "value",
    "product_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  availability_zone
    string    AZ. Creates a service in a specified AZ. If this parameter is not specified, a random AZ will be used.
  os_type
    string    OS type. Only Windows is supported.
    - **Linux**
    - **Windows**
    - **Other**
  products.[N].product_id
    string    Product ID.
  products.[N].flavor_id
    string    Specification ID.
  products.[N].type
    string    Product type.
    - **BASE**: basic product package. The package image does not contain other commercial software products except the OS. Only this type of package can be used for private images.
    - **ADVANCED**: advanced product package. The package image contains some commercial software products.
  products.[N].architecture
    string    Product architecture. Currently, only x86 is supported.
    - x86
    - arm
  products.[N].cpu
    string    CPU.
  products.[N].cpu_desc
    string    CPU description.
  products.[N].memory
    string    Memory size, in MB.
  products.[N].is_gpu
    boolean    Whether the specifications are of the GPU type.
  products.[N].system_disk_type
    string    System disk type.
  products.[N].system_disk_size
    string    System disk size.
  products.[N].gpu_desc
    string    GPU description.
  products.[N].descriptions
    string    Product description.
  products.[N].charge_mode
    string    Package ID.
    - **1**: yearly/monthly.
    - **0**: pay-per-use.
  products.[N].contain_data_disk
    boolean    Whether data disks are included in the package billing.
  products.[N].resource_type
    string    Resource type.
  products.[N].cloud_service_type
    string    Cloud service type.
  products.[N].volume_product_type
    string    Disk type.
    - workspace
  products.[N].sessions
    integer    Maximum number of sessions supported by a package by default.
  products.[N].status
    string    Status of a product package in sales mode. The value is obtained from **cond:operation:status** of ECS.
    If this parameter is not set, its default value is **normal**.
    * **normal**: in normal commercial use.
    * **abandon**: offline (not displayed).
    * **sellout**: sold out.
    * **obt**: under OBT.
    * **obt_sellout**: under OBT but sold out.
    * **promotion**: recommended (equivalent to **normal**, also for commercial use).
  products.[N].cond_operation_az
    string    Status of the product package in an AZ. This parameter is used together with **status**.
    > - This parameter takes effect AZ-wide. If an AZ is not configured in this parameter, the value of the parameter **status** is used by default. Otherwise, this parameter is used.
    > - Format: **az(*xx*)**. The value in parentheses is the flavor status of the AZ. If the parentheses are left blank, the configuration is invalid.
    > - For example, a package is in commercial use in AZ 0 and AZ 3, sold out in AZ 1, in OBT in AZ 2, and out of service in other AZs. Then, configure parameters as follows:
    >   - **status**: **abandon**
    >   - **cond_operation_az**: **az0(normal), az1(sellout), az2(obt), az3(normal)**
    > -  Note: This parameter is mandatory if the flavor status in an AZ is different from the configured status.
  products.[N].sub_product_list.[N]
    array<string>    Subproduct of a dedicated host.
  products.[N].domain_ids.[N]
    array<string>    Dedicated **domainId** of the product.
  products.[N].package_type
    string    Package type.
    - **general**: general package.
    - **dedicated**: dedicated host package.
  products.[N].series_type
    string    Series type.
    - d7
    - c7
  products.[N].expire_time
    string    Expiration time of the product package. The product will be gradually brought offline after the expiration time.
  products.[N].support_gpu_type
    string    GPU types supported by the product package.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "products": [
    {
      "architecture": "x86",
      "charge_mode": "0",
      "cloud_service_type": "hws.service.type.vdi",
      "cond_operation_az": "cn-north-7c(abandon),cn-north-7b(abandon),cn-north-7a(sellout)",
      "cpu": "4",
      "descriptions": "s2.xlarge.2 Application Streaming General-Purpose | 4 vCPUs | 8 GB memory",
      "domain_ids": [],
      "flavor_id": "s2.xlarge.2",
      "is_gpu": false,
      "memory": "8192",
      "package_type": "general",
      "product_id": "workspace.appstream.general.2xlarge.2",
      "resource_type": "hws.resource.type.workspace.appstream",
      "sessions": 10,
      "status": "abandon",
      "type": "BASE",
      "volume_product_type": "workspace"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
