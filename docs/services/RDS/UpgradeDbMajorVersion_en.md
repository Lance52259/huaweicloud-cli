# UpgradeDbMajorVersion

Upgrade the PostgreSQL database to a major version.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/major-version/upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --is_change_private_ip
    required    boolean    body    Specifies whether to switch the private IP address of the instance to the instance of the major version. true: After the upgrade, switch the private IP address of the current instance to the instance of the major version. false: After the upgrade, the private IP address of the current instance remains unchanged, and the new private IP address is used for the instance of the major version.
  --target_version
    required    string    body    |- Target Version. The version must be later than the current major version of the instance. For example, if the current version is 12, the target version must be 13 or 14.
  --statistics_collection_mode
    optional    string    body    Statistics collection mode. This parameter is mandatory when is_change_private_ip is set to true. before_change_private_ip: Collect the information before switching the private IP address of an instance to the instance of the major version. after_change_private_ip: Collected after the private IP address of the instance is switched to that of the major version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS UpgradeDbMajorVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpgradeDbMajorVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_change_private_ip": true,
    "statistics_collection_mode": "value",
    "target_version": "value"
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
hcloud RDS UpgradeDbMajorVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": " 3afe25b7-4523-4d3b-8236-7121be922691"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
