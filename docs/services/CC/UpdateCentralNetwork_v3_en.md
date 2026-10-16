# UpdateCentralNetwork

This API is used to update a central network.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/gcn/central-networks/{{central_network_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
  --central_network.auto_associate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Association.
  --central_network.auto_propagate_route_enabled
    optional    boolean    body    Whether to enable Default Route Table Propagation.
  --central_network.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --central_network.name
    optional    string    body    Instance name.
  --central_network.tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --central_network.tags.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. Run `hcloud CC UpdateCentralNetwork/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateCentralNetwork/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "central_network": {
      "auto_associate_route_enabled": true,
      "auto_propagate_route_enabled": true,
      "description": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud CC UpdateCentralNetwork/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network": {
    "created_at": "2023-10-09T06:22:40.856Z",
    "description": "new description",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
    "name": "name",
    "state": "AVAILABLE",
    "updated_at": "2023-10-09T06:27:55.75Z"
  },
  "request_id": "b0f83900a5850b757cc59bf919d90947"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
