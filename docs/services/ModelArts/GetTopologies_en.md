# GetTopologies

This API is used to obtain the Top-of-Rack (Tor) switch information of a specified instance. It is used when you need to know the Tor switch connected to an instance for network configuration. Before using this API, ensure that you have logged in to the system and have the permission to query the Tor information of an instance, and the specified instance exists. After the query, the API returns the Tor information of the specified instance. If you do not have the operation permission, the specified instance does not exist, or the instance is not connected to the Tor switch, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/instance-physical-topologies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    **Definition**: Lite Server instance ID.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Range**: N/A
    **Default Value**: N/A
  --resource_id
    optional    string    query    **Definition**: Resource ID of the Lite Server instance.
    **Constraints**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts GetTopologies --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].resource_id
    string    **Definition**: Lite Server instance resource ID.
    **Range**: 8 to 36 characters.
  servers.[N].network_nodes.[N]
    array<string>    **Definition**: TOR information.
    **Range**: Multiple IP addresses in IPv4 format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    {
      "network_nodes": [
        "11.172.213.11",
        "11.172.213.12"
      ],
      "resource_id": "3efd3a22-41da-41c3-970d-5b670909acd1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
