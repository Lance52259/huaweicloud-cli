# ListEngineFlavors

Querying instances can change specifications

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/available-flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance id
  --availability_zone_ids
    required    string    query    availability zone，example cn-southwest-244a,cn-southwest-244b
  --ha_mode
    required    string    query    HA mode. Valid value:
     **single**
     **ha**
     **replica**
  --flavor_category_type
    optional    string    query    flavor category type，example simple、dec
  --is_rha_flavor
    optional    boolean    query    Display highly available read-only types
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value cannot be a negative number. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --spec_code_like
    optional    string    query    Resource specification code. Use **rds.mysql.m1.xlarge** as an example.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListEngineFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListEngineFlavors --skeleton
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
    "availability_zone_ids": "value",
    "flavor_category_type": "value",
    "ha_mode": "value",
    "is_rha_flavor": true,
    "limit": 1,
    "offset": 1,
    "spec_code_like": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListEngineFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "optional_flavors": [
    {
      "az_status": {
        "cn-southwest-244a": "abandon"
      },
      "group_type": "normalLocalssd",
      "ram": "4",
      "spec_code": "rds.mysql.sld2.large.rha.rr",
      "supported_ipv6": false,
      "type_code": "hws.resource.type.rds.vm",
      "vcpus": "2"
    },
    {
      "az_status": {
        "cn-southwest-244a": "abandon"
      },
      "group_type": "normalLocalssd",
      "max_connection": "2500",
      "qps": "13237",
      "ram": "8",
      "spec_code": "rds.mysql.sld4.large.rha.rr",
      "supported_ipv6": false,
      "tps": "662",
      "type_code": "hws.resource.type.rds.vm",
      "vcpus": "2"
    }
  ]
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
