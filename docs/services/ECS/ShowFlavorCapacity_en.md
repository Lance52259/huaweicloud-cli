# ShowFlavorCapacity

Querying the Capacity of a Flavor

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/flavors/{{flavor_id}}/resources`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_id
    required    string    path    -
  --count
    optional    string    query    -
  --region_ids
    optional    string    query    -
```

## Examples

```bash
hcloud ECS ShowFlavorCapacity --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].region_id
    string    -
  resources.[N].availability_zone
    string    -
  resources.[N].prefer
    boolean    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "availability_zone": "string",
      "prefer": true,
      "region_id": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
