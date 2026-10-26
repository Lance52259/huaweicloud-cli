# ListPorts

Queries ports.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ip_address
    optional    string    query    IP address.
  --is_used
    optional    boolean    query    Whether to use or not.
  --limit
    optional    integer    query    Specifies the number of records displayed on each page. The value ranges from 1 to 2,000. Default value: **2,000**.
  --marker
    optional    string    query    Resource ID at the beginning for pagination query.
  --subnet_id
    optional    string    query    Subnet ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListPorts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListPorts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ip_address": "value",
    "is_used": true,
    "limit": 1,
    "marker": "value",
    "subnet_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListPorts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ports.[N].id
    string    Port ID that uniquely identifies the port.
  ports.[N].status
    string    Private IP address status.
  ports.[N].network_id
    string    ID of the network where the port is.
  ports.[N].device_id
    string    ID of the device to which the port belongs.
  ports.[N].fixed_ips.[N].subnet_id
    string    Subnet ID.
  ports.[N].fixed_ips.[N].ip_address
    string    Port IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ports": [
    {
      "fixed_ips": [
        {
          "ip_address": "string",
          "subnet_id": "string"
        }
      ],
      "id": "string",
      "network_id": "string",
      "status": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
