# UpdateVolumeExpansionConfig

This API is used to modify the automatic disk storage expansion configuration covering whether this feature is enabled, the threshold, increase, and upper limit.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/auto-volume-expand`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --auto_volume_expand_enable
    required    boolean    body    **Definition**
    Whether to enable automatic disk storage expansion.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --expand_increment
    optional    integer    body    **Definition**
    Proportion of each automatic disk storage expansion.
    **Constraints**
    N/A
    **Range**
    10%–100%
    **Default Value**
    N/A
  --expand_threshold
    optional    integer    body    **Definition**
    Threshold for triggering automatic disk storage expansion.
    **Constraints**
    N/A
    **Range**
    20%–80%
    **Default Value**
    N/A
  --max_volume_size
    optional    integer    body    **Definition**
    Upper limit of automatic disk storage expansion.
    **Constraints**
    - Must be divisible by 100.
    - Must be less than the number of nodes multiplied by 30,000.
    - Must be greater than the current disk size of the instance.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ UpdateVolumeExpansionConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ UpdateVolumeExpansionConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_volume_expand_enable": true,
    "expand_increment": 10,
    "expand_threshold": 80,
    "max_volume_size": 700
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
hcloud RocketMQ UpdateVolumeExpansionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    **Definition**
    Modification result.
    **Range**
    success
```

## Output Examples

### Successful response example (HTTP 200)

```json
"success"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
