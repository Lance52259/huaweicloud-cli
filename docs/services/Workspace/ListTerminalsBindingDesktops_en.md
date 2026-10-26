# ListTerminalsBindingDesktops

Queries the configuration list of terminal-desktop binding.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/terminals/binding-desktops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Quantity.
  --offset
    required    integer    query    Start number.
  --computer_name
    optional    string    query    Desktop name.
  --computer_names
    optional    array<string>    query    List of desktop names.
  --count_only
    optional    boolean    query    Whether to query only the total number of results.
  --mac
    optional    string    query    MAC address.
  --mac_list
    optional    array<string>    query    List of MAC addresses.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListTerminalsBindingDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListTerminalsBindingDesktops --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "computer_names": [
      "value1"
    ],
    "count_only": true,
    "limit": 1,
    "mac": "value",
    "mac_list": [
      "value1"
    ],
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListTerminalsBindingDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bind_list.[N].id
    string    ID of the MAC address binding policy.
  bind_list.[N].mac
    string    MAC address of the terminal.
  bind_list.[N].desktop_name
    string    VM name.
  bind_list.[N].description
    string    Description.
  total_num
    integer    Total number of returned results.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bind_list": [
    {
      "description": "test",
      "desktop_name": "test01",
      "id": "8ac225c2781edb0d01781edde3f4xxxx",
      "mac": "AA-BB-CC-DD-EE-FF"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
