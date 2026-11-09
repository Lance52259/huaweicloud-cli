# BatchCreateInstanceIpRule

Batch Creating Instance Ip Transfer Rules

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/aad/instances/{{instance_id}}/{{ip}}/rules/batch-create`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --instance_id
    required    string    path    instance id
  --ip
    required    string    path    ip
  --rules.[N].forward_port
    optional    integer    body    forwarding port
  --rules.[N].forward_protocol
    optional    string    body    forwarding protocol
  --rules.[N].source_ip
    optional    string    body    real server ip
  --rules.[N].source_port
    optional    integer    body    real server port
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AAD BatchCreateInstanceIpRule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD BatchCreateInstanceIpRule/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rules": [
      {
        "forward_port": "8888",
        "forward_protocol": "tcp",
        "source_ip": "1.1.1.1,2.2.2.2",
        "source_port": "8888"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "ip": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AAD BatchCreateInstanceIpRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success_num
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
