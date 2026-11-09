# ListEnvironments

Obtains the environment parameter list of CloudTest.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /v1/projects/{{project_id}}/environments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of items displayed on each page. A maximum of 200 items are supported.
  --offset
    required    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud Cloudtest ListEnvironments --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  environments.[N].environment_id
    string    Environment ID
  environments.[N].environment_name
    string    Environment name
  environments.[N].environment_description
    string    Environment description
  environments.[N].is_default
    boolean    Whether the environment is default
  offset
    integer    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  limit
    integer    Number of items displayed on each page. A maximum of 200 items are supported.
  total_count
    integer    Total number of environments
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"environments\": [\n    {\n      \"environment_id\": \"ff4893796ee1a8aa009ff3a470de55d8\",\n      \"environment_name\": \"Default environment\",\n      \"environment_description\": \"Default environment\",\n      \"is_default\": true\n    }\n  ],\n  \"offset\": 0,\n  \"limit\": 1,\n  \"total_count\": 50\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APITEST.00000001",
  "error_msg": "Error message returned"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
