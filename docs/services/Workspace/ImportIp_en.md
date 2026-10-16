# ImportIp

Imports an IP address list in Excel format.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/ip/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --file
    optional    file    formData    The imported user file.
```

## Examples

1. Run `hcloud Workspace ImportIp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ImportIp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud Workspace ImportIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
