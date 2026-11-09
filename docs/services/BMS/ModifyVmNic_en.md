# ModifyVmNic

Modify port

- Service: BMS (BMS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/baremetalservers/nics/{{nic_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nic_id
    required    string    path    -
  --nic.device_owner
    optional    string    body    -
  --nic.ip_addresses.[N]
    optional    array<string>    body    -
  --nic.reverse_binding.[N]
    optional    array<boolean>    body    -
  --nic.subnet_id
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BMS ModifyVmNic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS ModifyVmNic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nic": {
      "device_owner": "string",
      "ip_addresses": [
        {}
      ],
      "reverse_binding": [
        {}
      ],
      "subnet_id": "string"
    }
  },
  "path": {
    "nic_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BMS ModifyVmNic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  port_id
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "port_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
