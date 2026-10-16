# ListDbEncryptInstances

Listing Database Encryption Instances

- Service: DBSS (DBSS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/db-encrypt/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DBSS ListDbEncryptInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  clusters.[N].activate_info.dsc_proxy_domain_name
    string    Proxy Domain Name
  clusters.[N].activate_info.dsc_proxy_ip
    string    Proxy IP Address
  clusters.[N].activate_info.dsc_proxy_port
    integer    Proxy Port
  clusters.[N].activate_info.master_node_id
    string    Master Node ID
  clusters.[N].activate_info.slave_node_id
    string    Standby Node ID
  clusters.[N].charge_model
    string    Billing mode. The options are as follows:
    - Period: yearly/monthly
    - Demand: on-demand
  clusters.[N].comment
    string    Remarks.
  clusters.[N].created
    integer    Creation time.
  clusters.[N].deploy_mode
    string    Deployment mode:
    - CLOUD: on the cloud
    - OUTSIDE: outside the cloud
  clusters.[N].detail.server.[N].connect_ip
    string    Connection IP address.
  clusters.[N].detail.server.[N].cpu
    string    CPUs
  clusters.[N].detail.server.[N].created
    string    Creation time.
  clusters.[N].detail.server.[N].description
    string    Description
  clusters.[N].detail.server.[N].effect
    integer    Instance frozen status. The value can be:
    - 1: frozen and can be released (default)
    - 2: frozen and cannot be released
    - 3: Frozen accounts cannot be renewed.
  clusters.[N].detail.server.[N].instance_id
    string    Instance ID
  clusters.[N].detail.server.[N].is_active
    integer    Indicates whether an instance is a primary or standby instance in HA mode. The options are as follows:
    - 0: active node
    - 1: standby node
  clusters.[N].detail.server.[N].name
    string    Instance name
  clusters.[N].detail.server.[N].ram
    string    Memory Size
  clusters.[N].detail.server.[N].region
    string    Region
  clusters.[N].detail.server.[N].resource_spec_code
    string    Instance specification code
  clusters.[N].detail.server.[N].scene
    string    Frozen scenario - POLICE: frozen by the public security department - ILLEGAL: frozen due to violation - VERIFY: frozen due to non-real-name authentication - PARTNER: frozen due to partners - ARREAR: frozen due to common reasons
  clusters.[N].detail.server.[N].security_group_id
    string    Security group ID.
  clusters.[N].detail.server.[N].specification
    string    Resource specification type code.
  clusters.[N].detail.server.[N].status
    string    Instance Status
  clusters.[N].detail.server.[N].subnet_id
    string    Subnet ID
  clusters.[N].detail.server.[N].task_status
    string    Instance processing status
  clusters.[N].detail.server.[N].update_status
    string    Upgrade status
    - SUCCESS: success
    - FAILED: failed
    - **UPGRADING**: The instance is being upgraded.
  clusters.[N].detail.server.[N].version
    string    Version
  clusters.[N].detail.server.[N].vpc_id
    string    VPC ID
  clusters.[N].detail.server.[N].zone
    string    Region
  clusters.[N].detail.server.[N].server_id
    string    Server ID
  clusters.[N].detail.total
    integer    Quantity
  clusters.[N].enterprise_project_id
    string    Enterprise project ID
  clusters.[N].expired
    integer    Expiration time
  clusters.[N].float_ip
    string    Floating IP Address
  clusters.[N].instance_id
    string    Instance ID
  clusters.[N].is_active_standby
    boolean    Whether to activate the standby
  clusters.[N].keep_days
    string    Days
  clusters.[N].name
    string    Instance name
  clusters.[N].new_version
    string    Latest Version
  clusters.[N].public_ip
    string    Public IP address
  clusters.[N].remain_days
    string    Remaining period (days)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "clusters": [
    {
      "activate_info": null,
      "charge_model": "Period",
      "comment": null,
      "created": 1755487577000,
      "deploy_mode": "CLOUD",
      "detail": {
        "server": [
          {
            "connect_ip": "10.0.245.7",
            "cpu": "8",
            "created": "2025-08-18 11:19:00",
            "description": null,
            "effect": null,
            "instance_id": "2d4a65d9c549dfbc1b5fa20bdb4f2aae",
            "is_active": 1,
            "name": "DBSS-Gujiami815-HA-2",
            "ram": "16384",
            "region": "cn-north-7",
            "resource_spec_code": "dbss.encrypt.high",
            "scene": null,
            "security_group_id": "9e033f2d-04a5-4bdc-858e-17e31599d052",
            "server_id": "c4a7e5cf-3f2f-4fe3-9d1e-c022d3f54b9c",
            "specification": "dbss.encrypt.high",
            "status": "ACTIVE",
            "subnet_id": "cbed162e-045a-4afd-aa2b-0da11219989c",
            "task_status": "NO_TASK",
            "update_status": null,
            "version": null,
            "vpc_id": "21f3dac4-f460-4173-ba5e-cb7a0d528605",
            "zone": "cn-north-7c"
          },
          {
            "connect_ip": "10.0.65.132",
            "cpu": "8",
            "created": "2025-08-18 11:19:00",
            "description": null,
            "effect": null,
            "instance_id": "2d4a65d9c549dfbc1b5fa20bdb4f2aae",
            "is_active": 0,
            "name": "DBSS-Gujiami815-HA-1",
            "ram": "16384",
            "region": "cn-north-7",
            "resource_spec_code": "dbss.encrypt.high",
            "scene": null,
            "security_group_id": "9e033f2d-04a5-4bdc-858e-17e31599d052",
            "server_id": "b5fdb858-b26d-4250-8c20-1ecc48d20a93",
            "specification": "dbss.encrypt.high",
            "status": "ACTIVE",
            "subnet_id": "cbed162e-045a-4afd-aa2b-0da11219989c",
            "task_status": "NO_TASK",
            "update_status": null,
            "version": null,
            "vpc_id": "21f3dac4-f460-4173-ba5e-cb7a0d528605",
            "zone": "cn-north-7c"
          }
        ],
        "total": 2
      },
      "enterprise_project_id": "0",
      "expired": 1758182399000,
      "float_ip": "10.0.52.243",
      "instance_id": "2d4a65d9c549dfbc1b5fa20bdb4f2aae",
      "is_active_standby": true,
      "keep_days": "26",
      "name": "DBSS-Gujiami815",
      "new_version": null,
      "public_ip": "100.95.153.102",
      "remain_days": "24"
    }
  ]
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
### Error response example (HTTP 401)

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
