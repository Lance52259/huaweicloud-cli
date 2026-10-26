# SetAutoEnlargePolicy

This API is used to configure autoscaling for a DB instance. You will be billed for the autoscaled storage.
If available storage drops to a specified threshold or 10 GB, your storage will auto scale by 15% (in increments of 10 GB) of your allocated storage.
Autoscaling up the storage of a read replica does not affect that of the primary instance. 
New storage space of the read replica after autoscaling must be greater than or equal to that of the primary instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/disk-auto-expansion`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --switch_option
    required    boolean    body    Whether autoscaling is enabled.
     - true: Enabled.
     - false: Disabled.
  --limit_size
    optional    integer    body    Upper limit for autoscaling, in GB. This parameter is mandatory when switch_option is set to true.
    The value ranges from 40 GB to 4,000 GB and must be no less than the current storage of the instance.
    This parameter is mandatory when switch_option is set to true.
  --step_percent
    optional    integer    body    The percentage step size of each step autoscaling.
    The value ranges from 5% to 50%
    This parameter is mandatory when enabling the custom step size function.
  --trigger_threshold
    optional    integer    body    Threshold to trigger autoscaling. If the available storage drops to this threshold or 10 GB, autoscaling is triggered. 
    This parameter is mandatory when switch_option is set to true.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS SetAutoEnlargePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetAutoEnlargePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit_size": 1,
    "step_percent": 1,
    "switch_option": true,
    "trigger_threshold": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS SetAutoEnlargePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
