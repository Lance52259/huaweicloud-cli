# ListInstancesV2

This API is used to query dedicated gateways.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    string    query    Gateway ID.
  --instance_name
    optional    string    query    Gateway name.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --status
    optional    string    query    Gateway status.
    - Creating
    - CreateSuccess
    - CreateFail
    - Initing
    - Registering
    - Running
    - InitingFailed
    - RegisterFailed
    - Installing
    - InstallFailed
    - Updating
    - UpdateFailed
    - Rollbacking
    - RollbackSuccess
    - RollbackFailed
    - Deleting
    - DeleteFailed
    - Unregistering
    - UnRegisterFailed
    - CreateTimeout
    - InitTimeout
    - RegisterTimeout
    - InstallTimeout
    - UpdateTimeout
    - RollbackTimeout
    - DeleteTimeout
    - UnregisterTimeout
    - Starting
    - Freezing
    - Frozen
    - Restarting
    - RestartFail
    - Unhealthy
    - RestartTimeout
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListInstancesV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListInstancesV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListInstancesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  instances.[N].cbc_metadata
    string    [Yearly/Monthly order ID.](tag:hws,ctc)[This parameter is not used currently.](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  instances.[N].cbc_operation_locks.[N].lock_scene
    string    Restriction scenarios:
    - TO_PERIOD_LOCK: [Changing the billing mode from pay-per-use to yearly/monthly. In this scenario, deleting resources, changing specifications, and changing from pay-per-use to yearly/monthly are not allowed](tag:hws,ctc)[This parameter is not supported currently.](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
    - SPEC_CHG_LOCK: [Changing specifications of the yearly/monthly billing mode. In this scenario, deleting resources and changing specifications are not allowed.](tag:hws,ctc)[This parameter is not supported currently.](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  instances.[N].cbc_operation_locks.[N].lock_source_id
    string    ID of the object that initiates the restriction
  instances.[N].charging_mode
    integer    Billing mode of the gateway.
    - 0: pay-per-use
    - 1: [yearly/monthly](tag:hws,ctc)[This parameter is not used currently.](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  instances.[N].create_time
    integer    Time when the gateway is created. The time is in the Unix timestamp format.
  instances.[N].eip_address
    string    EIP bound to the gateway.
  instances.[N].enterprise_project_id
    string    Enterprise project ID. This parameter is required for an enterprise account.
  instances.[N].id
    string    Gateway ID.
  instances.[N].instance_name
    string    Gateway name.
  instances.[N].instance_status
    integer    Instance status ID:
    - 1: Creating
    - 2: Created successfully
    - 3: Creation failed
    - 4: Initializing
    - 5: Registering
    - 6: Running
    - 7: Initialization failed
    - 8: Registration failed
    - 10: Installing
    - 11: Installation failed
    - 12: Upgrading
    - 13: Upgrade failed
    - 20: Rolling back
    - 21: Rolled back
    - 22: Rollback failed
    - 23: Deleting
    - 24: Deletion failed
    - 25: Deregistering
    - 26: Deregistration failed
    - 27: Creation timed out
    - 28: Initialization timed out
    - 29: Registration timed out
    - 30: Installation timed out
    - 31: Upgrade timed out
    - 32: Rollback timed out
    - 33: Deletion timed out
    - 34: Deregistration timed out
    - 35: Starting
    - 36: Freezing
    - 37: Frozen
    - 38: Restarting
    - 39: Restart failed
    - 40: Abnormal
    - 41: Restart timed out
    - 42: Changing specification
    - 43: Specification change failed
    - 44: Specification change timed out
  instances.[N].loadbalancer_provider
    string    Type of the load balancer used by the gateway.
    - LVS
    - ELB (available only in certain regions)
  instances.[N].project_id
    string    ID of the tenant to which the gateway belongs.
  instances.[N].spec
    string    Gateway edition.
    - BASIC
    - PROFESSIONAL
    - ENTERPRISE
    - PLATINUM
    - BASIC_IPV6
    - PROFESSIONAL_IPV6
    - ENTERPRISE_IPV6
    - PLATINUM_IPV6
  instances.[N].status
    string    Instance status:
    - Creating: The instance is being created.
    - CreateSuccess: The instance is created successfully.
    - CreateFail: The instance fails to be created.
    - Initing: The instance is being initialized.
    - Registering: The instance is being registered.
    - Running: The instance is running.
    - InitingFailed: The instance fails to be initialized.
    - RegisterFailed: The instance fails to be registered.
    - Installing: The instance is being installed.
    - InstallFailed: The instance fails to be installed.
    - Updating: The instance is being upgraded.
    - UpdateFailed: The instance fails to be upgraded.
    - Rollbacking: The instance is being rolled back.
    - RollbackSuccess: The instance is rolled back successfully.
    - RollbackFailed: The instance fails to be rolled back.
    - Deleting: The instance is being deleted.
    - DeleteFailed: The instance fails to be deleted.
    - Unregistering: The instance is being deregistered.
    - UnRegisterFailed: The instance fails to be deregistered.
    - CreateTimeout: Creation of the instance times out.
    - InitTimeout: Initialization of the instance times out.
    - RegisterTimeout: Registration of the instance times out.
    - InstallTimeout: Installation of the instance times out.
    - UpdateTimeout: Upgrading of the instance times out.
    - RollbackTimeout: Rollback of the instance times out.
    - DeleteTimeout: Deletion of the instance times out.
    - UnregisterTimeout: Deregistration of the instance times out.
    - Starting: The instance is being started.
    - Freezing: The instance is being frozen.
    - Frozen: The instance is frozen.
    - Restarting: The instance is being restarted.
    - RestartFail: The instance fails to be restarted.
    - Unhealthy: The instance is abnormal.
    - RestartTimeout: Restart of the instance times out.
    - Resizing: The instance specification is changing.
    - ResizeFailed: The instance specification fails to be changed.
    - ResizeTimeout: The instance specification change times out.
  instances.[N].type
    string    Gateway type.
    
    The default value is apig.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "cbc_metadata": "CS2006301043A28NF:00301-734023-0--0",
      "charging_mode": 1,
      "create_time": 1585302825070,
      "eip_address": "xxx.xxx.xxx.xxx",
      "enterprise_project_id": "0",
      "id": "eddc4d25480b4cd6b512f270a1b8b341",
      "instance_name": "apig-Enterprise_Project_Pay-per-Use",
      "instance_status": 6,
      "project_id": "73d69ae0cfcf460190522d06b60f05ad",
      "spec": "PROFESSIONAL",
      "status": "Running",
      "type": "apig"
    },
    {
      "cbc_operation_locks": [
        {
          "lock_scene": "TO_PERIOD_LOCK",
          "lock_source_id": "CxxxxxxxxxxxM"
        }
      ],
      "charging_mode": 0,
      "create_time": 1594370987422,
      "eip_address": "xxx.xxx.xxx.xxx",
      "enterprise_project_id": "0",
      "id": "2e2d613c64094a4a94ad38e7ca30adee",
      "instance_name": "apig-autotest-apitest-nodelete",
      "instance_status": 6,
      "project_id": "73d69ae0cfcf460190522d06b60f05ad",
      "spec": "PROFESSIONAL",
      "status": "Running",
      "type": "apig"
    }
  ],
  "size": 2,
  "total": 2
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
