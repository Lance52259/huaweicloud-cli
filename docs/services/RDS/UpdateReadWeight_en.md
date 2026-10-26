# UpdateReadWeight

This API is used to modify the read weight of a specified DB instance.


- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/weight`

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
  --master_weight
    required    string    body    Weight distributed to the primary instance. The value ranges from 0 to 1000.
  --readonly_instances.[N].id
    required    string    body    Read replica ID
  --readonly_instances.[N].weight
    required    integer    body    Weight distributed to a read replica. The value ranges from 0 to 1000.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS UpdateReadWeight --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdateReadWeight --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "master_weight": "value",
    "readonly_instances": [
      {
        "id": "value",
        "weight": 1
      }
    ]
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
hcloud RDS UpdateReadWeight --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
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
