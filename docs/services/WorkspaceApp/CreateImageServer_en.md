# CreateImageServer

Creates an image instance.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image-servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --authorize_accounts.[N].account
    required    string    body    User (group).
  --authorize_accounts.[N].account_type
    required    string    body    User type.
    **USER**: user
    **USER_GROUP**: user group.
  --image_ref.id
    required    string    body    Unique ID of the image source.
  --image_ref.image_type
    required    string    body    Image source type. Options:
    **gold**: KooGallery image
    **public**: public image
    **private**: private image
    **shared**: shared image
    **other**: other images
  --name
    required    string    body    Image instance name. Requirements:
    1. Contains letters, digits, underscores (_), and hyphens (-). Spaces are not allowed.
    2. Contains 1 to 64 characters.
  --product_id
    required    string    body    Image instance product package ID.
  --root_volume.size
    required    integer    body    Disk capacity (a multiple of 10, in GB). Options:
    - System disk: **minLength**: 10; **maxLength**: 1024
    - Data disk: **minLength**: 10; **maxLength**: 32768.
  --root_volume.type
    required    string    body    Disk type. For details about how to obtain available disk types, see parameter **ListVolumeType**. Options:
    **ESSD**: Extreme SSD
    **SSD**: Ultra-high I/O
    **GPSSD**: General-purpose SSD
    **SAS**: High I/O
    **SATA**: Common I/O
  --subnet_id
    required    string    body    Unique ID of the subnet where the image instance network interface is.
  --vpc_id
    required    string    body    Unique ID of the VPC where the image instance is.
  --attach_apps.[N]
    optional    array<string>    body    Unique ID of software in the cloud application repository.
  --authorize_accounts.[N].domain
    optional    string    body    Domain name.
  --availability_zone
    optional    string    body    AZ of an image instance. If this parameter is left blank, an AZ is randomly selected.
  --description
    optional    string    body    Image instance description.
  --enterprise_project_id
    optional    string    body    **⚠: This attribute is reserved and no value is required. Currently, the image product belongs to the **default** enterprise project by default.**
    ID of the enterprise project to which the image belongs. The default value is the **default** enterprise project.
    For details about how to obtain enterprise project IDs and enterprise project characteristics, see [Enterprise Center Overview](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0123692049.html).
  --extra_session_size
    optional    integer    body    Number of paid sessions.
  --extra_session_type
    optional    string    body    Paid session type:
    **GPU**: GPU session
    **CPU**: common CPU session
  --flavor_id
    optional    string    body    Specification ID.
  --image_ref.product_id
    optional    string    body    Product ID of the image source. This parameter is mandatory when the value of image type is set to **gold**.
  --image_ref.spce_code
    optional    string    body    Specification code of the image source. This parameter is mandatory when the value of image type is set to **gold**.
  --is_vdi
    optional    boolean    body    Indicates whether the VDI single-session mode is used.
  --ou_name
    optional    string    body    Organization Name.
  --root_volume.cluster_id
    optional    string    body    ID of the storage pool used by the ECS system disk.
  --route_policy.cpu_threshold
    optional    integer    body    CPU usage threshold, in percentage.
  --route_policy.max_session
    optional    integer    body    Maximum number of sessions on a single server.
  --route_policy.mem_threshold
    optional    integer    body    Memory usage threshold (%).
  --scheduler_hints.dedicated_host_id
    optional    string    body    Workspace host ID.
  --scheduler_hints.tenancy
    optional    string    body    Type.
  --tags.[N].key
    optional    string    body    Key. The value can contain a maximum of 128 Unicode characters.
    1. It can contain UTF-8 letters, digits, spaces, and the following characters: _ . : = + - @
    2. The value cannot start or end with a space.
  --tags.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters.
    The value can contain UTF-8 letters, digits, spaces, or the following special characters: _ . : = + - @
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp CreateImageServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp CreateImageServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attach_apps": [
      {}
    ],
    "authorize_accounts": [
      {
        "account": "zhangsan***@test.com",
        "account_type": "USER_GROUP",
        "domain": "siv.***.huawei.com"
      }
    ],
    "availability_zone": "cn-north-5a",
    "description": "Process development application image (Windows Server 2016)",
    "enterprise_project_id": "0",
    "extra_session_size": 2,
    "extra_session_type": "CPU",
    "flavor_id": "c3.large.4",
    "image_ref": {
      "id": "1",
      "image_type": "private",
      "product_id": "00301-1238008-0--0",
      "spce_code": "78b3e72878a81a9b3bfd2b3c912c0f58"
    },
    "is_vdi": false,
    "name": "Process development application image",
    "ou_name": "wksappusers",
    "product_id": "966e942b-ca09-4edc-8de7-9be0ccc350e1",
    "root_volume": {
      "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
      "size": 10,
      "type": "SSD"
    },
    "route_policy": {
      "cpu_threshold": 85,
      "max_session": 2,
      "mem_threshold": 85
    },
    "scheduler_hints": {
      "dedicated_host_id": "string",
      "tenancy": "string"
    },
    "subnet_id": "0ddf778f-c0fe-4717-9251-001caee7c95e",
    "tags": [
      {
        "key": "demo01",
        "value": "01"
      }
    ],
    "vpc_id": "6d611025-b2e1-4877-b237-5eb10d37d86a"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp CreateImageServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "697612196825268224"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
