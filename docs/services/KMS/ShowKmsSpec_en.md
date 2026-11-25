# ShowKmsSpec

Query the purchase information of the KMS Standard Edition.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/kms/spec`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud KMS ShowKmsSpec --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  resource_name
    string    **Definition**
    Resource name.
    **Range**
    N/A
  order_id
    string    **Definition**
    Order ID.
    **Range**
    N/A
  project_id
    string    **Definition**
    Project ID.
    **Range**
    N/A
  enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    N/A
  cmk_extend_size
    integer    **Definition**
    Number of extended CMKs.
    **Range**
    N/A
  cmk_extend_resource_id
    string    **Definition**
    CMK extended resource ID.
    **Range**
    N/A
  create_time
    string    **Definition**
    Creation time.
    **Range**
    N/A
  update_time
    string    **Definition**
    Update time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cmk_extend_resource_id": "string",
  "cmk_extend_size": 0,
  "create_time": "string",
  "enterprise_project_id": "string",
  "instance_id": "string",
  "order_id": "string",
  "project_id": "string",
  "resource_name": "string",
  "update_time": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
