# UpdateServiceByProperty

This API is used to update a single property of a model service. Currently, only **instance_count** (number of instances of the model service) is supported. This operation can be performed only for real-time services in the running, alarm, or abnormal state.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/services/{{service_id}}/property`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    Service ID.
  --changed_property
    required    string    body    Property name. Currently, only **instance_count** (number of instances of the model service) is supported.
  --configs.[N].changed_value
    optional    string    body    Property value. The value must be an integer. If **changed_property** is set to **instance_count**, this parameter value must be greater than or less than the number of current instances.
  --configs.[N].model_id
    optional    string    body    Model ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts UpdateServiceByProperty --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateServiceByProperty --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "changed_property": "instance_count",
    "configs": [
      {
        "changed_value": 45,
        "model_id": "eb6a4a8c-5713-4a27-b8ed-c7e694499af5"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts UpdateServiceByProperty --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  update_time
    string    Update time. This parameter is returned only when the service configuration upgrade is triggered. For example, if the **config** parameter is modified, the update result can be filtered from the service update records based on this time. This parameter is not returned when the description is modified or the service is started or stopped.
  resource_ids
    string    Updated resource IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "update_time": 1712026426703
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ModelArts.0203",
  "error_msg": "Invalid token."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
