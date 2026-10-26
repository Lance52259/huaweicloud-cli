# ListProducts

Query the product packages supported by Huawei Cloud Workspace.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/products`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --architecture
    optional    string    query    Architecture type. Arm and x86 are supported.
  --availability_zone
    optional    string    query    AZ.
  --charge_mode
    optional    string    query    ID of a periodic package. **0** indicates the yearly/monthly billing mode, and **1** indicates the pay-per-use billing mode.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 0 to 100 and defaults to **100**.
  --offset
    optional    integer    query    Offset. The default value is **0**.
  --os_type
    optional    string    query    OS of a product package, for example, Windows or Linux.
  --package_type
    optional    string    query    Package series.
  --product_id
    optional    string    query    Product ID. If this parameter is specified, the information about the packages whose specifications can be changed will be returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListProducts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListProducts --skeleton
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
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "package_type": "value",
    "product_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  os_type
    string    OS types supported by a package. This parameter is available only when **os_type** is contained in the request.
  architecture
    string    Product architecture. This parameter is available only when **package_type** is set to **agile** in the request.
  availability_zone
    string    AZ. This parameter is available only when **availability_zone** is contained in the request.
  products.[N].product_id
    string    Product ID.
  products.[N].type
    string    Product type. Options:
    **BASE**: indicates the basic product package. The package image does not contain other commercial software products except the OS. Only this type of package can be used for private images.
  products.[N].architecture
    string    Product architecture. Currently, Arm and x86 are supported.
  products.[N].cpu
    string    CPU.
  products.[N].cpu_desc
    string    CPU description.
  products.[N].memory
    string    Memory.
  products.[N].is_gpu
    boolean    Whether the specifications are of the GPU type.
  products.[N].vram
    string    Size of the GPU memory, in GB.
  products.[N].system_disk_type
    string    System disk type.
  products.[N].system_disk_size
    string    System disk size, in GB.
  products.[N].data_disk_size
    string    Data disk size, in GB.
  products.[N].gpu_desc
    string    GPU description.
  products.[N].bill_switch
    string    Whether to enable the CDR function. The value can be **on** (CDR enabled) or **off** (CDR disabled). Only deserialization is supported. Serialization is not supported and is not displayed in the API.
  products.[N].descriptions
    string    Product description.
  products.[N].product_desc.{*}
    string    Product name <Language. Product description in each supported language>.
  products.[N].charge_mode
    string    Periodic package ID. **0** indicates yearly/monthly billing and **1** indicates pay-per-use billing.
  products.[N].contain_data_disk
    boolean    Whether data disks are included in the package billing. **off** indicates no.
  products.[N].resource_type
    string    Resource specifications.
  products.[N].cloud_service_type
    string    Cloud service code.
  products.[N].volume_product_type
    string    Disk type.
  products.[N].domain_ids.[N]
    array<string>    ID of the dedicated domain (**domainId**) supported by the product package.
  products.[N].status
    string    Product status. The options are **normal**, **sellout**, and **abandon**.
  products.[N].package_type
    string    Package type.
    - **ultimate**: ultimate edition
    - **enterprise**: enterprise edition
    - **general**: general office edition
    - **workstation**: cloud workstation edition
    - **dedicated**: dedicated edition
    - **solver**: solver edition
    - **agile**: agile office edition
  products.[N].name.{*}
    string    Product name <Language. Product description in each supported language>.
  products.[N].share_space_size
    integer    Number of collaboration participants. Maximum number of collaboration participants of the package.
  total_count
    integer    Number of objects.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "products": [
    {
      "architecture": "x86",
      "bill_switch": "on",
      "charge_mode": "0",
      "cloud_service_type": "hws.service.type.vdi",
      "contain_data_disk": false,
      "cpu": "2",
      "descriptions": "Ultimate | 2 vCPUs | 4 GB memory",
      "domain_ids": [],
      "is_gpu": false,
      "memory": "4096",
      "name": {
        "en_us": "Ultimate Desktop",
        "zh_cn": "Ultimate edition"
      },
      "package_type": "ultimate",
      "product_id": "workspace.x86.ultimate.large2",
      "resource_type": "hws.resource.type.workspace.desktop",
      "status": "normal",
      "system_disk_size": "140",
      "system_disk_type": "SAS",
      "type": "BASE",
      "volume_product_type": "workspace"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
