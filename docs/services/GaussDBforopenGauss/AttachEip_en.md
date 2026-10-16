# AttachEip

This API is used to bind an EIP to an instance node or unbind an EIP from an instance node.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/public-ip`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --node_id
    required    string    path    **Definition**:
    Node ID. Obtain the node ID by referring to [Querying the Components of a DB Instance](#EN-US_TOPIC_0000001977546474).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --action
    required    string    body    **Definition**:
    DR action.
    **Constraints**:
    N/A
    **Range**:
    dr_stream_switchover_to_postcheck: Check after a primary/standby switchover in streaming DR  dr_stream_switchover_auto_recovery: Processing after a primary/standby switchover in streaming DR  dr_stream_switchover_auto_recovery_result: Post-processing result of a primary/standby switchover in streaming DR  dr_stream_switchover: Primary/Standby switchover in streaming DR started  dr_stream_switchover_result: Primary/Standby switchover in streaming DR completed  dr_stream_failover: Standby instance promotion in streaming DR started  dr_stream_failover_result: Standby instance promotion in streaming DR completed  dr_stream_restore: Streaming DR relationship re-establishment started  dr_stream_restore_result: Streaming DR relationship re-establishment completed
    **Default Value**:
    N/A
  --public_ip
    required    string    body    **Definition**:
    EIP that has been bound. For distributed instances, this parameter is valid only for CNs. For centralized instances, this parameter is valid for all nodes. The parameter value is returned after an ECS is created and an EIP is bound to a DB instance.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --public_ip_id
    required    string    body    **Definition**:
    EIP ID.  Obtain the value of the response parameter id by referring to [Querying EIPs](https://support.huaweicloud.com/intl/en-us/api-eip/eip_api_0003.html).
    **Constraints**:
    N/A
    **Range**:
    The value is in UUID format.
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss AttachEip --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss AttachEip --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "public_ip": "value",
    "public_ip_id": "value"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss AttachEip --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    ID of the job for creating an instance.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "08fd4e5cca80d31c2fc7c014232b2611"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
