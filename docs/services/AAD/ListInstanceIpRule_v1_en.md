# ListInstanceIpRule

Querying Instance Ip Transfer Rule List

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/aad/instances/{{instance_id}}/{{ip}}/rules`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --instance_id
    required    string    path    instance id
  --ip
    required    string    path    ip
```

## Examples

```bash
hcloud AAD ListInstanceIpRule/v1 --cli-profile=profileName --instance_id=value --ip=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    the number of transfer rules
  rules.[N].rule_id
    string    transfer rule id
  rules.[N].forward_protocol
    string    forwarding protocol
  rules.[N].forward_port
    integer    forwarding port
  rules.[N].source_port
    integer    real server port
  rules.[N].lb_method
    string    LVS forwarding rule
  rules.[N].source_ip
    string    real server ip
  rules.[N].status
    integer    status 1-normal, 2-abnormal
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "forward_port": 31,
      "forward_protocol": "tcp",
      "lb_method": "rr",
      "rule_id": "81c8XXXX-XXXX-XXXX-XXXX11c9",
      "source_ip": "4.0.1.1",
      "source_port": 31,
      "status": 1
    },
    {
      "forward_port": 61,
      "forward_protocol": "tcp",
      "lb_method": "rr",
      "rule_id": "ea86XXXX-XXXX-XXXX-XXXXfa13",
      "source_ip": "6.0.1.1",
      "source_port": 61,
      "status": 1
    }
  ],
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
