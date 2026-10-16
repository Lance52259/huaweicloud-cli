# ListEffectiveComponents

Obtain the components that are using a specific secret.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/dew-secrets/{{secret_id}}/effective-components`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud CAE ListEffectiveComponents --cli-profile=profileName --project_id=value --secret_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    Resource kind.
  items.[N].id
    string    Secret ID.
  items.[N].name
    string    Secret name.
  items.[N].if_update_available
    boolean    Whether the current secret has a later version.
  items.[N].secret_status
    string    Secret status in DEW.
  items.[N].status
    string    Secret usage status in CAE.
  items.[N].version_id
    string    Current secret version number.
  items.[N].modified_time
    integer    Time when the current secret was created in DEW.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_version": "v1",
  "items": [
    {
      "id": "xxx",
      "if_update_available": true,
      "modified_time": 1706062589000,
      "name": "password",
      "secret_status": "normal",
      "status": "free",
      "version_id": "v1"
    }
  ],
  "kind": "Secret"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
