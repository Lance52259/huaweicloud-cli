# BatchCheckDesktopRejoinDomain

Checks whether desktops can be added to an AD domain again in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/batch-rejoin-domain/check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    required    array<string>    body    Desktop ID list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace BatchCheckDesktopRejoinDomain --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchCheckDesktopRejoinDomain --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace BatchCheckDesktopRejoinDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total quantity.
  desktops.[N].desktop_id
    string    Desktop ID.
  desktops.[N].desktop_name
    string    Desktop name.
  desktops.[N].image_name
    string    Image name.
  desktops.[N].domain_status
    integer    Domain joining status. |-
    **1**: normal.
    **2**: out-of-domain.
    **3**: not reported.
  desktops.[N].rejoin_able
    boolean    Whether the desktop can be added to the domain.
  desktops.[N].product.product_id
    string    Product ID.
  desktops.[N].product.flavor_id
    string    Specifications ID.
  desktops.[N].product.type
    string    Product type.
    
    - BASE: basic product package. OS is the only commercial software product in the package. Only this type of package can be used for private images.
  desktops.[N].product.cpu
    string    CPU.
  desktops.[N].product.memory
    string    Memory.
  desktops.[N].product.descriptions
    string    Product description.
  desktops.[N].product.charge_mode
    string    Billing type of the package. 1 indicates yearly/monthly billing, and 0 indicates pay-per-use billing.
  desktops.[N].product.architecture
    string    Product architecture.
  desktops.[N].product.is_gpu
    boolean    Whether the specifications are of the GPU type.
  desktops.[N].product.package_type
    string    Package type.
    - **ultimate**: ultimate edition
    - **enterprise**: enterprise edition
    - **general**: general office edition
    - **workstation**: cloud workstation edition
    - **dedicated**: dedicated edition
    - **solver**: solver edition
    - **agile**: agile office edition
  desktops.[N].product.system_disk_type
    string    System disk type.
  desktops.[N].product.system_disk_size
    string    System disk size.
  desktops.[N].product.contain_data_disk
    boolean    Whether data disks are included in the package billing. **off** indicates no.
  desktops.[N].product.resource_type
    string    Resource type.
  desktops.[N].product.cloud_service_type
    string    Cloud service type.
  desktops.[N].product.volume_product_type
    string    Disk type.
  desktops.[N].product.status
    string    The status can be **normal** (by default, on sale), **sellout** (sold out), and **abandon** (unavailable).
  desktops.[N].error_code
    string    Error code.
  desktops.[N].error_msg
    string    Error information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktops": [
    {
      "desktop_id": "acbxxx0695-4b5c-a9a2-8xxxxd7f4999",
      "desktop_name": "test-desktop2",
      "domain_status": 2,
      "error_code": "XXXX",
      "error_msg": "xxxx",
      "image_name": "test-image2",
      "rejoin_able": true
    }
  ],
  "total_count": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
