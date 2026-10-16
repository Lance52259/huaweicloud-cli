# BatchUpgradeDatabaseVersion

This API is used to upgrade the minor versions of DB instances in batches.

- Service: DDS (DDS)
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
    required    array<string>    body    **Definition:**
    IDs of instances whose minor versions need to be upgraded.
    **Constraints:**
    A maximum of 10 instance IDs can be transferred at a time.
    **Range:**
    N/A.
    **Default Value:**
    N/A.
```

## Examples

1. Run `hcloud DDS BatchUpgradeDatabaseVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS BatchUpgradeDatabaseVersion --skeleton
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
hcloud DDS BatchUpgradeDatabaseVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  upgrade_results.[N].job_id
    string    Task ID. This field is returned only when a minor version upgrade task is successfully submitted.
  upgrade_results.[N].instance_id
    string    DB instance ID.
  upgrade_results.[N].error_code
    string    Error code. This field is returned only when a minor version upgrade task fails to be submitted.
  upgrade_results.[N].error_message
    string    Failure cause. This field is returned only when a minor version upgrade task fails to be submitted.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "upgrade_results": [
    {
      "instance_id": "046287aae57843b1a7bc61b7a8812f41in02",
      "job_id": "e4616470-733d-41de-a9b0-a260709293d3"
    },
    {
      "error_code": "DBS.200011",
      "error_message": "The status of DB instance  does not allow the operation.",
      "instance_id": "3d1e04f49efa473a8c7eaf07ed7ff870in02"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
