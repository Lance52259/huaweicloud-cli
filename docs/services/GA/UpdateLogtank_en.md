# UpdateLogtank

This API is used to update a log.

- Service: GA (GA)
- API Version: v1
- Request: `PUT /v1/logtanks/{{logtank_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --logtank_id
    required    string    path    Specifies the log ID.
  --logtank.log_group_id
    required    string    body    Specifies the log group ID.
  --logtank.log_stream_id
    required    string    body    Specifies the log stream ID.
```

## Examples

```bash
hcloud GA UpdateLogtank --cli-profile=profileName --logtank_id=value --logtank.log_group_id=value --logtank.log_stream_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  logtank.id
    string    Specifies the log ID.
  logtank.domain_id
    string    Specifies the tenant ID.
  logtank.project_id
    string    Specifies the project ID.
  logtank.resource_type
    string    The type of the resource interconnected with LTS.
    Range:
    **LISTENER**: Listeners
  logtank.resource_id
    string    Specifies the ID of the resource for which LTS is enabled.
  logtank.log_group_id
    string    Specifies the log group ID.
  logtank.log_stream_id
    string    Specifies the log stream ID.
  logtank.status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  logtank.created_at
    string    Specifies the time when the log was created.
  logtank.updated_at
    string    Specifies the time when the log was updated.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logtank": {
    "created_at": "2019-01-08T01:21:37Z",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "log_group_id": "0b43cca4-a11a-4444-8ac5-2feee53a48ab",
    "log_stream_id": "43afe287-2a2d-4bf2-a67d-8a027b9ed80c",
    "project_id": "644056c6947343d498427218e271b545",
    "resource_id": "78d425da-4d5f-422f-b13b-40aa3f49bc55",
    "resource_type": "LISTENER",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
