# BatchDeleteLoadbalancers

This API is used to batch delete load balancers.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_ids.[N]
    required    array<string>    body    Specifies the IDs of the load balancers to be deleted.
  --public_ip
    optional    boolean    body    Specifies whether to release the EIPs.
  --unbounded_pool
    optional    boolean    body    Specifies whether to delete the backend server groups after they are disassociated from the load balancers.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB BatchDeleteLoadbalancers/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchDeleteLoadbalancers/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "loadbalancer_ids": [
      {}
    ],
    "public_ip": true,
    "unbounded_pool": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB BatchDeleteLoadbalancers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  job_id
    string    Specifies the ID of the batch deletion task.
  loadbalancer_ids.[N]
    array<string>    Specifies the IDs of the load balancers to be deleted.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "6b76f5cb-cab8-48e2-919a-0ff55d230051",
  "loadbalancer_ids": [
    "5b2513ca-3290-46ad-b723-e47afb83b4d2",
    "c2d6bfd6-4eae-4995-8e5d-711fa592744c"
  ],
  "request_id": "8812a7b1-4201-45e9-8346-f12bf9a78f04"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
