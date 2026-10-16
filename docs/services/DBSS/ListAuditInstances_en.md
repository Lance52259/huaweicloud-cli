# ListAuditInstances

This API is used to query the list of audit instances.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dbss/audit/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    Number of query records.
  --offset
    optional    string    query    **Definition**:
    Pagination offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    **Default Value**:
    The default value is 0.
```

## Examples

```bash
hcloud DBSS ListAuditInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].charge_model
    string    Billing mode. The options are as follows:
    - Period: yearly/monthly
    - Demand: on-demand.
  servers.[N].comment
    string    Remarks
  servers.[N].config_num
    integer    Total number of configured databases.
  servers.[N].connect_ip
    string    Connection address.
  servers.[N].connect_ipv6
    string    IPv6 connection address.
  servers.[N].cpu
    integer    CPUs
  servers.[N].created
    string    Creation time.
  servers.[N].database_limit
    integer    Number of supported databases
  servers.[N].effect
    integer    Instance result status. The value can be:
    - 1: The instance is frozen and can be released.
    - **2**: frozen and cannot be released
    - **3**: frozen and unrenewable
  servers.[N].expired
    string    Expiration time
  servers.[N].id
    string    ID
  servers.[N].keep_days
    string    Remaining period (days)
  servers.[N].name
    string    Instance alias.
  servers.[N].new_version
    string    If a value is returned, upgrade is required. If no value is returned, the value is null.
  servers.[N].port_id
    string    ID of the port to which the EIP is bound
  servers.[N].ram
    integer    Memory
  servers.[N].region
    string    Region where the instance is located.
  servers.[N].remain_days
    string    Days to expiry
  servers.[N].resource_id
    string    Resource id
  servers.[N].resource_spec_code
    string    Instance specification ID
  servers.[N].scene
    string    Scene
  servers.[N].security_group_id
    string    Security Group
  servers.[N].specification
    string    Instance Specifications
  servers.[N].status
    string    Instance status.
    - **SHUTOFF**: disabled
     - ACTIVE: running. Any operation is allowed.
     - DELETING: The instance is being deleted. No operation is allowed.
     - BUILD: The instance is being created. No operation is allowed.
     - DELETED
     - ERROR: faulty. Only deletion is allowed.
     - HAWAIT: The standby is being created. No operation is allowed.
     - FROZEN: Frozen. Only renewal, binding, and unbinding are allowed.
     - UPGRADING: The instance is being upgraded. New upgrade operations are not allowed.
  servers.[N].subnet_id
    string    Subnet ID
  servers.[N].task
    string    Task status.
     - powering-on: The instance is being started and can be bound to or unbound.
     - powering-off: The instance is being shut down and can be bound to or unbound.
     - rebooting: The instance is being restarted and can be bound to or unbound.
     - delete_wait: The instance is waiting for deletion. No operations are allowed on the cluster or the instance.
     - NO_TASK: The task is not displayed.
  servers.[N].version
    string    Current instance version
  servers.[N].vpc_id
    string    Virtual Private Cloud
  servers.[N].zone
    string    Availability zone
  total
    integer    Total number of license files
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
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
      "id": "8c53ed03-8ed7-4ff2-ad97-7b2d6d1dd364",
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
