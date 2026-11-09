# CreateEnvironment

An environment is a collection of compute, storage, and network resources used for deploying and running an application. ServiceStage enables you to add multiple Elastic Load Balance (ELB), Relational Database Service (RDS), and Distributed Cache Service (DCS) instances to Cloud Container Engine (CCE) clusters in the same Virtual Private Cloud (VPC) to set up an environment, such as the development environment, test environment, production-like environment, and production environment. Networks in an environment can communicate with each other. You can manage resources and deploy services by environment, simplifying infrastructure O&M.Repository type This API is used to create an environment.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `POST /v2/{{project_id}}/cas/environments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --base_resources.[N].id
    required    string    body    Resource ID
  --base_resources.[N].type
    required    string    body    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
  --deploy_mode
    required    string    body    -
  --name
    required    string    body    Environment name.
  --vpc_id
    required    string    body    VPC ID.
  --alias
    optional    string    body    Environment alias.
  --base_resources.[N].name
    optional    string    body    Resource name.
  --charge_mode
    optional    string    body    Billing mode. Value: provided, on_demanded, or monthly. Default: provided, indicating that provided resources are used and no fees are charged.
  --description
    optional    string    body    Environment description.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --optional_resources.[N].id
    optional    string    body    Resource ID
  --optional_resources.[N].name
    optional    string    body    Resource name.
  --optional_resources.[N].type
    optional    string    body    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage CreateEnvironment/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage CreateEnvironment/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alias": "string",
    "base_resources": [
      {
        "id": "string",
        "name": "string",
        "type": "security_group"
      }
    ],
    "charge_mode": "provided",
    "deploy_mode": "string",
    "description": "string",
    "enterprise_project_id": "string",
    "name": "string",
    "optional_resources": [
      {
        "id": "string",
        "name": "string",
        "type": "security_group"
      }
    ],
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage CreateEnvironment/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Environment ID.
  name
    string    Environment name.
  alias
    string    Environment alias.
  description
    string    Environment description.
  project_id
    string    Project ID.
  enterprise_project_id
    string    Enterprise project ID.
  charge_mode
    string    Billing mode.
  deploy_mode
    string    -
  vpc_id
    string    VPC ID.
  base_resources.[N].id
    string    Resource ID
  base_resources.[N].name
    string    Resource name.
  base_resources.[N].type
    string    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
  optional_resources.[N].id
    string    Resource ID
  optional_resources.[N].name
    string    Resource name.
  optional_resources.[N].type
    string    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
  creator
    string    Creator.
  create_time
    integer    Creation time.
  update_time
    integer    Update time.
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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
