# CheckRomaInstanceListV2

Obtain the list of service instances that meet the search criteria.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --offset
    optional    integer    query    Offset, which is greater than or equal to **0**.
  --status
    optional    string    query    Instance status.
```

## Examples

```bash
hcloud ROMA CheckRomaInstanceListV2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].available_zone_ids.[N]
    array<string>    AZ list used for creating an instance.
  instances.[N].charge_type
    string    Billing mode of the instance.
  instances.[N].cpu_arch
    string    CPU architecture type. The options are as follows:
     - x86_64: x86 architecture
     - AArch64 Arm architecture
  instances.[N].create_time
    string    Creation time.
  instances.[N].description
    string    Instance description.
  instances.[N].enterprise_project_id
    string    ID of the enterprise project to which the gateway belongs.
  instances.[N].error_code
    string    Error code.
  instances.[N].error_msg
    string    Error message.
  instances.[N].flavor_id
    string    Instance specification ID.
  instances.[N].flavor_type
    string    Instance specification type.
  instances.[N].id
    string    Instance ID.
  instances.[N].maintain_begin
    string    O&M start time.
  instances.[N].maintain_end
    string    O&M end time.
  instances.[N].name
    string    Instance name.
  instances.[N].project_id
    string    Project ID.
  instances.[N].publicip_address
    string    EIP bound to the instance.
  instances.[N].publicip_enable
    boolean    Indicates whether to enable public network access. If the function is enabled, the publicip_id field is mandatory.
  instances.[N].publicip_id
    string    ID of the EIP bound to the instance.
  instances.[N].security_group_id
    string    Security group ID specified by the instance.
  instances.[N].status
    string    Instance running status.
  instances.[N].subnet_id
    string    VPC subnet ID specified by the instance.
  instances.[N].update_time
    string    Update time.
  instances.[N].vpc_id
    string    VPC ID specified by the instance.
  size
    integer    Number of records displayed on the current page.
  total
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "available_zone_ids": [
        "9f1c5806706d4c1fb0eb72f0a9b18c77"
      ],
      "charge_type": "prePaid",
      "cpu_arch": "x86_64",
      "create_time": "2019-12-06T06:49:04Z",
      "description": "",
      "enterprise_project_id": "0",
      "error_code": "string",
      "error_msg": "string",
      "flavor_id": "00400-30101-0--0",
      "flavor_type": "basic",
      "id": "e34610ca-0a37-4f04-8856-4101b08cc5e2",
      "maintain_begin": "22:00:00",
      "maintain_end": "02:00:00",
      "name": "roma-test",
      "project_id": "106506b9a92342df9a5025fc12351cfc",
      "publicip_address": "139.9.140.164",
      "publicip_enable": true,
      "publicip_id": "55a6ef1b-498d-42fb-bbc7-d01ba1652bfc",
      "security_group_id": "56275464-d5f1-417d-a73b-92ee479e91e2",
      "status": "RUNNING",
      "subnet_id": "8e2ee0d5-0f1d-4067-965f-caf00dd65529",
      "update_time": "2019-12-06T06:49:04Z",
      "vpc_id": "000c3783-a9c0-4ee4-ac44-93bfdfbf3340"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ROMA.00013000",
  "error_details": "some error details here",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ROMA.00012000",
  "error_details": "some error details here",
  "error_msg": "Incorrect token or token resolution failed",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00012000",
  "error_details": "some error details here",
  "error_msg": "No permissions to request this method",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00011000",
  "error_details": "some error details here",
  "error_msg": "System error",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
