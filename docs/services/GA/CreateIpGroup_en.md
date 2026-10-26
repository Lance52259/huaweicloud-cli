# CreateIpGroup

This API is used to create an IP address group.
This API is an asynchronous API. After you request to create an IP address group, an IP address group ID will be returned. However, the IP address group cannot be created immediately. You can call the API for querying the IP address group details to check whether the creation is complete. If the IP address group status is ACTIVE, the IP address group has been created.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/ip-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ip_group.name
    required    string    body    Specifies the name of the IP address group. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --ip_group.description
    optional    string    body    Describes the IP address group. The value can contain 0 to 255 characters and cannot contain <>.
  --ip_group.ip_list.[N].cidr
    optional    string    body    Specifies the CIDR block in the IP address group.
  --ip_group.ip_list.[N].description
    optional    string    body    Describes the CIDR block in the IP address group. The value can contain 0 to 255 characters and cannot contain <>.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA CreateIpGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CreateIpGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ip_group": {
      "description": "value",
      "ip_list": [
        {
          "cidr": "value",
          "description": "value"
        }
      ],
      "name": "value"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA CreateIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "ip_group": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "ip-group description",
    "id": "e8996cd6-28cf-4ff2-951e-fa8ac895a6cd",
    "ip_list": [
      {
        "cidr": "127.0.0.0/24",
        "created_at": "2019-01-08T01:21:37.151Z",
        "description": "cidr description"
      }
    ],
    "name": "ip-group-name",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
