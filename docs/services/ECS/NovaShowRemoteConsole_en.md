# NovaShowRemoteConsole

This API is used to obtain the address for remotely logging in to an ECS using VNC.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v2.1/{{project_id}}/servers/{{server_id}}/remote-consoles`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server_id
    required    string    path    Specifies the ECS ID.
  --remote_console.protocol
    required    string    body    Specifies a remote login protocol. Set it to vnc.
  --remote_console.type
    required    string    body    Specifies a remote login mode. Set it to novnc.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaShowRemoteConsole --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaShowRemoteConsole --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "remote_console": {
      "protocol": "value",
      "type": "value"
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
hcloud ECS NovaShowRemoteConsole --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  remote_console.url
    string    Specifies a remote login URL.
    
    The URL is valid for 10 minutes. Obtain a new one after expiration.
  remote_console.type
    string    Specifies a remote login mode.
  remote_console.protocol
    string    Specifies a remote login protocol.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "remote_console": {
    "protocol": "vnc",
    "type": "novnc",
    "url": "https://nova-novncproxy.az21.dc1.domainname.com:8002/vnc.auto.html?token=80fa7c8d-37fe-451e-8b08-bfbd9fb6a4df\u0026lang=EN"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
