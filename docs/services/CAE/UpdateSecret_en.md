# UpdateSecret

Modify the version of a secret registered with DEW.

- Service: CAE (CAE)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cae/dew-secrets/{{secret_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --secret_id
    required    string    path    Secret ID.
  --api_version
    required    string    body    API version. Fixed value: v1.
  --kind
    required    string    body    Resource kind.
  --spec.name
    required    string    body    Secret name.
  --spec.version_id
    required    string    body    Current secret version number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE UpdateSecret --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE UpdateSecret --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "string",
    "kind": "Secret",
    "spec": {
      "name": "password",
      "version_id": "v1"
    }
  },
  "path": {
    "project_id": "value",
    "secret_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE UpdateSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    Resource kind.
  spec.id
    string    Secret ID.
  spec.name
    string    Secret name.
  spec.if_update_available
    boolean    Whether the current secret has a later version.
  spec.secret_status
    string    Secret status in DEW.
  spec.status
    string    Secret usage status in CAE.
  spec.version_id
    string    Current secret version number.
  spec.modified_time
    integer    Time when the current secret was created in DEW.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_version": "v1",
  "kind": "Secret",
  "spec": {
    "id": "xxx",
    "if_update_available": true,
    "modified_time": 1706062589000,
    "name": "password",
    "secret_status": "normal",
    "status": "free",
    "version_id": "v1"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
