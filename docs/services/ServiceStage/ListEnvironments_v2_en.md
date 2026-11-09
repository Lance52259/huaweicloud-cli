# ListEnvironments

This API is used to obtain all created environments.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/environments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be displayed. If this parameter is specified, pagination query is performed. The value ranges from 0 to 100. If this parameter is not specified, no pagination query is performed. A maximum of 1000 records can be displayed.
  --offset
    optional    integer    query    Offset. Default value: 0.
  --order
    optional    string    query    Descending or ascending order. Default value: desc.
  --order_by
    optional    string    query    Sorting field. By default, query results are sorted by creation time. Enumerated values supported: create_time, name, and update_time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage ListEnvironments/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ListEnvironments/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage ListEnvironments/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of environments.
  environments.[N].id
    string    Environment ID.
  environments.[N].name
    string    Environment name.
  environments.[N].alias
    string    Environment alias.
  environments.[N].description
    string    Environment description.
  environments.[N].project_id
    string    Project ID.
  environments.[N].enterprise_project_id
    string    Enterprise project ID.
  environments.[N].charge_mode
    string    Billing mode.
  environments.[N].deploy_mode
    string    -
  environments.[N].vpc_id
    string    VPC ID.
  environments.[N].base_resources.[N].id
    string    Resource ID
  environments.[N].base_resources.[N].name
    string    Resource name.
  environments.[N].base_resources.[N].type
    string    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
  environments.[N].optional_resources.[N].id
    string    Resource ID
  environments.[N].optional_resources.[N].name
    string    Resource name.
  environments.[N].optional_resources.[N].type
    string    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
  environments.[N].creator
    string    Creator.
  environments.[N].create_time
    integer    Creation time.
  environments.[N].update_time
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "environments": [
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
  ]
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
