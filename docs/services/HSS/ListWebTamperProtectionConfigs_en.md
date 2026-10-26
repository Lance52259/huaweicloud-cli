# ListWebTamperProtectionConfigs

This API is used to query the web tamper protection configuration list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/protection-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    **Definition**
    Web tamper protection type.
    **Constraints**
    N/A
    **Range**
    - **container_wtp**: container WTP
    
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --cluster_name
    optional    string    query    **Definition**
    Cluster name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --host_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server Name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --host_private_ip
    optional    string    query    **Definition**
    Server private IP address
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --id
    optional    string    query    **Definition**
    Web tamper protection configuration ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --image_name
    optional    string    query    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
  --image_version
    optional    string    query    **Definition**
    Image version
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --protect_type
    optional    string    query    **Definition**
    Protection type.
    **Constraints**
    N/A
    **Range**
    - **cluster**: protection within a cluster
    - **host**: protection within a server
    
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Protection status
    **Constraints**
    N/A
    **Range**
    - **not_protect**: unprotected
    - **protected**: protected
    - **partial_protected**: partially protected
     - **protect_failed**: protection failed
    - **redundant**: redundant protection
    
    **Default Value**
    N/A
  --web_app_name
    optional    string    query    **Definition**
    Website application name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWebTamperProtectionConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWebTamperProtectionConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "host_private_ip": "value",
    "id": "value",
    "image_name": "value",
    "image_version": "value",
    "limit": 1,
    "offset": 1,
    "protect_type": "value",
    "status": "value",
    "type": "value",
    "web_app_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWebTamperProtectionConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of web tamper protection configurations.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].id
    string    **Definition**
    Web tamper protection configuration ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].protect_mode
    string    **Definition**
    Protection mode.
    **Range**
    - **alarm**: alarm mode
    - **block**: blocking mode
  data_list.[N].monitor_process
    boolean    **Definition**
    Whether to monitor processes to check for tampering.
    **Range**
    - **true**: Monitor tampering processes.
    - **false**: Do not monitor tampering processes.
  data_list.[N].privileged_process_list.[N]
    array<string>    **Definition**
    Privileged process path.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].privileged_child
    boolean    **Definition**
    Whether the subprocess of a privileged process still has privileges.
    **Range**
    - **true**: The subprocess of a privileged process is still a privileged process.
    - **false**: The subprocess of a privileged process is no longer a privileged process.
  data_list.[N].protect_directory_info_list.[N].protect_directory
    string    **Definition**
    Protected directory.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].protect_directory_info_list.[N].exclude_child_directory_list.[N]
    array<string>    **Definition**
    Subdirectories to be excluded.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].protect_directory_info_list.[N].exclude_file_list.[N]
    array<string>    **Definition**
    Subfiles to be excluded.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].protect_directory_info_list.[N].backup_directory
    string    **Definition**
    Backup directory.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].exclude_file_types.[N]
    array<string>    **Definition**
    Excluded file types.
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].status
    string    **Definition**
    Protection status
    **Range**
    - **not_protect**: unprotected
    - **protected**: protected
    - **partial_protected**: partially protected
     - **protect_failed**: protection failed
    - **redundant**: redundant protection
  data_list.[N].protected_container_nums
    integer    **Definition**
    Number of protected containers.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].protected_event_nums
    integer    **Definition**
    Number of protection events generated by the current protection configuration.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].resource_id
    string    **Definition**
    Quota ID bound to the protection configuration.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].container_wtp_info.web_app_name
    string    **Definition**
    Web Application Name
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].container_wtp_info.image_name
    string    **Definition**
    Image
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].container_wtp_info.image_version
    string    **Definition**
    Image version
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].container_wtp_info.image_type
    string    **Definition**
    Image type.
    **Range**
    - **registry**: repository image
    - **local**: local image
    - **custom**: custom image
  data_list.[N].container_wtp_info.protect_type
    string    **Definition**
    Protection type.
    **Range**
    - **cluster**: web tamper protection for containers in a cluster
    - **host**: web tamper protection for containers on a server
  data_list.[N].container_wtp_info.cluster_info.cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].container_wtp_info.cluster_info.cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].container_wtp_info.cluster_info.cluster_version
    string    **Definition**
    Cluster version.
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].container_wtp_info.cluster_info.cluster_type
    string    **Definition**
    Cluster type.
    **Range**
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
  data_list.[N].container_wtp_info.cluster_label_list.[N].key
    string    **Definition**
    Key name of the cluster resource tag.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].container_wtp_info.cluster_label_list.[N].value
    string    **Definition**
    Value of a cluster resource tag.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].container_wtp_info.host_info.host_id
    string    **Definition**
    Host ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].container_wtp_info.host_info.host_name
    string    **Definition**
    Host Name
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].container_wtp_info.host_info.host_private_ip
    string    **Definition**
    Private IP address of the server.
    **Range**
    The value can contain 1 to 128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "container_wtp_info": {
        "cluster_info": {
          "cluster_id": "44axxxxx-0xxf-2xx1-9067-5exxxxx13436",
          "cluster_name": "my-cluster",
          "cluster_type": "cce",
          "cluster_version": "1.18.3"
        },
        "cluster_label_list": [
          {
            "key": "app_name",
            "value": "test_app"
          }
        ],
        "host_info": {
          "host_id": "4fe31ffc-330d-11f1-a771-fa163e5eb651",
          "host_name": "Server name",
          "host_private_ip": "127.0.0.1"
        },
        "image_name": "registry-cbu.huawei.com/scc_hss_container/hostguard",
        "image_type": "custom",
        "image_version": "3.2.22.x86_64",
        "protect_type": "cluster",
        "web_app_name": "test"
      },
      "exclude_file_types": [
        "log"
      ],
      "id": "60axxxxx-0xxf-4xx1-be38-5exxxxx1362f",
      "monitor_process": true,
      "privileged_child": false,
      "privileged_process_list": [
        "/usr/local/opa"
      ],
      "protect_directory_info_list": [
        {
          "backup_directory": "/var/temp/wtp_backup",
          "exclude_child_directory_list": [
            "/root/www/log"
          ],
          "exclude_file_list": [
            "/root/www/image/logo.png"
          ],
          "protect_directory": "/root/www"
        }
      ],
      "protect_mode": "alarm",
      "protected_container_nums": 14,
      "protected_event_nums": 5,
      "resource_id": "21axxxxx-0xxf-2xx1-be67-5exxxxx13783",
      "status": "not_protect"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
