# ListInstances

This API is used to query instances in batches.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    optional    string    query    Instance ID. The value is an array of up to 100 instance IDs separated by commas, for example, uuid1,uuid2,uuid3.
  --instance_state
    optional    string    query    The instance status has been queried.
  --limit
    optional    string    query    Number of records on each page for pagination query. The maximum value is **1000**.
    
    Default value:
    If this parameter is not set or is set to a value less than 10, the default value **10** is used.
    If the value is greater than 1,000, the default value **1000** is used.
  --marker
    optional    string    query    Pagination offset.
  --server_id
    optional    string    query    Instance ID. The value is an array of up to 100 instance IDs separated by commas, for example, uuid1,uuid2,uuid3. This parameter is mutually exclusive with **instance_id_set**.
```

## Examples

1. Run `hcloud CloudDC ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC ListInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "instance_state": "value",
    "limit": "value",
    "marker": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud CloudDC ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N]
    array<string>    Response to an instance query.
  page_info.next_marker
    string    Query address of the next page.
  page_info.previous_marker
    string    Query address of the previous page.
  page_info.current_count
    integer    Number of items returned on this page.
  count
    integer    Total number of instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "instances": [
    {
      "created_at": "string",
      "description": "string",
      "error": {
        "error_code": "iMetal.00004000",
        "error_msg": "error message",
        "error_type": "create_instance_error"
      },
      "id": "01939592-e8fe-7d9b-9332-4589486377a4",
      "image": {
        "id": "string",
        "name": "string",
        "os_type": "Linux"
      },
      "launched_at": "string",
      "metadata": [
        {
          "k1": "v1"
        }
      ],
      "name": "string",
      "network_interfaces": [
        {
          "ipv4_address": "26.151.241.138",
          "subnet_id": "696e4af7-e788-4dda-9866-61dcd30e0b88"
        }
      ],
      "operation_state": "install-processing",
      "server_id": "01939592-e8fe-7d9b-9332-4589486377a4",
      "state": "pending",
      "tags": [
        {
          "key": "tag key",
          "value": "tag value"
        }
      ],
      "updated_at": "string",
      "user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiQ1bFdCTlZzWCQvaHBDTlJ2YzVhalJ0Um9ZdmdDODIyVmFlOEEuVGtiLkhUNEFJMFNBUGVRZHVtbU1PcENUWTRSZ21lbGx3YWJnc0Q1di9kcWJhRWFRTHdpQmdveTRvLycgfCBjaHBhc3N3ZCAtZTs=",
      "vpc_id": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
