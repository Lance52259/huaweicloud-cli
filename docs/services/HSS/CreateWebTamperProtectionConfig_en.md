# CreateWebTamperProtectionConfig

This API is used to create a WTP configuration.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/webtamper/protection-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --type
    required    string    body    **Definition**
    Web tamper protection type.
    **Constraints**
    N/A
    **Range**
    - **container_wtp**: container WTP
    
    **Default Value**
    N/A
  --container_wtp_info.cluster_id
    optional    string    body    **Definition**
    Cluster ID.
    **Constraints**
    This parameter is valid only when **protect_type** is set to **cluster**.
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --container_wtp_info.cluster_label_list.[N].key
    optional    string    body    **Definition**
    Key name of the cluster resource tag.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --container_wtp_info.cluster_label_list.[N].value
    optional    string    body    **Definition**
    Value of a cluster resource tag.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --container_wtp_info.host_id
    optional    string    body    **Definition**
    Host ID.
    **Constraints**
    This parameter is valid only when **protect_type** is set to **host**.
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --container_wtp_info.protect_image_list.[N].exclude_file_types.[N]
    optional    array<string>    body    **Definition**
    Excluded file types.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 32 characters.
    **Default Value**
    N/A
  --container_wtp_info.protect_image_list.[N].image_name
    optional    string    body    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --container_wtp_info.protect_image_list.[N].image_type
    optional    string    body    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **registry**: repository image
    - **local**: local image
    - **custom**: custom image
    
    **Default Value**
    custom
  --container_wtp_info.protect_image_list.[N].image_version
    optional    string    body    **Definition**
    Image version
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 64 characters.
    **Default Value**
    N/A
  --container_wtp_info.protect_image_list.[N].protect_directory_info_list.[N].backup_directory
    optional    string    body    **Definition**
    Backup directory.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --container_wtp_info.protect_image_list.[N].protect_directory_info_list.[N].exclude_child_directory_list.[N]
    optional    array<string>    body    **Definition**
    Subdirectories to be excluded.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --container_wtp_info.protect_image_list.[N].protect_directory_info_list.[N].exclude_file_list.[N]
    optional    array<string>    body    **Definition**
    Subfiles to be excluded.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --container_wtp_info.protect_image_list.[N].protect_directory_info_list.[N].protect_directory
    optional    string    body    **Definition**
    Protected directory.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --container_wtp_info.protect_type
    optional    string    body    **Definition**
    Protection type.
    **Constraints**
    N/A
    **Range**
    - **cluster**: web tamper protection for containers in a cluster
    - **host**: web tamper protection for containers on a server
    
    **Default Value**
    N/A
  --container_wtp_info.web_app_name
    optional    string    body    **Definition**
    Website application name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --monitor_process
    optional    boolean    body    **Definition**
    Whether to monitor processes to check for tampering.
    **Constraints**
    N/A
    **Range**
    - **true**: Monitor tampering processes.
    - **false**: Do not monitor tampering processes.
    
    **Default Value**
    true
  --open_protection_immediately
    optional    boolean    body    **Definition**
    Whether to enable protection immediately.
    **Constraints**
    N/A
    **Range**
    - **true**: Enable protection immediately.
    - **false**: Save the configuration and do not enable protection now.
    
    **Default Value**
    false
  --privileged_child
    optional    boolean    body    **Definition**
    Whether the subprocess of a privileged process still has privileges.
    **Constraints**
    This parameter is valid only when **monitor_process** is set to **true**. (If no process monitoring is performed, privileged processes cannot be checked.)
    **Range**
    - **true**: The subprocess of a privileged process is still a privileged process.
    - **false**: The subprocess of a privileged process is no longer a privileged process.
    
    **Default Value**
    false
  --privileged_process_list.[N]
    optional    array<string>    body    **Definition**
    Privileged process path.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --protect_mode
    optional    string    body    **Definition**
    Protection mode.
    **Constraints**
    N/A
    **Range**
    - **alarm**: alarm mode
    - **block**: blocking mode
    **Default Value**
    alarm
  --quota_info.charging_mode
    optional    string    body    **Definition**
    Billing mode
    **Constraints**
    N/A
    **Range**
    - **packet_cycle**: yearly/monthly
    
    **Default Value**
    N/A
  --quota_info.resource_id_list.[N]
    optional    array<string>    body    **Definition**
    Quota ID
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateWebTamperProtectionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateWebTamperProtectionConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "container_wtp_info": {
      "cluster_id": "71axxxxx-0xxf-4xxa-bd28-5exxxxx1817f",
      "cluster_label_list": [
        {
          "key": "app_name",
          "value": "test_app"
        }
      ],
      "host_id": "92axxxxx-1xx0-5xxb-3d27-5exxxxx12290",
      "protect_image_list": [
        {
          "exclude_file_types": [
            {}
          ],
          "image_name": "registry-cbu.huawei.com/scc_hss_container/hostguard",
          "image_type": "custom",
          "image_version": "3.2.22.x86_64",
          "protect_directory_info_list": [
            {
              "backup_directory": "/var/temp/wtp_backup",
              "exclude_child_directory_list": [
                {}
              ],
              "exclude_file_list": [
                {}
              ],
              "protect_directory": "/root/www"
            }
          ]
        }
      ],
      "protect_type": "cluster",
      "web_app_name": "my_web_app"
    },
    "monitor_process": true,
    "open_protection_immediately": true,
    "privileged_child": true,
    "privileged_process_list": [
      {}
    ],
    "protect_mode": "alarm",
    "quota_info": {
      "charging_mode": "packet_cycle",
      "resource_id_list": [
        {}
      ]
    },
    "type": "container_wtp"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateWebTamperProtectionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
