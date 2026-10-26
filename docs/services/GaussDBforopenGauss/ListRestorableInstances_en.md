# ListRestorableInstances

This API is used to query the instances that can be used for backups and restorations.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/restorable-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --source_instance_id
    required    string    query    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --backup_id
    optional    string    query    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --restore_time
    optional    string    query    **Definition**:
    N/A
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListRestorableInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListRestorableInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "limit": 1,
    "offset": 1,
    "restore_time": "value",
    "source_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListRestorableInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].instance_name
    string    **Definition**:
    Instance name.
    **Range**:
    N/A
  instances.[N].instance_id
    string    **Definition**:
    Parameter Instance ID.
    **Range**:
    N/A
  instances.[N].volume_type
    string    **Definition**:
    Storage type.
    **Range**:
    N/A
  instances.[N].data_volume_size
    number    **Definition**:
    Storage space, in bytes.
    **Range**:
    N/A
  instances.[N].version
    string    **Definition**:
    Instance version.
    **Range**:
    N/A
  instances.[N].mode
    string    **Definition**:
    Deployment model.
    **Range**:
    - Ha
    - Independent
  instances.[N].instance_mode
    string    **Definition**:
    Instance type.
    **Range**:
    - enterprise
    - standard
    - basic
  total_count
    integer    Total number of queried instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_list": [
    {
      "data_volume_size": 500,
      "instance_id": "3ea6d6463c9a4baf9a47c5b74464307cin14",
      "instance_mode": "enterprise",
      "instance_name": "gaussdb_hzx",
      "mode": "Ha",
      "version": 1.3,
      "volume_type": "ULTRAHIGH"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
