# BatchUpgradeDatabaseVersion

This API is used to patch databases in batches.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/db-upgrade`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_ids.[N]
    required    array<string>    body    IDs of instances where databases need to be patched.
    Instance IDs only of the same engine can be transferred at a time.
    A maximum of 10 instance IDs can be transferred at a time.
```

## Examples

1. Run `hcloud GaussDBforNoSQL BatchUpgradeDatabaseVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL BatchUpgradeDatabaseVersion --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL BatchUpgradeDatabaseVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "upgrade_results": [
    {
      "instance_id": "046287aae57843b1a7bc61b7a8812f41in13",
      "job_id": "e4616470-733d-41de-a9b0-a260709293d3"
    },
    {
      "error_code": "DBS.200011",
      "error_message": "The status of DB instance does not allow the operation.",
      "instance_id": "3d1e04f49efa473a8c7eaf07ed7ff870in13"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
