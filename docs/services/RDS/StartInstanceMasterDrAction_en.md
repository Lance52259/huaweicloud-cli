# StartInstanceMasterDrAction

This API is used to configure DR for a primary DB instance when establishing a cross-cloud DR relationship.


- Service: RDS (RDS)
- API Version: v3
- Request: `POST 05 /v3/{{project_id}}/instances/{{instance_id}}/action`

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
  --build_master_dr_relation.target_instance_id
    required    string    body    ID of the DR instance
  --build_master_dr_relation.target_ip
    required    string    body    Data virtual IP address (VIP) of the DR instance
  --build_master_dr_relation.target_project_id
    required    string    body    Project ID of the tenant to which the DR instance belongs
  --build_master_dr_relation.target_region
    required    string    body    ID of the region where the DR instance resides
  --build_master_dr_relation.target_subnet
    required    string    body    Subnet address of the DR instance
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS StartInstanceMasterDrAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS StartInstanceMasterDrAction --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "build_master_dr_relation": {
      "target_instance_id": "value",
      "target_ip": "value",
      "target_project_id": "value",
      "target_region": "value",
      "target_subnet": "value"
    }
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
hcloud RDS StartInstanceMasterDrAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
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
