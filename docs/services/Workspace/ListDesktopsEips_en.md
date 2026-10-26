# ListDesktopsEips

Queries EIPs bound to desktops and unbound EIPs.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/eips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --address
    optional    string    query    EIP.
  --desktop_id
    optional    string    query    Desktop ID.
  --desktop_name
    optional    string    query    Desktop name.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    Maximum number of desktops that can be returned in a pagination query. If this parameter is not specified, all records that meet the search criteria are returned.
  --offset
    optional    integer    query    Start position for pagination query. The value starts from 0.
  --state
    optional    string    query    Specifies the EIP binding status.
    - bind: indicates a bound EIP.
    - unbind: indicates an unbound EIP.
  --user_name
    optional    string    query    User to whom the desktop belongs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopsEips --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopsEips --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "desktop_id": "value",
    "desktop_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "state": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopsEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  eips.[N].id
    string    EIP ID.
  eips.[N].address
    string    EIP.
  eips.[N].bandwidth_size
    integer    Bandwidth range.
  eips.[N].eip_charge_mode
    string    **traffic** (billed by traffic) and **bandwidth** (billed by bandwidth).
  eips.[N].create_time
    string    Creation time in the yyyy-MM-ddTHH:mm:ssZ format.
  eips.[N].attached_desktop_id
    string    Specifies the ID of the bound desktop.
  eips.[N].attached_desktop_name
    string    Specifies the name of the bound desktop.
  eips.[N].enterprise_project_id
    string    Enterprise project ID.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "eips": [
    {
      "address": "string",
      "attached_desktop_id": "string",
      "attached_desktop_name": "string",
      "bandwidth_size": 2000,
      "create_time": "string",
      "eip_charge_mode": "string",
      "enterprise_project_id": "string",
      "id": "string"
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
