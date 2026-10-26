# ShowClientNetwork

Querying the configuration of Cross-CIDR Access for a Replica Set.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/client-network`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
```

## Examples

```bash
hcloud DDS ShowClientNetwork --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    DB instance ID.
  client_network_ranges.[N]
    array<string>    CIDR block where the client is located.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "client_network_ranges": [
    "173.12.10.0/9",
    "132.22.1.1/10"
  ],
  "instance_id": "f400017ff2184ee1bad45f3f247f4936in02"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
