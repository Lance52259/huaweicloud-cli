# ImportIp

Imports an IP address list in Excel format.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/ip/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file
    optional    file    formData    The imported user file.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ImportIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ImportIp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ImportIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ip_list.[N].number
    string    No.
  ip_list.[N].ip_address
    string    IP address.
  ip_list.[N].subnet_mask
    string    Subnet mask.
  ip_list.[N].error_code
    string    Error code.
  failed_ip_list.[N].number
    string    No.
  failed_ip_list.[N].ip_address
    string    IP address.
  failed_ip_list.[N].subnet_mask
    string    Subnet mask.
  failed_ip_list.[N].error_code
    string    Error code.
  failed_code
    string    Error code.
  failed_message
    string    Error code.
  total_count
    integer    Number of IP address lists.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ip_list": [
    {
      "ip_address": "192.0.0.1",
      "number": "1",
      "subnet_mask": "255.255.255.255"
    },
    {
      "ip_address": "192.0.0.2",
      "number": "2",
      "subnet_mask": "255.255.255.255"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
