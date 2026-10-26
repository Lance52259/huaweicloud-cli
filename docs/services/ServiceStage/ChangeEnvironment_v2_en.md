# ChangeEnvironment

This API is used to modify environment information based on the environment ID.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cas/environments/{{environment_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --environment_id
    required    string    path    Environment ID.
  --alias
    optional    string    body    Environment alias.
  --description
    optional    string    body    Environment description.
  --name
    optional    string    body    Environment name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage ChangeEnvironment/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ChangeEnvironment/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alias": "value",
    "description": "value",
    "name": "value"
  },
  "path": {
    "environment_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage ChangeEnvironment/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
