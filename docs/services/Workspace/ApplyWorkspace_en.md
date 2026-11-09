# ApplyWorkspace

Subscribes to Huawei Cloud Workspace.

An asynchronous API. If this API can be called, the background receives the request for subscribing to Huawei Cloud Workspace. However, you need to call the **GET /v2/{project_id}/workspace-sub-jobs** API to query the task execution status.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ad_domains.domain_type
    required    string    body    Domain type.
    - **LITE_AS**: local authentication
    - **LOCAL_AD**: local AD
    When **domain_type** is set to **LOCAL_AD**, ensure that the selected VPC can be connected to the network to which the AD belongs.
  --access_mode
    optional    string    body    Access mode.
    - INTERNET: access through Internet
    - DEDICATED: access through Direct Connect
    - BOTH: access through Internet or Direct Connect
  --ad_domains.active_dns_ip
    optional    string    body    IP address of the primary DNS. This parameter is mandatory when the domain type is set to **LOCAL_AD**.
  --ad_domains.active_domain_ip
    optional    string    body    IP address of the primary domain controller. This parameter is mandatory when the domain type is set to **LOCAL_AD**.
  --ad_domains.active_domain_name
    optional    string    body    Name of the primary domain controller. This parameter is mandatory when the domain type is set to **LOCAL_AD**.
  --ad_domains.cba_enabled
    optional    boolean    body    Whether to enable smartcard authentication.
  --ad_domains.certificate_id
    optional    string    body    Smartcard certificate ID.
  --ad_domains.delete_computer_object
    optional    integer    body    Whether to delete the corresponding computer object from the AD when deleting the desktop. The value 0 indicates that the computer object is not deleted, and the value 1 indicates that the computer object is deleted.
  --ad_domains.domain_admin_account
    optional    string    body    Domain administrator account. This parameter is mandatory when the domain type is set to **LOCAL_AD**.
    The domain administrator account must be available on the AD server.
  --ad_domains.domain_name
    optional    string    body    Domain name. This parameter is mandatory when the domain type is set to **LOCAL_AD**.
    The domain name must be an existing domain name on the Windows AD server and can contain a maximum of 55 characters.
  --ad_domains.domain_password
    optional    string    body    Domain administrator account and password. This parameter is mandatory when the domain type is set to **LOCAL_AD**.
  --ad_domains.standby_dns_ip
    optional    string    body    IP address of the backup DNS. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domains.standby_domain_ip
    optional    string    body    IP address of the backup domain controller. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domains.standby_domain_name
    optional    string    body    Name of the backup domain controller. This parameter is mandatory when domain type is set to **LOCAL_AD** and the standby node is configured.
  --ad_domains.tls_config.cert_end_time
    optional    string    body    Time when the certificate expires, for example, 2022-01-25T09:24:27.
  --ad_domains.tls_config.cert_pem
    optional    string    body    PEM content. If the content exists, update it. Otherwise, upload it. The query result is not returned.
  --ad_domains.tls_config.cert_start_time
    optional    string    body    Time when the certificate starts to take effect, for example, 2022-01-25T09:24:27.
  --ad_domains.use_ldaps
    optional    boolean    body    Whether to enable LDAPS.
  --apply_shared_vpc_dedicated_param.address
    optional    string    body    Shared VPC Direct Connect address specified by the tenant.
  --apply_shared_vpc_dedicated_param.availability_zone.[N]
    optional    array<string>    body    AZ used for subscribing to service resources. By default, two AZs are randomly used.
  --apply_shared_vpc_dedicated_param.port
    optional    integer    body    Shared VPC Direct Connect address port specified by the tenant.
  --dedicated_subnets
    optional    string    body    List of Direct Connect access network segments. Multiple network segments are separated by semicolons (;). The list contains a maximum of five network segments.
  --enterprise_id
    optional    string    body    Enterprise ID.
    An enterprise ID is your unique identifier on Workspace. End users need to enter an enterprise ID upon login. If an enterprise ID is not customized, the system automatically generates one. The value contains a maximum of 32 characters and can only include digits, letters, hyphens (-), and underscores (_).
  --is_send_email
    optional    boolean    body    Whether to send a notification email upon desktop unsubscription.
  --manage_subnet_cidr
    optional    string    body    Management subnet CIDR.
    Note: The value cannot be the same as the subnet CIDR of 172.16.0.0/12 or that specified by **subnet_ids**.
  --subnet_ids.[N].subnet_id
    optional    string    body    Subnet network ID.
  --vpc_id
    optional    string    body    VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ApplyWorkspace --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ApplyWorkspace --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_mode": "INTERNET",
    "ad_domains": {
      "active_dns_ip": "string",
      "active_domain_ip": "string",
      "active_domain_name": "string",
      "cba_enabled": true,
      "certificate_id": "string",
      "delete_computer_object": 0,
      "domain_admin_account": "string",
      "domain_name": "string",
      "domain_password": "string",
      "domain_type": "LITE_AS",
      "standby_dns_ip": "string",
      "standby_domain_ip": "string",
      "standby_domain_name": "string",
      "tls_config": {
        "cert_end_time": "string",
        "cert_pem": "string",
        "cert_start_time": "string"
      },
      "use_ldaps": true
    },
    "apply_shared_vpc_dedicated_param": {
      "address": "string",
      "availability_zone": [
        {}
      ],
      "port": 0
    },
    "dedicated_subnets": "192.168.0.0/24;10.0.0.0/16",
    "enterprise_id": "string",
    "is_send_email": true,
    "manage_subnet_cidr": "string",
    "subnet_ids": [
      {
        "subnet_id": "string"
      }
    ],
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ApplyWorkspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for subscribing to Huawei Cloud Workspace.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "0000000059071dbc01591661d3990019"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
