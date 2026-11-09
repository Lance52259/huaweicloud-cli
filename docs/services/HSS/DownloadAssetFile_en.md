# DownloadAssetFile

This API is used to export asset fingerprint information.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/asset/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_type
    required    string    query    **Definition**
    Asset fingerprint type.
    **Constraints**
    N/A
    **Range**
    - **users**: account
    - **auto_launch**: auto-started item
    - **database**: database
    - **jar_package**: middleware
    - **port**: open port
    - **process**: process
    - **web_cms**: web application
    - **web_framework**: web framework
    - **web_service**: web service
    - **web_site**: website
    - **app**: software
    - **kernel_module**: kernel module
    
    **Default Value**
    N/A
  --category
    required    string    query    **Definition**
    Category
    **Constraints**
    N/A
    **Range**
    
    - **host**
    - **container**
    **Default Value**
    host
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
  --export_headers.[N].[N]
    required    array<string>    body    **Definition**
    Export data table header details.
    **Constraints**
    The table header information must be in the following format: [[Field1,ColumnHeader1],[Field2,ColumnHeader2],[Field3,ColumnHeader3]]
    **Range**
    You can select some or all of the following values to form the table header information:
    All assets have the following fields:
    - **host_name**: server name
    - **host_ip**: server IP address
    Fields specific to other asset categories:
    - users
      - **user_name**: username
      - **login_permission**: whether the user has the login permission
      - **root_permission**: whether the user has the root permission
      - **user_group_name**: user group
      - **user_home_dir**: user directory
      - **shell**: shell started by the user
      - **recent_scan_time**: last scan time
      - **first_scan_time**: first scan time
      - **container_id**: container ID
      - **container_name**: container name
    - auto_launch
      - **name**: name
      - **type**: type
      - **path**: file path
      - **hash**: file hash
      - **run_user**: The user who runs it.
      - **recent_scan_time**: last scan time
      - **container_id**: container ID
      - **container_name**: container name
    - database
    - web_cms
    - web_service
      - **name**: software name
      - **version**: software version
      - **install_path**: installation path
      - **config_path**: configuration file path
      - **uid**: user ID
      - **mode**: software file permission
      - **pid**: software process ID
      - **proc_path**: software process path
      - **record_time**: scan time
      - **container_id**: container ID
      - **container_name**: container name
    - jar_package
      - **name**: name
      - **file_name**: file name
      - **catalogue**: category
      - **file_type**: file type
      - **version**: version
      - **path**: file path
      - **hash**: file hash
      - **uid**: user ID
      - **gid**: user group ID
      - **mode**: file permission
      - **pid**: process ID
      - **proc_path**: process path
      - **is_embedded**: whether the JAR package is an inner-layer JAR package
      - **package_path**: path of the outer JAR package
      - **record_time**: scan time
      - **container_id**: container ID
      - **container_name**: container name
    - port
      - **port_status**: whether the port needs to be processed
      - **port**: port number
      - **type**: type
      - **pid**: process ID
      - **path**: program file path
      - **laddr**: listening IP address
      - **container_id**: container ID
      - **container_name**: container name
    - process
      - **process_path**: process path
      - **launch_params**: startup parameter
      - **launch_time**: startup time
      - **user_name**: The user who runs it.
      - **run_permission**: execution permission
      - **process_pid**: process ID
      - **hash**: file hash
      - **container_id**: container ID
      - **container_name**: container name
    - web_framework
      - **name**: name
      - **file_name**: file name
      - **catalogue**: category
      - **file_type**: file type
      - **version**: version
      - **path**: file path
      - **hash**: file hash
      - **uid**: user ID
      - **gid**: user group ID
      - **mode**: file permission
      - **pid**: process ID
      - **proc_path**: process path
      - **record_time**: scan time
      - **container_id**: container ID
      - **container_name**: container name
    - web_site
      - **domain**: external domain name
      - **port**: external port number
      - **url_path**: URL path
      - **path**: web directory
      - **mode**: web directory file permission
      - **uid**: user ID
      - **record_time**: scan time
      - **is_https**: whether HTTPS is used
      - **pid**: process ID
      - **cert_issuer**: SSL certificate issuer
      - **cert_user**: SSL certificate user
      - **cert_issue_time**: SSL certificate issuance time
      - **cert_expired_time**: SSL certificate expiration time
      - **container_id**: container ID
      - **container_name**: container name
    - app
      - **app_name**: software name
      - **version**: version number
      - **update_time**: update time
      - **recent_scan_time**: last scan time
      - **container_id**: container ID
      - **container_name**: container name
    - kernel_module
      - **name**: name
      - **version**: version
      - **srcversion**: source code version
      - **desc**: description
      - **path**: file path
      - **size**: file size
      - **mode**: file permission
      - **uid**: user ID
      - **ctime**: file creation time
      - **mtime**: last modification time
      - **hash**: file hash
      - **record_time**: scan time
    **Default Value**
    N/A
  --search_param
    optional    string    body    **Definition**
    Query condition. The value is a string in JSON format. Example: {\"port_string\": \"8080\"}
    **Constraints**
    The request parameters of the following interfaces are in JSON format:
    - **users**: /v5/{project_id}/asset/users
    - **auto_launch**: /v5/{project_id}/asset/auto-launchs
    - **database**: /v5/{project_id}/asset/web-app-and-services
    - **jar_package**: /v5/{project_id}/asset/midwares/detail
    - **port**: /v5/{project_id}/asset/ports/detail
    - **process**: /v5/{project_id}/asset/processes/detail
    - **web_cms**: /v5/{project_id}/asset/web-app-and-services
    - **web_framework**: /v5/{project_id}/asset/host/web-framework
    - **web_service**: /v5/{project_id}/asset/web-app-and-services
    - **web_site**: /v5/{project_id}/asset/host/web-site
    - **app**: /v5/{project_id}/asset/apps
    - **kernel_module**: /v5/{project_id}/asset/host/kernel-module
    **Range**
    Length: 0 to 128 characters
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS DownloadAssetFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS DownloadAssetFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "export_headers": [
      {}
    ],
    "search_param": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_type": "value",
    "category": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS DownloadAssetFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    Export task ID.
    **Range**
    The value can contain 0 to 128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "513d9747-6059-495f-be82-2db216e643ae"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
