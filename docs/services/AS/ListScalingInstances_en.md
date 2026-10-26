# ListScalingInstances

This API is used to query instances in an AS group based on search criteria. The results are displayed by page.Search criteria can be the instance lifecycle status, instance health status, instance protection status, start line number, and number of records in the AS group.If no search criteria are specified, a maximum of 20 instances in an AS group can be queried by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_group_instance/{{scaling_group_id}}/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --health_status
    optional    string    query    Specifies the instance health status.
    
    INITIALIZING: The instance is initializing.
    NORMAL: The instance is normal.
    ERROR: The instance is abnormal.
  --life_cycle_state
    optional    string    query    Specifies the instance lifecycle status in the AS group.INSERVICE: The instance is enabled.PENDING: The instance is being added to the AS group.PENDING_WAIT: The instance is waiting to be added to the AS group.REMOVING: The instance is being removed from the AS group.REMOVING_WAIT: The instance is waiting to be removed from the AS group.STANDBY: The instance is in standby state.ENTERING_STANDBY: The instance is entering the standby state.
  --limit
    optional    integer    query    Specifies the number of query records. The default value is 20. The value ranges from 0 to 100.
  --protect_from_scaling_down
    optional    string    query    Specifies the instance protection status.
    
    true: Instance protection is enabled.
    false: Instance protection is disabled.
  --start_number
    optional    integer    query    Specifies the start line number. The default value is 0. The minimum parameter value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS ListScalingInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListScalingInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  },
  "query": {
    "health_status": "value",
    "life_cycle_state": "value",
    "limit": 1,
    "protect_from_scaling_down": "value",
    "start_number": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS ListScalingInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_number
    integer    Specifies the total number of query records.
  start_number
    integer    Specifies the start line number.
  limit
    integer    Specifies the maximum number of resources to be queried.
  scaling_group_instances.[N].instance_id
    string    Specifies the instance ID.
  scaling_group_instances.[N].instance_name
    string    Specifies the instance name.
  scaling_group_instances.[N].scaling_group_id
    string    Specifies the ID of the AS group to which the instance belongs.
  scaling_group_instances.[N].scaling_group_name
    string    Specifies the name of the AS group to which the instance belongs.
    
    Supports fuzzy search.
  scaling_group_instances.[N].life_cycle_state
    string    Specifies the instance lifecycle status in the AS group.INSERVICE: The instance is enabled.PENDING: The instance is being added to the AS group.PENDING_WAIT: The instance is waiting to be added to the AS group.REMOVING: The instance is being removed from the AS group.REMOVING_WAIT: The instance is waiting to be removed from the AS group.STANDBY: The instance is in standby state.ENTERING_STANDBY: The instance is entering the standby state.
  scaling_group_instances.[N].health_status
    string    Specifies the instance health status.
    
    INITIALIZING: The instance is being initialized.
    NORMAL: The instance is functional.
    ERROR: The instance is faulty.
  scaling_group_instances.[N].scaling_configuration_name
    string    Specifies the AS configuration name.
  scaling_group_instances.[N].scaling_configuration_id
    string    Specifies the AS configuration ID.If the returned value is not empty, the instance is an ECS automatically created in a scaling action.If the returned value is empty, the instance is an ECS manually added to the AS group.
  scaling_group_instances.[N].create_time
    string    Specifies the time when the instance is added to the AS group. The time format complies with UTC.
  scaling_group_instances.[N].protect_from_scaling_down
    boolean    Specifies the instance protection status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 20,
  "scaling_group_instances": [
    {
      "create_time": "string",
      "health_status": "NORMAL",
      "instance_id": "string",
      "instance_name": "string",
      "life_cycle_state": "INSERVICE",
      "protect_from_scaling_down": true,
      "scaling_configuration_id": "string",
      "scaling_configuration_name": "string",
      "scaling_group_id": "string",
      "scaling_group_name": "string"
    }
  ],
  "start_number": 0,
  "total_number": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
