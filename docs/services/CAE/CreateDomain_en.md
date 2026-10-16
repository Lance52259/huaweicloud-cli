# CreateDomain

This API is used to create a domain name.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/domains`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Environment-ID
    required    string    header    Environment ID.
    - To obtain an environment ID, see [Obtaining the Environment List](ListEnvironments.html) in CAE API Reference.
    - In the response, id under items indicates the environment ID.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    API type. Fixed value: Domain.
  --metadata.name
    required    string    body    Domain name.
```

## Examples

1. Run `hcloud CAE CreateDomain --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateDomain --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "metadata": {
      "name": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CAE CreateDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  items.[N].metadata.id
    string    Domain name ID.
  items.[N].metadata.name
    string    Domain name.
  items.[N].metadata.created_at
    string    Creation time.
  kind
    string    API type. Fixed value: Domain.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n \"api_version\": \"v1\",\n \"kind\": \"Domain\",\n \"items\": [\n  {\n   \"metadata\": {\n    \"id\": \"4475ba56-7669-4af8-8707-c9b1368c3f9c\",\n    \"name\": \"example.cn\",\n    \"created_at\": \"2022-12-30T08:33:35.140718Z\"\n   }\n  }\n ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
