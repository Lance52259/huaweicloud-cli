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
