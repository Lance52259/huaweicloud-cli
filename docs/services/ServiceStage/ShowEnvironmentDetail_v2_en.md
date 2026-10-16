# ShowEnvironmentDetail

This API is used to obtain environment details based on the environment ID.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/environments/{{environment_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --environment_id
    required    string    path    Environment ID.
```

## Examples

```bash
hcloud ServiceStage ShowEnvironmentDetail/v2 --cli-profile=profileName --project_id=value --environment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alias
    string    Environment alias.
  base_resources
    array    Basic resource.
  base_resources.id
    string    Resource ID
  base_resources.name
    string    Resource name.
  base_resources.type
    string    -
  charge_mode
    string    Billing mode.
  create_time
    integer    Creation time.
  creator
    string    Creator.
  deploy_mode
    string    -
  description
    string    Environment description.
  enterprise_project_id
    string    Enterprise project ID.
  id
    string    Environment ID.
  name
    string    Environment name.
  optional_resources
    array    Optional resource.
  optional_resources.id
    string    Resource ID
  optional_resources.name
    string    Resource name.
  optional_resources.type
    string    -
  project_id
    string    Project ID.
  update_time
    integer    Update time.
  vpc_id
    string    VPC ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "base_resources": [
    {
      "id": "b6862a62-d916-11e9-bdf1-0255ac101fd9",
      "type": "cce"
    }
  ],
  "charge_mode": "provided",
  "create_time": 1571107531621,
  "deploy_mode": "container",
  "description": "environment_description",
  "enterprise_project_id": "0",
  "id": "345eae98-231e-4a23-92ef-9823c85ce356",
  "name": "environment_name",
  "optional_resources": [
    {
      "id": "default",
      "type": "cse"
    }
  ],
  "project_id": "4c5fac143bc3459fae56789ead33a78a",
  "update_time": "1571107531621\r",
  "vpc_id": "b9b8f9ad-1a2e-403d-83f1-cb71a3c06df8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
