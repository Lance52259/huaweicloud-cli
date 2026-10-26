# ListSubscriberInstances

This API is used to query instances that can be configured as subscribers of the current instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/replication/subscribers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of records returned by a query.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter. The value must be a non-negative number.
  --subscriber_instance_id
    optional    string    query    Subscriber instance ID.
  --subscriber_instance_name
    optional    string    query    Subscriber instance name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListSubscriberInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSubscriberInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "subscriber_instance_id": "value",
    "subscriber_instance_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListSubscriberInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "data_vip": "172.168.11.22",
      "instance_id": "1aa833000a124455a6801e83cca37e6ein04",
      "instance_name": "rds-instance-0101"
    },
    {
      "data_vip": "172.168.11.41",
      "instance_id": "ce39f2fc82cb414bb0840a1f2543cda7in04",
      "instance_name": "rds-instance-0102"
    }
  ],
  "total_count": 2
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
