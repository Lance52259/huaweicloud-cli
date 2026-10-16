# BatchDisassociatePublicips

Unbinding EIPs in Batches

- Service: EIP (EIP)
- API Version: v2
- Request: `PATCH /v2/{{project_id}}/batchpublicips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publicip_ids.[N]
    required    array<string>    body    Specifies the list of EIP IDs.
```

## Examples

1. Run `hcloud EIP BatchDisassociatePublicips/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP BatchDisassociatePublicips/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "publicip_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EIP BatchDisassociatePublicips/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_ids.[N]
    array<string>    Specifies the job ID list. The job information is not stored in the database and cannot be queried through components.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_ids": [
    "ff8080828436722c0184cdb88e9200a5"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
