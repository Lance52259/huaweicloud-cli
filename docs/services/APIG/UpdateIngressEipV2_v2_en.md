# UpdateIngressEipV2

This API is used to update the public inbound access bandwidth of a gateway that uses ELB for load balancing.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/ingress-eip`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --bandwidth_charging_mode
    optional    string    body    Billing type of the public inbound access bandwidth.
    - bandwidth: billed by bandwidth
    - [traffic: billed by traffic](tag:hws_test)
  --bandwidth_size
    optional    integer    body    Public inbound access bandwidth.
    
    Unit: Mbit/s
```

## Examples

```bash
hcloud APIG UpdateIngressEipV2/v2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "instance_id": "6a7d71827fd54572b1f31aa9548fcc81",
  "job_id": "JOB-a7c1241c33334490a3fdcd11102bcbda",
  "message": "JOB_ASSIGNED_FOR_UPDATE_0077I:The job JOB-a7c1241c33334490a3fdcd11102bcbda is assigned to the instance 6a7d71827fd54572b1f31aa9548fcc81 for running updating"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIC.9211",
  "error_msg": "update bandwidth size failed"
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
### Error response example (HTTP 404)

```json
{
  "error_code": "APIC.7302",
  "error_msg": "Instance not found"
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
