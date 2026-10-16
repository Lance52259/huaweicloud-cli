# ListInstance

Querying Instance List

- Service: AAD (AAD)
- API Version: v1
- Request: `GET /v1/aad/instances`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud AAD ListInstance/v1 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    the number of instances
  items.[N].instance_id
    string    instance id
  items.[N].instance_name
    string    instance name
  items.[N].ips.[N].ip_id
    string    ip id
  items.[N].ips.[N].ip
    string    ip
  items.[N].ips.[N].basic_bandwidth
    integer    basic bandwidth
  items.[N].ips.[N].elastic_bandwidth
    integer    elastic bandwidth
  items.[N].ips.[N].ip_status
    integer    ip status
  items.[N].expire_time
    integer    expire time
  items.[N].service_bandwidth
    integer    service bandwidth
  items.[N].instance_status
    integer    instance status
  items.[N].enterprise_project_id
    string    enterprise project id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "enterprise_project_id": "0",
      "expire_time": 1675926787000,
      "instance_id": "74acXXXX-XXXX-XXXX-XXXX-XXXXd012",
      "instance_name": "example 1",
      "instance_status": 0,
      "ips": [
        {
          "basic_bandwidth": 10,
          "elastic_bandwidth": 20,
          "ip": "103.239.246.6",
          "ip_id": "4f1XXXX-XXXX-XXXX-XXXX-XXXXd4b1",
          "ip_status": 0
        }
      ],
      "service_bandwidth": 0
    },
    {
      "enterprise_project_id": "0",
      "expire_time": 1674909266000,
      "instance_id": "6a7fXXXX-XXXX-XXXX-XXXX-XXXXd4a6",
      "instance_name": "example 2",
      "instance_status": 0,
      "ips": [
        {
          "basic_bandwidth": 20,
          "elastic_bandwidth": 30,
          "ip": "103.239.246.156",
          "ip_id": "d6f9XXXX-XXXX-XXXX-XXXX-XXXXd4b1",
          "ip_status": 0
        }
      ],
      "service_bandwidth": 0
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
