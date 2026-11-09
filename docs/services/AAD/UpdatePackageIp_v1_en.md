# UpdatePackageIp

Updating Package's Protected Ips

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/cnad/packages/{{package_id}}/protected-ips`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --package_id
    required    string    path    package id
  --protected_ip_list.[N].id
    required    string    body    the id of protected ip
  --protected_ip_list.[N].ip
    required    string    body    protected ip
  --protected_ip_list.[N].type
    required    string    body    -
  --protected_ip_list.[N].name
    optional    string    body    name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AAD UpdatePackageIp/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AAD UpdatePackageIp/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "protected_ip_list": [
      {
        "id": "0c613ff9-2b63-4aa2-9333-e03541fe0d9a",
        "ip": "1.1.1.1",
        "name": "name",
        "type": "ELB"
      }
    ]
  },
  "path": {
    "package_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AAD UpdatePackageIp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
