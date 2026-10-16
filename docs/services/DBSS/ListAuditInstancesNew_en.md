# ListAuditInstancesNew

Query the audit instance list.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/audit/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    **Definition**
    Number of records queried on each page.
    **Constraints**
    Only integers greater than 0 are supported.
    **Range**
    Greater than 0 and less than or equal to 1000
    **Default Value**
    The default value is 100.
  --offset
    optional    string    query    **Definition**
    Pagination offset. The query starts after the offset of the first data record.
    **Constraints**
    Only integers greater than or equal to 0 are supported.
    **Range**
    Greater than or equal to 0
    **Default Value**
    The default value is 0.
```

## Examples

```bash
hcloud DBSS ListAuditInstancesNew --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].binding_db_type
    string    Database type
  instances.[N].charge_model
    string    Billing mode. The value can be:
    - Period
    - Demand
  instances.[N].comment
    string    Remarks
  instances.[N].config_num
    integer    Configured databases
  instances.[N].connectIpv6
    string    IPV6
  instances.[N].connect_ip
    string    IPV4
  instances.[N].cpu
    integer    CPUs
  instances.[N].created
    string    Creation time
  instances.[N].database_limit
    integer    Maximum number of databases
  instances.[N].effect
    integer    Instance result status. The value can be:
    - 1: The instance is frozen and can be released.
    - 2: frozen and cannot be released
    - 3: frozen and unrenewable
  instances.[N].enterprise_project_id
    string    Enterprise project ID
  instances.[N].expired
    string    Expiration time.
  instances.[N].failed_reason
    string    Failure cause
  instances.[N].instance_id
    string    Instance ID
  instances.[N].keep_days
    string    Online days
  instances.[N].name
    string    Instance name
  instances.[N].new_version
    string    Latest version
  instances.[N].port_id
    string    Port ID.
  instances.[N].ram
    integer    Memory
  instances.[N].region
    string    Region
  instances.[N].remain_days
    string    Remaining period (days)
  instances.[N].resource_id
    string    Resource ID.
  instances.[N].resource_spec_code
    string    Resource specification code
  instances.[N].scene
    string    Freezing scenario
    - POLICE: frozen due to public security issues
    - ILLEGAL: frozen due to abuse
    - VERIFY: frozen due to lack of identity verification
    - PARTNER: frozen for partnership
    - ARREARS: frozen due to common reasons
  instances.[N].security_group_id
    string    Security group ID.
  instances.[N].specification
    string    Specifications
  instances.[N].status
    string    Instance status
     - SHUTOFF: disabled
     - ACTIVE: running. Any operation is allowed.
     - DELETING: The instance is being deleted. No operation is allowed.
     - BUILD: The instance is being created. No operation is allowed.
     - DELETED
     - ERROR: faulty. Only deletion is allowed.
     - HAWAIT: The standby is being created. No operation is allowed.
     - FROZEN: Frozen. Only renewal, binding, and unbinding are allowed.
     - UPGRADING: The instance is being upgraded. New upgrade operations are not allowed.
  instances.[N].subnet_id
    string    Subnet ID.
  instances.[N].supported_feature.[N]
    array<string>    Functions
  instances.[N].task
    string    Task status. The options are as follows:
     - powering-on: The instance is being started and can be bound to or unbound.
     - powering-off: The instance is being shut down and can be bound to or unbound.
     - rebooting: The instance is being restarted and can be bound to or unbound.
     - delete_wait: The instance is waiting for deletion. No operations are allowed on the cluster or the instance.
     - NO_TASK: The task is not displayed.
  instances.[N].timezone
    string    Time zone.
  instances.[N].upgrade_log
    string    Upgrade logs
  instances.[N].version
    string    Instance edition
  instances.[N].vpc_id
    string    VPC private cloud ID
  instances.[N].zone
    string    Availability zone
  total
    integer    Total number of records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "charge_model": "Demand",
      "comment": "",
      "config_num": 1,
      "connect_ip": "192.168.0.229",
      "connect_ipv6": null,
      "cpu": 4,
      "created": "2021-04-21 04:37:54",
      "database_limit": 3,
      "effect": null,
      "expired": null,
      "instance_id": "8c53ed03-8ed7-4ff2-ad97-7b2d6d1dd364",
      "keep_days": null,
      "name": "DBSS-Test",
      "new_version": null,
      "port_id": "dc4bd420-e01c-4d12-a7ff-814f17c63079",
      "ram": 16384,
      "region": "cn-cmcc1",
      "remain_days": null,
      "resource_id": "062212d8-8e30-4783-9671-43f3f1f3bb1e",
      "resource_spec_code": "dbss.bypassaudit.low",
      "scene": null,
      "security_group_id": "f0fbec06-bcf6-4c7e-99fa-f0ddfbb1d9bd",
      "specification": "Low | 3 Proxy",
      "status": "ACTIVE",
      "subnet_id": "97ef0bb5-3759-4db4-aa49-0d087ed49ce5",
      "task": "NO_TASK",
      "version": "21.04.16.164614",
      "vpc_id": "76d98391-5abc-46ed-b8a8-f664202cb166",
      "zone": "cn-cmcc1a-01"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
