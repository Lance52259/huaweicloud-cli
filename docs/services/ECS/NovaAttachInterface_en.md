# NovaAttachInterface

This API is used to add a NIC to an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v2.1/{{project_id}}/servers/{{server_id}}/os-interface`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --interfaceAttachment.fixed_ips.[N].ip_address
    optional    string    body    Specifies the IP address.
  --interfaceAttachment.net_id
    optional    string    body    Specifies the network ID. Either port_id or net_id is used each time.
  --interfaceAttachment.port_id
    optional    string    body    Specifies the port ID. Either port_id or net_id is used each time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaAttachInterface --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaAttachInterface --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "interfaceAttachment": {
      "fixed_ips": [
        {
          "ip_address": "192.168.1.3"
        }
      ],
      "net_id": "3cb9bc59-5699-4588-a4b1-b87f96708bc6",
      "port_id": "ce531f90-199f-48c0-816c-13e38010b442"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaAttachInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  interfaceAttachment.fixed_ips.[N].ip_address
    string    Specifies the NIC IP address.
  interfaceAttachment.fixed_ips.[N].subnet_id
    string    Specifies the ID of the subnet used by the NIC.
  interfaceAttachment.mac_addr
    string    Specifies the MAC address.
  interfaceAttachment.net_id
    string    Specifies the network ID.
  interfaceAttachment.port_id
    string    Specifies the port ID.
  interfaceAttachment.port_state
    string    Specifies the port state.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interfaceAttachment": {
    "fixed_ips": [
      {
        "ip_address": "10.0.1.11",
        "subnet_id": "d9cfef77-0151-4c2a-9ed5-d951ada8adf3"
      }
    ],
    "mac_addr": "fa:16:3e:63:75:b2",
    "net_id": "0dc714fa-9022-4a03-bb22-9821a396bb9d",
    "port_id": " ce531f90-199f-48c0-816c-13e38010b442",
    "port_state": "DOWN"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
