# RemoveIpGroupIp

This API is used to remove CIDR blocks from an IP address group.
This is an asynchronous API. The removal is not complete even after a response is returned. You can call the API for querying the IP address group details to check whether the removal is complete. If the IP address group status is **ACTIVE**, the CIDR blocks are removed.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/ip-groups/{{ip_group_id}}/remove-ips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ip_group_id
    required    string    path    Specifies the ID of the IP address group.
  --ip_list.[N]
    required    array<string>    body    Specifies the CIDR block in the IP address group.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA RemoveIpGroupIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA RemoveIpGroupIp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ip_list": [
      {}
    ]
  },
  "path": {
    "ip_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA RemoveIpGroupIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
