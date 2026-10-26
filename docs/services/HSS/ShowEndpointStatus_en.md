# ShowEndpointStatus

This API is used to query the creation status of each server endpoint.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/host-management/vpc-endpointes/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id_list.[N]
    optional    array<string>    body    Host ID.
  --vpc_id_list.[N]
    optional    array<string>    body    VpcId
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowEndpointStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowEndpointStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "host_id_list": [
      {}
    ],
    "vpc_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowEndpointStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].public_ip.[N]
    array<string>    **Definition**
    EIP.
  data_list.[N].private_ip.[N]
    array<string>    **Definition**
    Private IP address.
  data_list.[N].status
    string    **Definition**
    Server status.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].vpc_id
    string    **Definition**
    VPC ID.
    **Range**
    The value can contain 1 to 128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "host_id": "12336789",
      "host_name": "name",
      "private_ip": [
        "1.1.1.2"
      ],
      "public_ip": [
        "1.1.1.1"
      ],
      "status": "test_status",
      "vpc_id": "789-1111111"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
