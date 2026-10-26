# BatchDeletePools

This API is used to batch delete backend server groups.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/pools/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pools.[N]
    required    array<string>    body    Specifies the IDs of the backend server groups to be deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB BatchDeletePools/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchDeletePools/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "pools": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB BatchDeletePools/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  pools.[N].id
    string    Specifies the IDs of the backend server groups that are deleted.
  pools.[N].ret_status
    string    Specifies the deletion result of the backend server group. **not found** indicates that the backend server group does not exist, and **successful** indicates that the backend server group is deleted.
  pools.[N].ret_code
    string    Specifies the error code when the deletion fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pools": [
    {
      "id": "de3404aeb44f499893fb42a0b218a515",
      "ret_status": "successful"
    },
    {
      "id": "de3404aeb44f499893fb42a0b218a515",
      "ret_code": "ELB.9903",
      "ret_status": "not found"
    }
  ],
  "request_id": "98414965-856c-4be3-8a33-3e08432a222e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
