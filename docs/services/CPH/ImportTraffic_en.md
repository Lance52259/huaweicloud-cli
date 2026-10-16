# ImportTraffic

This API is used to modify the route of a cloud phone.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cloud-phone/phones-traffic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --phone_ids.[N]
    required    array<string>    body    Specifies the cloud phone ID list. A maximum of 100 IDs can be invoked at a time.
  --traffic_type
    required    string    body    Mobile phone route type.
    - direct: default route
    - routing: routing to the encoding container
```

## Examples

1. Run `hcloud CPH ImportTraffic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH ImportTraffic --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "phone_ids": [
      {}
    ],
    "traffic_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH ImportTraffic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  jobs.[N].phone_id
    string    Specifies the unique ID of a cloud phone. This parameter is contained in tasks related to cloud phones.
  jobs.[N].job_id
    string    Specifies the unique ID of a task.
  jobs.[N].error_code
    string    Specifies the error code.
  jobs.[N].error_msg
    string    Specifies the error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "phone_id": "631056bfb66b4f4ea02ba25f04830cb4"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
