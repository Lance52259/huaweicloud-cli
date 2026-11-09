# AddActiveDirectoryDomain

This API is used to add a file system to an AD domain. Active Directory Domain Services (AD DS) is a directory service that provides unified identity and permissions management through domain networks. By adding an SFS Turbo file system to an AD domain, you can easily authenticate and manage user identities and control file permissions in that domain.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/active-directory-domain`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    The file system ID.
  --dns_server.[N]
    required    array<string>    body    The IP address corresponding to the DNS domain name. At least one IP address is required, and no more than three IP addresses are allowed. The first is the IP address of the preferred DNS server, and the others are those of alternative DNS servers.
  --domain_name
    required    string    body    The domain name of the domain controller. It is specified when the domain server is created.
  --password
    required    string    body    The password of the service account.
  --service_account
    required    string    body    The service account, which is specified when the domain server is created. **administrator** is used normally.
  --system_name
    required    string    body    The name of the file system in the AD domain.
  --organization_unit
    optional    string    body    A group of domain objects, such as users, computers, and printers. If you add the file system to an organizational unit (OU), it will become a member of that OU. If this parameter is left blank, the file system will be added to the **computers** OU.
  --overwrite_same_account
    optional    boolean    body    If the option is enabled and the domain controller already has the file system name you specified, the information you specified will overwrite the existing information in the domain controller.
  --vpc_id
    optional    string    body    The VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo AddActiveDirectoryDomain --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo AddActiveDirectoryDomain --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dns_server": [
      {}
    ],
    "domain_name": "SFSTURBO.COM",
    "organization_unit": "computers",
    "overwrite_same_account": true,
    "password": "pwdxxxxxx",
    "service_account": "administrator",
    "system_name": "sfs",
    "vpc_id": "26f6b565-xxxx-XXXX-xxxx-03f0bd975433"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo AddActiveDirectoryDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    The ID of the asynchronous task for joining the AD domain.
```

## Output Examples

### Successful response example (HTTP 202)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter domain_name is required and cannot be empty"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
