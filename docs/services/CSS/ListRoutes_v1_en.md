# ListRoutes

This interface is used to obtain cluster routing information.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/route`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID to be operated on.
```

## Examples

```bash
hcloud CSS ListRoutes/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  routeResps.[N].ipAddress
    string    IP address.
  routeResps.[N].ipNetMask
    string    Subnet mask.
  routeResps.[N].updateAt
    string    Update time.
  totalSize
    integer    Total number of routes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "routeResps": [
    {
      "ipAddress": "1.2.3.65",
      "ipNetMask": "255.255.255.255",
      "updateAt": "2023-07-17T08:09:20"
    },
    {
      "ipAddress": "1.1.1.1",
      "ipNetMask": "255.255.255.255",
      "updateAt": "2023-07-17T08:08:50"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
