# ListPoolDesktopsDetail

This interface is used to query desktop information in a desktop pool.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktop-pools/{{pool_id}}/desktops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --availability_zone
    optional    string    query    Queries AZs.
  --charge_mode
    optional    string    query    Billing mode. The value can be **0** (monthly) or **1** (pay-per-use).
  --computer_name
    optional    string    query    Desktop name.
  --computer_names
    optional    array<string>    query    List of desktop names.
  --desktop_id
    optional    array<string>    query    Desktop ID.
  --desktop_ip
    optional    string    query    Desktop IP address.
  --desktop_type
    optional    string    query    Desktop type. If this parameter is left empty, all desktops are queried.
    - **DEDICATED**: common desktops, including exclusive desktops and dedicated desktops.
    - **POOLED**: pooled desktop, that is, desktop in a desktop pool.
  --domain_status
    optional    integer    query    Domain joining status. |-
    **1**: normal.
    **2**: out-of-domain.
    **3**: not reported.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --image_id
    optional    string    query    Image ID.
  --in_maintenance_mode
    optional    boolean    query    Filters by maintenance mode.
  --inconsistent_type
    optional    string    query    This type is used to filter desktops whose specifications are different from those of the desktop pool.
    - **PRODUCT_ID**: Searches for desktops whose **productID** is different from the desktop pool package ID.
    - **IMAGE_ID**: Searches for desktops whose **imageID** is different from the desktop pool image ID.
    - **DISK_NUM**: Searches for desktops whose data disk quantity is different from that configured in the desktop pool.
    - **DISK_SIZE**: Searches for desktops whose accumulated disk capacity is different from that configured for the desktop pool.
  --is_share_desktop
    optional    boolean    query    Whether the desktop is a collaborative desktop.
  --is_support_internet
    optional    boolean    query    Whether network access is supported.
  --isolated
    optional    boolean    query    Isolation status of a dynamic pooled desktop. **false** indicates that the desktop is not isolated, and **true** indicates that the desktop is isolated.
  --limit
    optional    integer    query    Limits the quantity of returned desktops in pagination query. The value ranges from 0 to 100. The default value is **10**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --sort_field
    optional    string    query    Sorting field name, which must be used together with the sort_type field.
    - created: indicates the creation time.
    - computer_name: desktop name.
  --sort_type
    optional    string    query    Sorting type. The default value is ascending. This parameter must be used together with sort_field.
    - ASC ascending order.
    - DESC: descending order.
  --status
    optional    string    query    Desktop status.
    
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **ERROR**: abnormal
    - **HIBERNATED**: hibernated
  --subnet_id
    optional    string    query    Subnet ID of the desktop.
  --tag
    optional    string    query    Desktop tag. Example:
    
    - key1=value1
    - key1=value1, key2=value2
  --user_attached
    optional    boolean    query    Whether a desktop is assigned to a user.
  --user_name
    optional    string    query    Specifies the user to which the desktop belongs. This parameter is invalid when user_names is transferred.
  --user_names
    optional    array<string>    query    Desktop user. Up to 100 users can be filtered in batches.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListPoolDesktopsDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListPoolDesktopsDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "pool_id": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "charge_mode": "value",
    "computer_name": "value",
    "computer_names": [
      "value1"
    ],
    "desktop_id": [
      "value1"
    ],
    "desktop_ip": "value",
    "desktop_type": "value",
    "domain_status": 1,
    "enterprise_project_id": "value",
    "image_id": "value",
    "in_maintenance_mode": true,
    "inconsistent_type": "value",
    "is_share_desktop": true,
    "is_support_internet": true,
    "isolated": true,
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "status": "value",
    "subnet_id": "value",
    "tag": "value",
    "user_attached": true,
    "user_name": "value",
    "user_names": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListPoolDesktopsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  pool_desktops.[N]
    array<string>    Pooled desktop details.
  total_count
    integer    Total number of desktops.
  on_demand_desktops_num
    integer    Total number of pay-per-use desktops.
  period_desktops_num
    integer    Total number of yearly/monthly desktops.
  on_demand_free_image_desktops_num
    integer    Total number of pay-per-use desktops with free images.
  on_demand_charge_image_desktops_num
    integer    Total number of pay-per-use desktops with charged images.
  period_free_image_desktops_num
    integer    Total number of yearly/monthly desktops with free images.
  period_charge_image_desktops_num
    integer    Total number of yearly/monthly desktops with charged images.
  inconsistent_type
    string    This type is used to filter desktops whose specifications are different from those of the desktop pool.
    - **PRODUCT**: Searches for desktops whose **productID** is different from the desktop pool package ID.
    - **IMAGE**: Searches for desktops whose **imageID** is different from the desktop pool image ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "on_demand_desktops_num": 1,
  "period_desktops_num": 0,
  "pool_desktops": [
    {
      "addresses": {
        "06f0647b-b3da-439d-bfb2-4cb13da322d9": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:ea:6d:b5",
            "OS-EXT-IPS:type": "fixed",
            "addr": "172.17.148.220",
            "version": "4"
          }
        ],
        "f642bf0e-a8ed-4099-9d6f-bd138efefeb9": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:98:4a:0c",
            "OS-EXT-IPS:type": "fixed",
            "addr": "10.1.228.227",
            "version": "4"
          }
        ]
      },
      "attach_state": "UNATTACH",
      "availability_zone": "cn-north-7c",
      "bill_resource_id": "ffb9a973-da80-4f58-9f71-5c83c229b3f9",
      "computer_name": "desktop-mwaxmga",
      "created": "2025-05-22T09:48:55.864Z",
      "data_volumes": [
        {
          "bill_resource_id": "14289779-6668-402a-9cfb-2218a4b95507",
          "create_time": "2025-05-22T09:48:47.378Z",
          "device": "/dev/sdb",
          "display_name": "desktop-mwaxmga-volume-0001",
          "id": "f4fe25e536f111f0ade6fa163e5a5e29",
          "resource_spec_code": "workspace.volume.high",
          "size": 10,
          "type": "SAS",
          "volume_id": "14289779-6668-402a-9cfb-2218a4b95507"
        }
      ],
      "desktop_id": "ffb9a973-da80-4f58-9f71-5c83c229b3f9",
      "desktop_type": "POOLED",
      "enterprise_project_id": "0",
      "flavor": {
        "id": "c7.large.2",
        "links": []
      },
      "in_maintenance_mode": false,
      "inconsistent_types": [],
      "internet_mode_list": [
        "WORKSPACE_BANDWIDTH"
      ],
      "ip_addresses": [
        "172.16.11.116",
        "172.26.204.142"
      ],
      "ipv4": "172.16.11.116",
      "ipv6": "",
      "is_attaching_eip": false,
      "is_support_internet": true,
      "login_status": "REGISTERED",
      "metadata": {
        "bill_resource_id": "ffb9a973-da80-4f58-9f71-5c83c229b3f9.workspace",
        "charging_mode": "0",
        "desktop_os_version": "Version2009(OS Build 19041.1288)",
        "image_name": "WKS_WIN1064_UserImage",
        "metering.image_id": "cc3bbc0b-9441-461b-b80b-48c52f3aed08",
        "metering.resourcespeccode": "c7.large.2.win",
        "metering.resourcetype": "1",
        "os_bit": "64",
        "os_type": "Windows"
      },
      "os_host_name": "desktop-mwaxmga",
      "os_version": "Version2009(OS Build 19041.1288)",
      "product": {
        "architecture": "x86",
        "charge_mode": "1",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "Ultimate | 2 vCPUs | 4 GB memory",
        "flavor_id": "c7.large.2",
        "is_gpu": false,
        "memory": "4096",
        "package_type": "ultimate",
        "product_id": "workspace.x86.ultimate.large2",
        "resource_type": "hws.resource.type.workspace.desktop",
        "status": "normal",
        "system_disk_size": "140",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "product_id": "workspace.x86.ultimate.large2",
      "root_volume": {
        "bill_resource_id": "c6367195-1231-49e4-bb89-c2201d4c1986",
        "create_time": "2025-05-22T09:48:47.366Z",
        "device": "/dev/sda",
        "display_name": "desktop-mwaxmga-volume-0000",
        "id": "f4fc32db36f111f0ade6fa163e5a5e29",
        "resource_spec_code": "workspace.volume.high",
        "size": 80,
        "type": "SAS",
        "volume_id": "c6367195-1231-49e4-bb89-c2201d4c1986"
      },
      "sid": "4f65a743-283c-4612-bce4-7d4c9a9c3bfe",
      "site_name": "Huawei Cloud Central Site",
      "site_type": "CENTER",
      "status": "ACTIVE",
      "subnet_id": "c7f30df4-f3ac-4807-9599-18950b05455f",
      "tags": [],
      "task_status": "",
      "user_group_list": [],
      "user_list": []
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
