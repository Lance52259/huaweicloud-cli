# ListFlavors

This API is used to query the flavor list of a microservice engine.

- Service: CSE (CSE)
- API Version: v1
- Request: `GET /v2/{{project_id}}/enginemgr/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --spec_type
    optional    string    query    Deployment type of a microservice engine. To query a microservice engine, set this parameter to CSE2.
```

## Examples

```bash
hcloud CSE ListFlavors --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of flavors of a microservice engine.
  data.[N].flavor
    string    Flavor of a microservice engine.
  data.[N].description
    string    Flavor description of a microservice engine.
  data.[N].spec.availableCpuMemory
    string    Specifies the CPU and memory specifications.
  data.[N].spec.linear
    string    Whether it is a linear specification.
  data.[N].spec.availablePrefix
    string    Prefix of the available node specification type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "description": "string",
      "flavor": "cse.s1.small2"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
